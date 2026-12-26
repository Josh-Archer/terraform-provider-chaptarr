package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Josh-Archer/terraform-provider-chaptarr/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// lowercasingTagServer mimics Chaptarr, which stores tag labels lowercased on
// both create and update (verified against native Chaptarr 0.9.929).
func lowercasingTagServer(t *testing.T) (*client.Client, func(string)) {
	t.Helper()
	var mu sync.Mutex
	stored := ""
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch request.Method + " " + request.URL.Path {
		case "POST /api/v1/tag", "PUT /api/v1/tag/27":
			body, _ := io.ReadAll(request.Body)
			var sent tagAPI
			if err := json.Unmarshal(body, &sent); err != nil {
				t.Errorf("invalid tag body %q: %v", body, err)
			}
			stored = strings.ToLower(sent.Label)
			_, _ = writer.Write([]byte(`{"id":27,"label":"` + stored + `"}`))
		case "GET /api/v1/tag/27":
			_, _ = writer.Write([]byte(`{"id":27,"label":"` + stored + `"}`))
		default:
			t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	apiClient, err := client.New(client.Config{BaseURL: server.URL, APIKey: "tag-case-key", UserAgent: "test/1.0"})
	if err != nil {
		t.Fatal(err)
	}
	return apiClient, func(label string) { mu.Lock(); stored = label; mu.Unlock() }
}

func TestTagKeepsConfiguredLabelWhenChaptarrLowercasesIt(t *testing.T) {
	t.Parallel()
	apiClient, setServerLabel := lowercasingTagServer(t)
	instance := &tagResource{client: apiClient}

	createPlan := stateForResource(t, instance, tagModel{ID: types.StringNull(), Label: types.StringValue("Kids Audio")})
	createResponse := &resource.CreateResponse{State: emptyStateForResource(t, instance)}
	instance.Create(t.Context(), resource.CreateRequest{Plan: tfsdk.Plan(createPlan)}, createResponse)
	var created tagModel
	createResponse.Diagnostics.Append(createResponse.State.Get(t.Context(), &created)...)
	if createResponse.Diagnostics.HasError() || created.ID.ValueString() != "27" || created.Label.ValueString() != "Kids Audio" {
		t.Fatalf("create must keep the configured label: %#v diagnostics=%v", created, createResponse.Diagnostics)
	}

	updatePlan := stateForResource(t, instance, tagModel{ID: types.StringValue("27"), Label: types.StringValue(" Adult Fiction ")})
	updateResponse := &resource.UpdateResponse{State: emptyStateForResource(t, instance)}
	instance.Update(t.Context(), resource.UpdateRequest{Plan: tfsdk.Plan(updatePlan)}, updateResponse)
	var updated tagModel
	updateResponse.Diagnostics.Append(updateResponse.State.Get(t.Context(), &updated)...)
	if updateResponse.Diagnostics.HasError() || updated.Label.ValueString() != " Adult Fiction " {
		t.Fatalf("update must keep the configured label: %#v diagnostics=%v", updated, updateResponse.Diagnostics)
	}

	// Refresh with no server change keeps the configured spelling (no diff).
	var diagnostics diag.Diagnostics
	refreshed := updated
	refreshState := stateForResource(t, instance, refreshed)
	instance.refresh(t.Context(), &refreshed, &refreshState, &diagnostics)
	if diagnostics.HasError() || refreshed.Label.ValueString() != " Adult Fiction " {
		t.Fatalf("refresh reported false drift: %#v diagnostics=%v", refreshed, diagnostics)
	}

	// A real server-side rename is still drift.
	setServerLabel("renamed in ui")
	instance.refresh(t.Context(), &refreshed, &refreshState, &diagnostics)
	if diagnostics.HasError() || refreshed.Label.ValueString() != "renamed in ui" {
		t.Fatalf("refresh missed server rename: %#v diagnostics=%v", refreshed, diagnostics)
	}
}

func TestTagLabelState(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		prior  types.String
		server string
		want   string
	}{
		{"mixed case kept", types.StringValue("Kids"), "kids", "Kids"},
		{"surrounding space kept", types.StringValue("  kids "), "kids", "  kids "},
		{"identical", types.StringValue("kids"), "kids", "kids"},
		{"rename is drift", types.StringValue("Kids"), "adults", "adults"},
		{"server case is not folded", types.StringValue("kids"), "Kids", "Kids"},
		{"import has no prior", types.StringNull(), "kids", "kids"},
		{"unknown prior", types.StringUnknown(), "kids", "kids"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := tagLabelState(test.prior, test.server); got.IsNull() || got.IsUnknown() || got.ValueString() != test.want {
				t.Fatalf("tagLabelState(%v, %q) = %v, want %q", test.prior, test.server, got, test.want)
			}
		})
	}
}
