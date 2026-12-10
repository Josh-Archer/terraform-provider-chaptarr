package provider

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Josh-Archer/terraform-provider-chaptarr/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const integrationSecretSentinel = "synthetic-integration-password"

func TestIntegrationSchemasAreValidAndCredentialsWriteOnly(t *testing.T) {
	t.Parallel()
	resources := []resource.Resource{&indexerResource{}, &downloadClientResource{}, &notificationResource{}}
	for _, instance := range resources {
		response := &resource.SchemaResponse{}
		instance.Schema(t.Context(), resource.SchemaRequest{}, response)
		if diagnostics := response.Schema.ValidateImplementation(t.Context()); diagnostics.HasError() {
			t.Fatalf("%T schema invalid: %v", instance, diagnostics)
		}
		attribute := response.Schema.Attributes["secret_fields"]
		if !attribute.IsSensitive() || !attribute.IsWriteOnly() {
			t.Fatalf("%T secret_fields must be Sensitive+WriteOnly", instance)
		}
	}
	dataSources := []datasource.DataSource{&customizationSchemaDataSource{kind: "indexer"}, &customizationSchemaDataSource{kind: "download_client"}, &customizationSchemaDataSource{kind: "notification"}, &indexerFlagsDataSource{}}
	for _, instance := range dataSources {
		response := &datasource.SchemaResponse{}
		instance.Schema(t.Context(), datasource.SchemaRequest{}, response)
		if diagnostics := response.Schema.ValidateImplementation(t.Context()); diagnostics.HasError() {
			t.Fatalf("%T schema invalid: %v", instance, diagnostics)
		}
	}
}

func TestIntegrationSecretsAreApplyOnlyAndSchemaValidated(t *testing.T) {
	t.Parallel()
	secrets := types.MapValueMust(types.StringType, map[string]attr.Value{"apiToken": types.StringValue(integrationSecretSentinel)})
	var diagnostics diag.Diagnostics
	payload := integrationBasePayload(t.Context(), 0, types.StringValue("provider"), types.StringValue("Prowlarr"), types.StringValue("ProwlarrSettings"), types.BoolValue(false), types.SetNull(types.Int64Type), types.StringValue(`{"baseUrl":"https://prowlarr.example.test"}`), secrets, &diagnostics)
	if diagnostics.HasError() || len(payload.Fields) != 2 {
		t.Fatalf("apply payload failed: %#v diagnostics=%v", payload, diagnostics)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/api/v1/indexer/schema" {
			t.Fatalf("unexpected schema request %s %s", request.Method, request.URL.Path)
		}
		_, _ = writer.Write([]byte(`[{"implementation":"Prowlarr","configContract":"ProwlarrSettings","fields":[{"name":"baseUrl","type":"url"},{"name":"apiToken","privacy":"apiKey","type":"password","value":"redacted"}]}]`))
	}))
	defer server.Close()
	apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "schema-validation-key", UserAgent: "test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	if !validateIntegrationFields(t.Context(), apiClient, "/api/v1/indexer/schema", payload.Implementation, payload.ConfigContract, payload.Fields, &diagnostics) || diagnostics.HasError() {
		t.Fatalf("valid separated settings rejected: %v", diagnostics)
	}
	canonical, _, protected := integrationFieldState(payload.Fields, types.StringNull())
	if strings.Contains(canonical, integrationSecretSentinel) || len(protected) != 1 || protected[0] != "apiToken" {
		t.Fatal("protected integration field entered persistent state")
	}
}

func TestEnabledIntegrationRequiresExplicitTestAuthorization(t *testing.T) {
	t.Parallel()
	var diagnostics diag.Diagnostics
	if validateIntegrationActivation(types.BoolValue(true), types.BoolValue(false), &diagnostics) || !diagnostics.HasError() {
		t.Fatal("enabled provider without test_on_apply must be rejected before API mutation")
	}
	diagnostics = nil
	if !validateIntegrationActivation(types.BoolValue(true), types.BoolValue(true), &diagnostics) || diagnostics.HasError() {
		t.Fatalf("explicit test authorization was rejected: %v", diagnostics)
	}
	diagnostics = nil
	if !validateIntegrationActivation(types.BoolValue(false), types.BoolValue(false), &diagnostics) || diagnostics.HasError() {
		t.Fatalf("disabled provider should not require test authorization: %v", diagnostics)
	}
}

