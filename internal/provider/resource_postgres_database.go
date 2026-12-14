package provider

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Josh-Archer/terraform-provider-chaptarr/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/lib/pq"
)

const postgresMaintenanceDB = "postgres"

var (
	_ resource.Resource                 = &postgresDatabaseResource{}
	_ resource.ResourceWithImportState  = &postgresDatabaseResource{}
	_ resource.ResourceWithUpgradeState = &postgresDatabaseResource{}
)

type postgresDatabaseResource struct {
	client     *client.Client
	driverName string
	sqlOpener  func(driverName, dataSourceName string) (*sql.DB, error)
}

type postgresDatabaseModel struct {
	ID                     types.String `tfsdk:"id"`
	ServerHost             types.String `tfsdk:"server_host"`
	ServerPort             types.Int64  `tfsdk:"server_port"`
	AdminUsername          types.String `tfsdk:"admin_username"`
	AdminPassword          types.String `tfsdk:"admin_password"`
	VaultwardenBridgeURL   types.String `tfsdk:"vaultwarden_bridge_url"`
	VaultwardenBridgeToken types.String `tfsdk:"vaultwarden_bridge_token"`
	VaultwardenSecretKey   types.String `tfsdk:"vaultwarden_secret_key"`
	RoleName               types.String `tfsdk:"role_name"`
	RolePassword           types.String `tfsdk:"role_password"`
	Databases              types.List   `tfsdk:"databases"`
	SSLMode                types.String `tfsdk:"ssl_mode"`
	IsHealthy              types.Bool   `tfsdk:"is_healthy"`
}

type bridgeSecretResponse struct {
	Value string `json:"value"`
}

// postgresDatabaseCredentials is deliberately separate from the state model.
// Write-only configuration is available to Create and Update only, and must
// never be copied into a value passed to State.Set.
type postgresDatabaseCredentials struct {
	adminPassword   string
	bridgeURL       string
	bridgeToken     string
	bridgeSecretKey string
	rolePassword    string
}

func newPostgresDatabaseResource() resource.Resource {
	return &postgresDatabaseResource{}
}

func (r *postgresDatabaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_postgres_database"
}

func (r *postgresDatabaseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = postgresDatabaseSchema(1)
}

func postgresDatabaseSchema(version int64) schema.Schema {
	writeOnly := version > 0
	return schema.Schema{
		Version:             version,
		MarkdownDescription: "Manage Azure PostgreSQL roles, databases, and Vaultwarden secret resolution directly within the provider.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Unique resource identifier (server:port:role), computed from the resolved host, port (default 5432) and role (default 'chaptarr').",
				PlanModifiers: []planmodifier.String{
					postgresDatabaseIDPlanModifier{},
				},
			},
			"server_host": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "PostgreSQL server host (e.g. homelabdb.postgres.database.azure.com). Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"server_port": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "PostgreSQL server port (default 5432).",
			},
			"admin_username": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "PostgreSQL administrator login username.",
			},
			"admin_password": schema.StringAttribute{
				Required:            true,
				Sensitive:           true,
				WriteOnly:           writeOnly,
				MarkdownDescription: "PostgreSQL administrator password.",
			},
			"vaultwarden_bridge_url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional Vaultwarden ESO bridge REST API URL. HTTPS is required except on loopback addresses.",
			},
			"vaultwarden_bridge_token": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           writeOnly,
				MarkdownDescription: "Optional Bearer token for authenticating with the Vaultwarden ESO bridge.",
			},
			"vaultwarden_secret_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           writeOnly,
				MarkdownDescription: "Vaultwarden secret item key (default 'media/chaptarr-postgres-credentials').",
			},
			"role_name": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "PostgreSQL database role name (default 'chaptarr'). Changing the effective role forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIf(postgresRoleNameChanged,
						"Changing the effective role name forces a new resource.",
						"Changing the effective role name forces a new resource."),
				},
			},
			"role_password": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				WriteOnly:           writeOnly,
				MarkdownDescription: "Explicit PostgreSQL role password (resolved automatically from Vaultwarden if bridge URL/token are provided).",
			},
			"databases": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "List of databases owned by role_name (default ['chaptarr-main', 'chaptarr-log', 'chaptarr-cache']).",
			},
			"ssl_mode": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "PostgreSQL SSL mode: disable, allow, prefer, require, verify-ca, or verify-full. Default require.",
				Validators:          []validator.String{stringvalidator.OneOf("disable", "allow", "prefer", "require", "verify-ca", "verify-full")},
			},
			"is_healthy": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "True when the last create or update finished the role and database setup. It does not test that the role can log in, and refresh does not re-check it.",
			},
		},
	}
}

