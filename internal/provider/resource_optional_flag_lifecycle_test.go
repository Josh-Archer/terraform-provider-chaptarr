package provider

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// echoCollectionServer stores JSON objects posted to collection and echoes
// them back on GET/PUT, assigning id 7 to the created object.
func echoCollectionServer(t *testing.T, collection string) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	var stored map[string]any
	item := collection + "/7"
	return httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		writer.Header().Set("Content-Type", "application/json")
		decode := func() map[string]any {
			raw, _ := io.ReadAll(request.Body)
			var object map[string]any
			if err := json.Unmarshal(raw, &object); err != nil {
				t.Errorf("invalid request body: %v", err)
			}
			object["id"] = 7
			return object
		}
		switch {
		case request.Method == http.MethodPost && request.URL.Path == collection:
			stored = decode()
			_ = json.NewEncoder(writer).Encode(stored)
		case request.Method == http.MethodPut && request.URL.Path == item:
			stored = decode()
			_ = json.NewEncoder(writer).Encode(stored)
		case request.Method == http.MethodGet && request.URL.Path == item:
			if stored == nil {
				writer.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(writer).Encode(stored)
		case request.Method == http.MethodDelete && request.URL.Path == item:
			stored = nil
			writer.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request %s %s", request.Method, request.URL.RequestURI())
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
}

func optionalFlagProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"chaptarr": providerserver.NewProtocol6WithError(New("test")()),
	}
}

func TestRemotePathMappingLifecycleWithoutTestBeforeApply(t *testing.T) {
	server := echoCollectionServer(t, "/api/v1/remotepathmapping")
	defer server.Close()

	config := fmt.Sprintf(`
provider "chaptarr" {
  url     = %q
  api_key = "lifecycle-test-key"
}

resource "chaptarr_remote_path_mapping" "test" {
  download_client_id = 1
  remote_path        = "/downloads/books"
  local_path         = "/mnt/downloads/books"
}
`, server.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: optionalFlagProviderFactories(),
		Steps: []resource.TestStep{
			{
				// Omitting the opt-in probe flag must not make create fail with
				// "Provider produced inconsistent result after apply".
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("chaptarr_remote_path_mapping.test", "id", "7"),
					resource.TestCheckResourceAttr("chaptarr_remote_path_mapping.test", "test_before_apply", "false"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// Importing must not leave a perpetual false -> null diff.
				Config:            config,
				ResourceName:      "chaptarr_remote_path_mapping.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestRootFolderLifecycleWithoutAllowDestroy(t *testing.T) {
	server := echoCollectionServer(t, "/api/v1/rootfolder")
	defer server.Close()

	config := func(extra string) string {
		return fmt.Sprintf(`
provider "chaptarr" {
  url     = %q
  api_key = "lifecycle-test-key"
}

resource "chaptarr_root_folder" "test" {
  name        = "Audiobooks"
  path        = "/library/audiobooks"
  folder_type = "audiobook"
%s}
`, server.URL, extra)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: optionalFlagProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("chaptarr_root_folder.test", "id", "7"),
					resource.TestCheckResourceAttr("chaptarr_root_folder.test", "allow_destroy", "false"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config:            config(""),
				ResourceName:      "chaptarr_root_folder.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					// Write-only and server-echo fields are not part of this regression.
					"password",
				},
			},
			{
				// The documented two-step destroy still works.
				Config: config("  allow_destroy = true\n"),
				Check:  resource.TestCheckResourceAttr("chaptarr_root_folder.test", "allow_destroy", "true"),
			},
		},
	})
}