func TestIntegrationTestAuthorizationNormalizesFailClosed(t *testing.T) {
	t.Parallel()
	for _, initial := range []types.Bool{types.BoolNull(), types.BoolUnknown()} {
		value := initial
		normalizeIntegrationTestAuthorization(&value)
		if value.IsNull() || value.IsUnknown() || value.ValueBool() {
			t.Fatalf("omitted/imported authorization did not normalize to known false: %v", value)
		}
	}
	explicit := types.BoolValue(true)
	normalizeIntegrationTestAuthorization(&explicit)
	if !explicit.ValueBool() {
		t.Fatal("explicit test authorization was not preserved")
	}
}

func TestEnabledIndexerWithoutTestAuthorizationMakesNoRequest(t *testing.T) {
	t.Parallel()
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests++ }))
	defer server.Close()
	apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "no-request-key", UserAgent: "test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	instance := &indexerResource{client: apiClient}
	model := indexerModel{ID: types.StringNull(), Name: types.StringValue("blocked"), ImplementationName: types.StringNull(), Implementation: types.StringValue("Fixture"), ConfigContract: types.StringValue("FixtureSettings"), Enable: types.BoolValue(true), TestOnApply: types.BoolNull(), Tags: types.SetNull(types.Int64Type), FieldValuesJSON: types.StringValue(`{}`), FieldValuesSHA256: types.StringNull(), SecretFields: types.MapNull(types.StringType), ProtectedFieldNames: types.SetNull(types.StringType), EnableRSS: types.BoolValue(false), EnableAutomaticSearch: types.BoolValue(false), EnableInteractiveSearch: types.BoolValue(false), SupportsRSS: types.BoolNull(), SupportsSearch: types.BoolNull(), Protocol: types.StringNull(), Priority: types.Int64Value(25), DownloadClientID: types.Int64Value(0), ProxyID: types.Int64Null()}
	planState := stateForResource(t, instance, model)
	response := &resource.CreateResponse{State: emptyStateForResource(t, instance)}
	instance.Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(planState), Config: tfsdk.Config(planState)}, response)
	if !response.Diagnostics.HasError() || requests != 0 {
		t.Fatalf("enabled provider without opt-in made requests=%d diagnostics=%v", requests, response.Diagnostics)
	}
}

func TestIntegrationIdentityAndDynamicJSONValidation(t *testing.T) {
	t.Parallel()
	var diagnostics diag.Diagnostics
	integrationBasePayload(t.Context(), 0, types.StringValue(" "), types.StringValue(""), types.StringValue(""), types.BoolValue(false), types.SetNull(types.Int64Type), types.StringValue(`not-json`), types.MapNull(types.StringType), &diagnostics)
	if !diagnostics.HasError() {
		t.Fatal("empty identity and invalid dynamic JSON must be rejected locally")
	}
}