func (r *postgresDatabaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *postgresDatabaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan postgresDatabaseModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	credentials := loadPostgresDatabaseWriteOnlyConfig(ctx, req.Config, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	r.applyDatabaseSetup(ctx, plan, credentials, resp)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = types.StringValue(postgresDatabaseID(plan))
	plan.IsHealthy = types.BoolValue(true)
	clearPostgresDatabaseCredentials(&plan)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *postgresDatabaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state postgresDatabaseModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Authentication material is write-only and unavailable during refresh.
	// Refresh therefore cannot safely reconnect or re-read the Vaultwarden
	// bridge; retain only the last apply result while scrubbing legacy state.
	clearPostgresDatabaseCredentials(&state)
	// Repair IDs written by older versions from raw plan values (host:0:).
	if !state.ServerHost.IsNull() && !state.ServerHost.IsUnknown() {
		state.ID = types.StringValue(postgresDatabaseID(state))
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *postgresDatabaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan postgresDatabaseModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	credentials := loadPostgresDatabaseWriteOnlyConfig(ctx, req.Config, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	r.applyDatabaseSetup(ctx, plan, credentials, resp)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = types.StringValue(postgresDatabaseID(plan))
	plan.IsHealthy = types.BoolValue(true)
	clearPostgresDatabaseCredentials(&plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// postgresDatabaseID builds the server:port:role ID from resolved values.
func postgresDatabaseID(m postgresDatabaseModel) string {
	return fmt.Sprintf("%s:%d:%s", m.ServerHost.ValueString(), getPort(m.ServerPort), getRoleName(m.RoleName))
}

func postgresRoleNameChanged(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.StateValue.IsNull() && req.PlanValue.IsNull() {
		return
	}
	if req.PlanValue.IsUnknown() {
		resp.RequiresReplace = true
		return
	}
	resp.RequiresReplace = getRoleName(req.StateValue) != getRoleName(req.PlanValue)
}

// postgresDatabaseIDPlanModifier plans the ID from the planned host, port and
// role so in-place changes (e.g. server_port) plan the correct new ID.
type postgresDatabaseIDPlanModifier struct{}

func (postgresDatabaseIDPlanModifier) Description(_ context.Context) string {
	return "Computes the ID from the resolved server_host, server_port and role_name."
}

func (m postgresDatabaseIDPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (postgresDatabaseIDPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var host types.String
	var port types.Int64
	var role types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("server_host"), &host)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("server_port"), &port)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("role_name"), &role)...)
	if resp.Diagnostics.HasError() || host.IsUnknown() || host.IsNull() || port.IsUnknown() || role.IsUnknown() {
		return
	}
	resp.PlanValue = types.StringValue(postgresDatabaseID(postgresDatabaseModel{ServerHost: host, ServerPort: port, RoleName: role}))
}

func (r *postgresDatabaseResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Deleting the resource only relinquishes Terraform ownership to prevent accidental DROPs of production databases.
}

func (r *postgresDatabaseResource) applyDatabaseSetup(ctx context.Context, model postgresDatabaseModel, credentials postgresDatabaseCredentials, resp interface{}) {
	rolePwd := r.resolveRolePassword(ctx, credentials, resp)
	if rolePwd == "" {
		return
	}

	host := model.ServerHost.ValueString()
	port := getPort(model.ServerPort)
	adminUser := model.AdminUsername.ValueString()
	adminPwd := credentials.adminPassword
	sslMode := getSSLMode(model.SSLMode)
	roleName := getRoleName(model.RoleName)
	dbs := getDatabases(ctx, model.Databases)

	adminConnStr := buildPostgresDSN(host, port, adminUser, postgresMaintenanceDB, adminPwd, sslMode)
	db, err := r.openSQL(adminConnStr)
	if err != nil {
		r.addError(resp, "PostgreSQL Connection Error", fmt.Sprintf("Failed to connect to PostgreSQL at %s:%d as %s.", host, port, adminUser))
		return
	}
	defer db.Close()

	// 1. Create or update role
	var roleExists bool
	err = db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname = $1);", roleName).Scan(&roleExists)
	if err != nil {
		r.addError(resp, "Role Check Failed", "Failed to query PostgreSQL roles.")
		return
	}

	if !roleExists {
		createRoleSQL := roleLoginPasswordSQL("CREATE", roleName, rolePwd)
		if _, err := db.ExecContext(ctx, createRoleSQL); err != nil {
			r.addError(resp, "Role Creation Failed", fmt.Sprintf("Failed to create role %s.", roleName))
			return
		}
	} else {
		alterRoleSQL := roleLoginPasswordSQL("ALTER", roleName, rolePwd)
		if _, err := db.ExecContext(ctx, alterRoleSQL); err != nil {
			r.addError(resp, "Role Update Failed", fmt.Sprintf("Failed to update role %s.", roleName))
			return
		}
	}

	// Grant admin user membership so admin can assign database ownership
	grantAdminSQL := grantRoleMembershipSQL(roleName, adminUser)
	if _, err := db.ExecContext(ctx, grantAdminSQL); err != nil {
		r.addError(resp, "Role Grant Failed", fmt.Sprintf("Failed to grant role %s to %s.", roleName, adminUser))
		return
	}

	// 2. Create databases
	for _, dbName := range dbs {
		var dbExists bool
		err = db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1);", dbName).Scan(&dbExists)
		if err != nil {
			r.addError(resp, "Database Check Failed", fmt.Sprintf("Failed to query PostgreSQL database %s.", dbName))
			return
		}

		if !dbExists {
			createDBSQL := fmt.Sprintf("CREATE DATABASE %s OWNER %s;", sanitizeIdent(dbName), sanitizeIdent(roleName))
			if _, err := db.ExecContext(ctx, createDBSQL); err != nil {
				r.addError(resp, "Database Creation Failed", fmt.Sprintf("Failed to create database %s.", dbName))
				return
			}
		}

		// Grant schema permissions on each database
		targetConnStr := buildPostgresDSN(host, port, adminUser, dbName, adminPwd, sslMode)
		targetDb, err := r.openSQL(targetConnStr)
		if err != nil {
			r.addError(resp, "PostgreSQL Connection Error", fmt.Sprintf("Failed to connect to PostgreSQL database %s.", dbName))
			return
		}
		grantSchemaSQL := grantSchemaPermissionsSQL(roleName)
		_, err = targetDb.ExecContext(ctx, grantSchemaSQL)
		_ = targetDb.Close()
		if err != nil {
			r.addError(resp, "Schema Grant Failed", fmt.Sprintf("Failed to grant schema permissions on database %s to role %s.", dbName, roleName))
			return
		}
	}
}

