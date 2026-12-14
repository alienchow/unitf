package network_test

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/alienchow/unitf/internal/client"
	"github.com/alienchow/unitf/internal/provider"
	fwres "github.com/alienchow/unitf/internal/resources/network/firewall_policy"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

//go:embed testdata/*
var testDataFS embed.FS

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"unifi": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func getTestData(t *testing.T, filename string) string {
	b, err := testDataFS.ReadFile("testdata/" + filename)
	if err != nil {
		t.Fatalf("Failed to load testdata %s: %s", filename, err)
	}
	return string(b)
}

func TestAccFirewallPolicyResource_SchemaValidation(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             getTestData(t, "policy_valid.tf"),
				ExpectError:        nil,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestFirewallPolicyResource_ReadUpdate_6019(t *testing.T) {
	var mu sync.Mutex
	idx := 10000
	cfgTrue := true
	reportFalse := false
	var stored client.FirewallPolicyDto

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/firewall/policies":
			var req client.FirewallPolicyDto
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if req.Index != nil {
				http.Error(w, "Unknown request body property '$.index'", http.StatusBadRequest)
				return
			}
			req.ID = "pol-1"
			if req.Index == nil {
				req.Index = &idx
			}
			if req.ReportFlowEnabled == nil {
				req.ReportFlowEnabled = &reportFalse
			}
			req.Metadata = &client.MetadataDto{Origin: "USER_DEFINED", Configurable: &cfgTrue}
			stored = req
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodGet && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/firewall/policies/pol-1":
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodPut && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/firewall/policies/pol-1":
			var req client.FirewallPolicyDto
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if req.Index != nil {
				http.Error(w, "Unknown request body property '$.index'", http.StatusBadRequest)
				return
			}
			req.ID = "pol-1"
			if req.Index == nil {
				req.Index = &idx
			}
			if req.ReportFlowEnabled == nil {
				req.ReportFlowEnabled = &reportFalse
			}
			req.Metadata = &client.MetadataDto{Origin: "USER_DEFINED", Configurable: &cfgTrue}
			stored = req
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	cfgCreate := fmt.Sprintf(`
provider "unifi" {
  host     = %q
  api_key  = "test-key"
  insecure = true
}
resource "unifi_firewall_policy" "iot" {
  site_id         = "site-1"
  name            = "Allow IoT Control"
  enabled         = true
  logging_enabled = false
  action = {
    type                 = "ALLOW"
    allow_return_traffic = true
  }
  ip_protocol_scope = {
    ip_version = "IPV4"
  }
  connection_state_filter = ["NEW"]
  source = {
    zone_id = "z-int"
    traffic_filter = {
      type = "MAC_ADDRESS"
      mac_address_filter = {
        mac_addresses = ["aa:bb:cc:dd:ee:ff"]
      }
    }
  }
  destination = {
    zone_id = "z-iot"
    traffic_filter = {
      type = "IP_ADDRESS"
      ip_address_filter = {
        type                     = "TRAFFIC_MATCHING_LIST"
        traffic_matching_list_id = "tml-1"
      }
      port_filter = {
        type = "PORTS"
        items = [
          { type = "PORT_NUMBER", value = "443" }
        ]
      }
    }
  }
}
`, ts.URL)

	cfgUpdate := fmt.Sprintf(`
provider "unifi" {
  host     = %q
  api_key  = "test-key"
  insecure = true
}
resource "unifi_firewall_policy" "iot" {
  site_id         = "site-1"
  name            = "Allow IoT Control"
  enabled         = true
  logging_enabled = true
  action = {
    type                 = "ALLOW"
    allow_return_traffic = true
  }
  ip_protocol_scope = {
    ip_version = "IPV4"
  }
  connection_state_filter = ["NEW", "ESTABLISHED"]
  source = {
    zone_id = "z-int"
    traffic_filter = {
      type = "MAC_ADDRESS"
      mac_address_filter = {
        mac_addresses = ["aa:bb:cc:dd:ee:ff"]
      }
    }
  }
  destination = {
    zone_id = "z-iot"
    traffic_filter = {
      type = "IP_ADDRESS"
      ip_address_filter = {
        type                     = "TRAFFIC_MATCHING_LIST"
        traffic_matching_list_id = "tml-1"
      }
      port_filter = {
        type = "PORTS"
        items = [
          { type = "PORT_NUMBER", value = "443" }
        ]
      }
    }
  }
}
`, ts.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfgCreate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "id", "pol-1"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "index", "10000"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "metadata.origin", "USER_DEFINED"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "action.type", "ALLOW"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "action.allow_return_traffic", "true"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "source.traffic_filter.type", "MAC_ADDRESS"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "source.traffic_filter.mac_address_filter.mac_addresses.0", "aa:bb:cc:dd:ee:ff"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "destination.traffic_filter.ip_address_filter.traffic_matching_list_id", "tml-1"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "destination.traffic_filter.port_filter.items.0.value", "443"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "connection_state_filter.0", "NEW"),
				),
			},
			{
				Config: cfgUpdate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "logging_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_firewall_policy.iot", "connection_state_filter.#", "2"),
				),
			},
		},
	})
}

func TestFirewallPolicyResource_UpgradeStateV0(t *testing.T) {
	ctx := context.Background()
	r := fwres.NewFirewallPolicyResource().(fwresource.ResourceWithUpgradeState)
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)

	upgrader, ok := r.UpgradeState(ctx)[0]
	if !ok {
		t.Fatal("missing v0 state upgrader")
	}

	rawV0 := []byte(`{"id":"pol-1","site_id":"site-1","name":"Block Inter-VLAN","enabled":true,"logging":false,"action":{"accept":null,"block":null}}`)
	resp := fwresource.UpgradeStateResponse{
		State: tfsdk.State{Schema: schemaResp.Schema},
	}
	upgrader.StateUpgrader(ctx, fwresource.UpgradeStateRequest{
		RawState: &tfprotov6.RawState{JSON: rawV0},
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("UpgradeState error: %v", resp.Diagnostics)
	}
	var upgraded fwres.FirewallPolicyResourceModel
	if diags := resp.State.Get(ctx, &upgraded); diags.HasError() {
		t.Fatalf("State.Get error: %v", diags)
	}
	if upgraded.ID.ValueString() != "pol-1" || upgraded.SiteID.ValueString() != "site-1" || !upgraded.Enabled.ValueBool() {
		t.Fatalf("unexpected upgraded state: %+v", upgraded)
	}
}