func TestDisabledIndexerLifecycleDoesNotInvokeTestsAndRefreshes(t *testing.T) {
	t.Parallel()
	requests := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests = append(requests, request.Method+" "+request.URL.RequestURI())
		switch request.Method + " " + request.URL.Path {
		case "GET /api/v1/indexer/schema":
			_, _ = writer.Write([]byte(`[{"implementation":"Prowlarr","configContract":"ProwlarrSettings","fields":[{"name":"baseUrl","type":"url"}]}]`))
		case "POST /api/v1/indexer":
			_, _ = writer.Write([]byte(`{"id":41}`))
		case "GET /api/v1/indexer/41":
			_, _ = writer.Write([]byte(`{"id":41,"name":"server-indexer","implementationName":"Prowlarr","implementation":"Prowlarr","configContract":"ProwlarrSettings","enable":false,"tags":[5],"fields":[{"name":"baseUrl","value":"https://prowlarr.example.test"},{"name":"apiToken","privacy":"apiKey","type":"password","value":"` + integrationSecretSentinel + `"}],"enableRss":true,"enableAutomaticSearch":true,"enableInteractiveSearch":true,"supportsRss":true,"supportsSearch":true,"protocol":"torrent","priority":25,"downloadClientId":0}`))
		default:
			t.Fatalf("unexpected indexer lifecycle request %s %s", request.Method, request.URL.RequestURI())
		}
	}))
	defer server.Close()
	apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "indexer-lifecycle-key", UserAgent: "test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	instance := &indexerResource{client: apiClient}
	model := indexerModel{ID: types.StringNull(), Name: types.StringValue("configured"), ImplementationName: types.StringNull(), Implementation: types.StringValue("Prowlarr"), ConfigContract: types.StringValue("ProwlarrSettings"), Enable: types.BoolValue(false), TestOnApply: types.BoolNull(), Tags: types.SetNull(types.Int64Type), FieldValuesJSON: types.StringValue(`{"baseUrl":"https://prowlarr.example.test"}`), FieldValuesSHA256: types.StringNull(), SecretFields: types.MapNull(types.StringType), ProtectedFieldNames: types.SetNull(types.StringType), EnableRSS: types.BoolValue(true), EnableAutomaticSearch: types.BoolValue(true), EnableInteractiveSearch: types.BoolValue(true), SupportsRSS: types.BoolNull(), SupportsSearch: types.BoolNull(), Protocol: types.StringNull(), Priority: types.Int64Value(25), DownloadClientID: types.Int64Value(0), ProxyID: types.Int64Null()}
	planState := stateForResource(t, instance, model)
	response := &resource.CreateResponse{State: emptyStateForResource(t, instance)}
	instance.Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(planState), Config: tfsdk.Config(planState)}, response)
	if response.Diagnostics.HasError() {
		t.Fatalf("create failed: %v", response.Diagnostics)
	}
	var state indexerModel
	response.Diagnostics.Append(response.State.Get(t.Context(), &state)...)
	if response.Diagnostics.HasError() || state.ID.ValueString() != "41" || state.Name.ValueString() != "server-indexer" || state.TestOnApply.IsNull() || state.TestOnApply.IsUnknown() || state.TestOnApply.ValueBool() || !state.SecretFields.IsNull() || strings.Contains(response.State.Raw.String(), integrationSecretSentinel) || state.FieldValuesSHA256.ValueString() == "" {
		t.Fatalf("indexer refresh was not drift/secret safe: %#v diagnostics=%v", state, response.Diagnostics)
	}
	if strings.Contains(strings.Join(requests, ","), "/test") || strings.Contains(strings.Join(requests, ","), "/release") {
		t.Fatal("lifecycle invoked an operational action")
	}
}

func TestIntegrationMutationRoutesAndDelete404AreSafe(t *testing.T) {
	t.Parallel()
	for _, endpoint := range []string{"/api/v1/indexer", "/api/v1/downloadclient", "/api/v1/notification"} {
		t.Run(endpoint, func(t *testing.T) {
			t.Parallel()
			seen := []string{}
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				seen = append(seen, request.Method+" "+request.URL.RequestURI())
				if request.Method == http.MethodPost {
					_, _ = writer.Write([]byte(`{"id":9}`))
				}
				if request.Method == http.MethodDelete {
					writer.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "mutation-key", UserAgent: "test/1.0"})
			if err != nil {
				t.Fatal(err)
			}
			var diagnostics diag.Diagnostics
			createProfile(t.Context(), apiClient, endpoint, map[string]any{"name": "fixture"}, "integration", &diagnostics)
			updateProfile(t.Context(), apiClient, endpoint+"/9", map[string]any{"id": 9}, "integration", &diagnostics)
			deleteProfile(t.Context(), apiClient, endpoint+"/", types.StringValue("9"), "integration", &diagnostics)
			if diagnostics.HasError() || len(seen) != 3 {
				t.Fatalf("mutation routes failed: %v diagnostics=%v", seen, diagnostics)
			}
		})
	}
}

func TestIntegrationSchemaDataSourceSanitizesNestedSecrets(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/api/v1/notification/schema" {
			t.Fatalf("unexpected schema request %s %s", request.Method, request.URL.Path)
		}
		_, _ = writer.Write([]byte(`[{"fields":[{"name":"accessToken","privacy":"apiKey","value":"` + integrationSecretSentinel + `"}],"presets":[{"fields":[{"name":"password","type":"password","value":"` + integrationSecretSentinel + `"}]}]}]`))
	}))
	defer server.Close()
	apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "schema-datasource-key", UserAgent: "test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	instance := &customizationSchemaDataSource{client: apiClient, kind: "notification"}
	request, response := dataSourceRequest(t, instance, nil)
	instance.Read(t.Context(), request, response)
	var templates types.String
	response.Diagnostics.Append(response.State.GetAttribute(t.Context(), path.Root("templates_json"), &templates)...)
	if response.Diagnostics.HasError() || strings.Contains(templates.ValueString(), integrationSecretSentinel) || strings.Count(templates.ValueString(), `"value":null`) != 2 {
		t.Fatalf("schema data source leaked protected values: %s diagnostics=%v", templates.ValueString(), response.Diagnostics)
	}
}