func (r *postgresDatabaseResource) resolveRolePassword(ctx context.Context, credentials postgresDatabaseCredentials, resp interface{}) string {
	if credentials.rolePassword != "" {
		return credentials.rolePassword
	}

	bridgeURL := credentials.bridgeURL
	bridgeToken := credentials.bridgeToken
	secretKey := "media/chaptarr-postgres-credentials"
	if credentials.bridgeSecretKey != "" {
		secretKey = credentials.bridgeSecretKey
	}

	if bridgeURL != "" && bridgeToken != "" {
		parsed, err := url.Parse(bridgeURL)
		if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Scheme != "https" && (parsed.Scheme != "http" || !isLoopbackHost(parsed.Hostname()))) {
			r.addError(resp, "Invalid Bridge URL", "The bridge URL must use HTTPS, or HTTP on a loopback address, and must not contain credentials, a query, or a fragment.")
			return ""
		}
		segments := strings.Split(secretKey, "/")
		for i, segment := range segments {
			if segment == "" || segment == "." || segment == ".." {
				r.addError(resp, "Invalid Bridge Secret Key", "The bridge secret key contains an empty or relative path segment.")
				return ""
			}
			segments[i] = url.PathEscape(segment)
		}
		parts := append([]string{"v1", "secret"}, segments...)
		parts = append(parts, "CHAPTARR_PASSWORD")
		reqURL, err := url.JoinPath(bridgeURL, parts...)
		if err != nil {
			r.addError(resp, "Invalid Bridge URL", "Could not construct the bridge request URL.")
			return ""
		}
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			r.addError(resp, "Invalid Bridge URL", "Could not construct the bridge request.")
			return ""
		}
		httpReq.Header.Set("Authorization", "Bearer "+bridgeToken)
		httpClient := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		httpResp, err := httpClient.Do(httpReq)
		if err != nil {
			r.addError(resp, "Bridge Unreachable", "Could not reach the Vaultwarden bridge.")
			return ""
		}
		defer httpResp.Body.Close()
		if httpResp.StatusCode != http.StatusOK {
			r.addError(resp, "Bridge Request Failed", fmt.Sprintf("The Vaultwarden bridge returned HTTP status %d.", httpResp.StatusCode))
			return ""
		}
		const maxBridgeResponse = 64 * 1024
		body, err := io.ReadAll(io.LimitReader(httpResp.Body, maxBridgeResponse+1))
		var bResp bridgeSecretResponse
		if err != nil || len(body) > maxBridgeResponse || json.Unmarshal(body, &bResp) != nil || bResp.Value == "" {
			r.addError(resp, "Invalid Bridge Response", "The Vaultwarden bridge returned an empty, malformed, or oversized secret response.")
			return ""
		}
		return bResp.Value
	}

	r.addError(resp, "Missing Role Password", "Specify `role_password` or configure valid `vaultwarden_bridge_url` and `vaultwarden_bridge_token`.")
	return ""
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func loadPostgresDatabaseWriteOnlyConfig(ctx context.Context, config tfsdk.Config, model *postgresDatabaseModel, diagnostics *diag.Diagnostics) postgresDatabaseCredentials {
	diagnostics.Append(config.GetAttribute(ctx, path.Root("admin_password"), &model.AdminPassword)...)
	diagnostics.Append(config.GetAttribute(ctx, path.Root("vaultwarden_bridge_token"), &model.VaultwardenBridgeToken)...)
	diagnostics.Append(config.GetAttribute(ctx, path.Root("vaultwarden_secret_key"), &model.VaultwardenSecretKey)...)
	diagnostics.Append(config.GetAttribute(ctx, path.Root("role_password"), &model.RolePassword)...)
	return postgresDatabaseCredentials{
		adminPassword:   model.AdminPassword.ValueString(),
		bridgeURL:       model.VaultwardenBridgeURL.ValueString(),
		bridgeToken:     model.VaultwardenBridgeToken.ValueString(),
		bridgeSecretKey: model.VaultwardenSecretKey.ValueString(),
		rolePassword:    model.RolePassword.ValueString(),
	}
}

