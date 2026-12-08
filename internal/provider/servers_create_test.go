package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// forgeServer is a server as Forge's organization API returns it after create.
const forgeServer = `{"data": {"id": "1048576", "type": "servers", "attributes": {
  "name": "astra-spike",
  "ip_address": "203.0.113.20",
  "private_ip_address": "10.10.0.5",
  "region": "syd1",
  "size": "s-1vcpu-1gb",
  "is_ready": false,
  "revoked": false,
  "ssh_port": 22,
  "php_cli_version": "php84",
  "timezone": "UTC",
  "created_at": "2026-12-08T01:00:00.000000Z",
  "updated_at": "2026-12-08T01:00:00.000000Z"
}}}`

// Creating a DigitalOcean server with only the ocean2 block configured plans,
// applies without leaving unknown values in state, sends only the configured
// provider block, and then plans no changes (no replacement loop).
func TestServersCreateOcean2(t *testing.T) {
	forge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /orgs/example/servers":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode create body: %s", err)
			}
			if body["provider"] != "ocean2" {
				t.Errorf("create body provider = %v, want ocean2", body["provider"])
			}
			if _, ok := body["cloud_provider"]; ok {
				t.Errorf("create body uses cloud_provider; the API field is provider")
			}
			for _, unused := range []string{"akamai", "aws", "custom", "hetzner", "laravel", "vultr", "database_type", "team_id"} {
				if _, ok := body[unused]; ok {
					t.Errorf("create body includes unset %q: %v", unused, body)
				}
			}
			if o, _ := body["ocean2"].(map[string]any); o["region_id"] != "syd1" || (o["size_id"] != "s-1vcpu-1gb" && o["size_id"] != "s-1vcpu-2gb") || len(o) != 2 {
				t.Errorf("unexpected ocean2 block: %v", body["ocean2"])
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(forgeServer))
		case "GET /orgs/example/servers/1048576":
			_, _ = w.Write([]byte(forgeServer))
		case "DELETE /orgs/example/servers/1048576":
			w.WriteHeader(http.StatusAccepted)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer forge.Close()

	cfg := func(size string) string {
		return fmt.Sprintf(`
provider "laravelforge" {
  endpoint  = %q
  api_token = "test"
}

resource "laravelforge_servers" "spike" {
  organization   = "example"
  name           = "astra-spike"
  type           = "web"
  cloud_provider = "ocean2"
  credential_id  = "333356"
  ubuntu_version = "24.04"
  php_version    = "php84"

  ocean2 = {
    region_id = "syd1"
    size_id   = %q
  }
}
`, forge.URL, size)
	}
	config := cfg("s-1vcpu-1gb")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("laravelforge_servers.spike", "id", "1048576"),
					resource.TestCheckResourceAttr("laravelforge_servers.spike", "ip_address", "203.0.113.20"),
					resource.TestCheckNoResourceAttr("laravelforge_servers.spike", "aws"),
				),
			},
			{
				Config:   config,
				PlanOnly: true, // fails if the second plan wants any change
			},
			{
				// Changing a nested provider block (no update endpoint) replaces the server.
				Config: cfg("s-1vcpu-2gb"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("laravelforge_servers.spike", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
		},
	})
}