func TestDownloadClientRefreshKeepsConfiguredFieldValues(t *testing.T) {
	t.Parallel()
	const planned = `{"audiobookCategory":"audiobooks","ebookCategory":"ebooks","host":"transmission.example.invalid","port":9091,"urlBase":"/transmission/"}`
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method + " " + request.URL.Path {
		case "GET /api/v1/downloadclient/schema":
			_, _ = writer.Write([]byte(`[{"implementation":"Transmission","configContract":"TransmissionSettings","fields":[{"name":"host"},{"name":"port"},{"name":"urlBase"},{"name":"audiobookCategory"},{"name":"ebookCategory"},{"name":"addPaused"},{"name":"username","privacy":"userName"},{"name":"password","privacy":"password","type":"password"}]}]`))
		case "POST /api/v1/downloadclient":
			_, _ = writer.Write([]byte(`{"id":7}`))
		case "GET /api/v1/downloadclient/7":
			_, _ = writer.Write([]byte(`{"id":7,"name":"Transmission","implementationName":"Transmission","implementation":"Transmission","configContract":"TransmissionSettings","enable":false,"protocol":"torrent","priority":1,"removeCompletedDownloads":true,"removeFailedDownloads":true,"copyUnmanagedDownloads":false,"audiobookTags":[],"ebookTags":[],"tags":[],"fields":[{"name":"addPaused","value":false},{"name":"audiobookCategory","value":"audiobooks"},{"name":"ebookCategory","value":"ebooks"},{"name":"host","value":"transmission.example.invalid"},{"name":"musicCategory","value":null},{"name":"olderTvPriority","value":0},{"name":"password","privacy":"password","type":"password","value":"` + integrationSecretSentinel + `"},{"name":"port","value":9091},{"name":"recentTvPriority","value":0},{"name":"tvDirectory","value":null},{"name":"urlBase","value":"/transmission/"},{"name":"useSsl","value":false},{"name":"username","privacy":"userName","value":null}]}`))
		default:
			t.Fatalf("unexpected download client request %s %s", request.Method, request.URL.RequestURI())
		}
	}))
	defer server.Close()
	apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "download-client-field-key", UserAgent: "test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	instance := &downloadClientResource{client: apiClient}
	model := downloadClientModel{ID: types.StringNull(), Name: types.StringValue("Transmission"), ImplementationName: types.StringNull(), Implementation: types.StringValue("Transmission"), ConfigContract: types.StringValue("TransmissionSettings"), Enable: types.BoolValue(false), TestOnApply: types.BoolValue(false), Tags: types.SetNull(types.Int64Type), FieldValuesJSON: types.StringValue(planned), FieldValuesSHA256: types.StringNull(), SecretFields: types.MapNull(types.StringType), ProtectedFieldNames: types.SetNull(types.StringType), Protocol: types.StringValue("torrent"), Priority: types.Int64Value(1), AudiobookTags: types.SetNull(types.Int64Type), EbookTags: types.SetNull(types.Int64Type), RemoveCompleted: types.BoolValue(true), RemoveFailed: types.BoolValue(true), CopyUnmanaged: types.BoolValue(false)}
	planState := stateForResource(t, instance, model)
	response := &resource.CreateResponse{State: emptyStateForResource(t, instance)}
	instance.Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(planState), Config: tfsdk.Config(planState)}, response)
	if response.Diagnostics.HasError() {
		t.Fatalf("create failed: %v", response.Diagnostics)
	}
	var state downloadClientModel
	response.Diagnostics.Append(response.State.Get(t.Context(), &state)...)
	if response.Diagnostics.HasError() || state.FieldValuesJSON.ValueString() != planned || strings.Contains(state.FieldValuesJSON.ValueString(), "addPaused") || strings.Contains(state.FieldValuesJSON.ValueString(), "username") || strings.Contains(response.State.Raw.String(), integrationSecretSentinel) {
		t.Fatalf("download client state adopted server defaults: %s diagnostics=%v", state.FieldValuesJSON.ValueString(), response.Diagnostics)
	}
	echoed, _, _ := integrationFieldState([]providerFieldAPI{{Name: "addPaused", Value: false}, {Name: "host", Value: "transmission.example.invalid"}, {Name: "port", Value: float64(9091)}}, types.StringNull())
	if !strings.Contains(echoed, "addPaused") || !strings.Contains(echoed, `"port":9091`) {
		t.Fatalf("import with no configured keys dropped server fields: %s", echoed)
	}
}