func clearPostgresDatabaseCredentials(model *postgresDatabaseModel) {
	model.AdminPassword = types.StringNull()
	model.VaultwardenBridgeToken = types.StringNull()
	model.VaultwardenSecretKey = types.StringNull()
	model.RolePassword = types.StringNull()
}

func (r *postgresDatabaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// PostgreSQL connection and bridge credentials are intentionally absent
	// from imported state. Configure them only for a later mutation.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	// Populate the identifying attributes from a host:port:role ID so refresh
	// and later plans keep a consistent ID. Hosts may not contain ':' here.
	parts := strings.Split(req.ID, ":")
	if len(parts) != 3 || parts[0] == "" || parts[2] == "" {
		return
	}
	port, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || port <= 0 || port > 65535 {
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("server_host"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("server_port"), port)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("role_name"), parts[2])...)
}

func (r *postgresDatabaseResource) UpgradeState(_ context.Context) map[int64]resource.StateUpgrader {
	legacySchema := postgresDatabaseSchema(0)
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &legacySchema,
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var legacy postgresDatabaseModel
				resp.Diagnostics.Append(req.State.Get(ctx, &legacy)...)
				if resp.Diagnostics.HasError() {
					return
				}
				clearPostgresDatabaseCredentials(&legacy)
				resp.Diagnostics.Append(resp.State.Set(ctx, &legacy)...)
			},
		},
	}
}

func (r *postgresDatabaseResource) addError(resp interface{}, title, detail string) {
	switch v := resp.(type) {
	case *resource.CreateResponse:
		v.Diagnostics.AddError(title, detail)
	case *resource.ReadResponse:
		v.Diagnostics.AddError(title, detail)
	case *resource.UpdateResponse:
		v.Diagnostics.AddError(title, detail)
	}
}

func getPort(v types.Int64) int {
	if !v.IsNull() && v.ValueInt64() > 0 {
		return int(v.ValueInt64())
	}
	return 5432
}

func getSSLMode(v types.String) string {
	if v.IsNull() {
		return "require"
	}
	return v.ValueString()
}

func getRoleName(v types.String) string {
	if !v.IsNull() && v.ValueString() != "" {
		return v.ValueString()
	}
	return "chaptarr"
}

func getDatabases(ctx context.Context, list types.List) []string {
	if !list.IsNull() && !list.IsUnknown() {
		var res []string
		_ = list.ElementsAs(ctx, &res, false)
		if len(res) > 0 {
			return res
		}
	}
	return []string{"chaptarr-main", "chaptarr-log", "chaptarr-cache"}
}

func sanitizeIdent(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

// roleLoginPasswordSQL builds CREATE/ALTER ROLE ... WITH LOGIN PASSWORD.
// The password is sent as a SCRAM-SHA-256 verifier where possible so the
// cleartext never reaches the server or its statement logs.
func roleLoginPasswordSQL(verb, roleName, password string) string {
	secret := password
	if verifier, err := scramSHA256Verifier(password); err == nil {
		secret = verifier
	}
	// QuoteLiteral prefixes " E" when the value holds a backslash.
	return fmt.Sprintf("%s ROLE %s WITH LOGIN PASSWORD %s;", verb, sanitizeIdent(roleName), strings.TrimLeft(pq.QuoteLiteral(secret), " "))
}

const (
	scramIterations = 4096 // PostgreSQL's default scram_iterations.
	scramSaltLength = 16   // PostgreSQL's SCRAM_DEFAULT_SALT_LEN.
)

var errScramUnsupportedPassword = errors.New("password needs SASLprep")

// scramSHA256Verifier returns the PostgreSQL SCRAM-SHA-256 secret for a
// password, in the format the server stores in pg_authid.rolpassword.
//
// PostgreSQL runs SASLprep on the password before hashing. SASLprep leaves
// printable ASCII unchanged, so only that range is hashed here. Other
// passwords return errScramUnsupportedPassword and the caller sends the
// cleartext, letting the server apply its own normalization.
func scramSHA256Verifier(password string) (string, error) {
	salt := make([]byte, scramSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return scramSHA256VerifierWithSalt(password, salt, scramIterations)
}

func scramSHA256VerifierWithSalt(password string, salt []byte, iterations int) (string, error) {
	if password == "" {
		return "", errScramUnsupportedPassword
	}
	for i := 0; i < len(password); i++ {
		if password[i] < 0x20 || password[i] > 0x7e {
			return "", errScramUnsupportedPassword
		}
	}
	salted, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	if err != nil {
		return "", err
	}
	clientKey := scramHMAC(salted, "Client Key")
	storedKey := sha256.Sum256(clientKey)
	serverKey := scramHMAC(salted, "Server Key")
	b64 := base64.StdEncoding.EncodeToString
	return fmt.Sprintf("SCRAM-SHA-256$%d:%s$%s:%s", iterations, b64(salt), b64(storedKey[:]), b64(serverKey)), nil
}

func scramHMAC(key []byte, message string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message))
	return mac.Sum(nil)
}

func grantRoleMembershipSQL(roleName, memberUser string) string {
	return fmt.Sprintf("GRANT %s TO %s;", sanitizeIdent(roleName), sanitizeIdent(memberUser))
}

func grantSchemaPermissionsSQL(roleName string) string {
	return fmt.Sprintf("GRANT ALL ON SCHEMA public TO %s;", sanitizeIdent(roleName))
}

func (r *postgresDatabaseResource) openSQL(dataSourceName string) (*sql.DB, error) {
	driver := "postgres"
	if r.driverName != "" {
		driver = r.driverName
	}
	if r.sqlOpener != nil {
		return r.sqlOpener(driver, dataSourceName)
	}
	return sql.Open(driver, dataSourceName)
}

func escapeDSNLiteral(lit string) string {
	escaped := strings.ReplaceAll(lit, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `'`, `\'`)
	return "'" + escaped + "'"
}

func buildPostgresDSN(host string, port int, user, dbname, secret, sslMode string) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		escapeDSNLiteral(host),
		port,
		escapeDSNLiteral(user),
		escapeDSNLiteral(secret),
		escapeDSNLiteral(dbname),
		escapeDSNLiteral(sslMode),
	)
}