func TestNotificationTriggersMustMatchEnableBeforeTest(t *testing.T) {
	t.Parallel()
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests++ }))
	defer server.Close()
	apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "notification-test-key", UserAgent: "test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	instance := &notificationResource{client: apiClient}
	model := notificationModel{Name: types.StringValue("ntfy-media-updates"), Implementation: types.StringValue("Ntfy"), ConfigContract: types.StringValue("NtfySettings"), Enable: types.BoolValue(false), TestOnApply: types.BoolValue(false), Tags: types.SetNull(types.Int64Type), FieldValuesJSON: types.StringValue(`{"serverUrl":"https://ntfy.example.invalid","topics":["replay-media"]}`), SecretFields: types.MapNull(types.StringType), ProtectedFieldNames: types.SetNull(types.StringType), SupportedEvents: types.SetNull(types.StringType), OnGrab: types.BoolValue(true), OnReleaseImport: types.BoolValue(true), OnHealthIssue: types.BoolValue(true)}
	planState := stateForResource(t, instance, model)
	response := &resource.CreateResponse{State: emptyStateForResource(t, instance)}
	instance.Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(planState), Config: tfsdk.Config(planState)}, response)
	matched := false
	for _, diagnostic := range response.Diagnostics {
		if diagnostic.Summary() == "Notification enablement follows event triggers" {
			matched = true
		}
	}
	if !matched || requests != 0 {
		t.Fatalf("event triggers with enable=false reached the API requests=%d diagnostics=%v", requests, response.Diagnostics)
	}
	if notificationDerivedEnable(notificationModel{OnUpgrade: types.BoolValue(true)}) {
		t.Fatal("on_upgrade alone must not count as Chaptarr notification enablement")
	}
	if !notificationDerivedEnable(notificationModel{Implementation: types.StringValue("AudioBookShelf")}) {
		t.Fatal("AudioBookShelf must count as Chaptarr notification enablement")
	}
	if !notificationDerivedEnable(notificationModel{OnGrab: types.BoolValue(true)}) || notificationDerivedEnable(notificationModel{}) {
		t.Fatal("notification enablement did not follow Chaptarr event triggers")
	}
}

func TestIndexerRefreshReadsSupportsNarratorMetadata(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/indexer/1":
			_, _ = w.Write([]byte(`{"id":1,"name":"MAM","implementationName":"MyAnonamouse","implementation":"MyAnonamouse","configContract":"MyAnonamouseSettings","enable":false,"enableRss":true,"enableAutomaticSearch":true,"enableInteractiveSearch":true,"supportsRss":true,"supportsSearch":true,"supportsNarratorMetadata":true,"protocol":"torrent","priority":25,"downloadClientId":0,"fields":[]}`))
		case "/api/v1/indexer/2":
			_, _ = w.Write([]byte(`{"id":2,"name":"Torznab","implementationName":"Torznab","implementation":"Torznab","configContract":"TorznabSettings","enable":false,"enableRss":true,"enableAutomaticSearch":true,"enableInteractiveSearch":true,"supportsRss":true,"supportsSearch":true,"supportsNarratorMetadata":null,"protocol":"torrent","priority":25,"downloadClientId":0,"fields":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "indexer-narrator-key", UserAgent: "test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	instance := &indexerResource{client: apiClient}
	for _, tc := range []struct {
		id     string
		isNull bool
		want   bool
	}{
		{id: "1", isNull: false, want: true},
		{id: "2", isNull: true},
	} {
		state := emptyStateForResource(t, instance)
		model := indexerModel{ID: types.StringValue(tc.id)}
		var diagnostics diag.Diagnostics
		instance.refresh(t.Context(), &model, &state, &diagnostics)
		if diagnostics.HasError() {
			t.Fatalf("indexer %s refresh diagnostics: %v", tc.id, diagnostics)
		}
		if tc.isNull {
			if !model.SupportsNarratorMetadata.IsNull() {
				t.Fatalf("indexer %s supports_narrator_metadata = %v, want null", tc.id, model.SupportsNarratorMetadata)
			}
		} else if model.SupportsNarratorMetadata.IsNull() || model.SupportsNarratorMetadata.ValueBool() != tc.want {
			t.Fatalf("indexer %s supports_narrator_metadata = %v, want %v", tc.id, model.SupportsNarratorMetadata, tc.want)
		}
	}
}
