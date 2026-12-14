package network_test

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
	"testing"

	"github.com/alienchow/unitf/internal/client"
	"github.com/alienchow/unitf/internal/provider"
	netres "github.com/alienchow/unitf/internal/resources/network/network"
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

func TestAccNetworkResource_SchemaValidation(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             getTestData(t, "network_valid.tf"),
				ExpectError:        nil,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config:             getTestData(t, "network_invalid.tf"),
				ExpectError:        regexp.MustCompile(`Invalid Attribute Value Match`),
				ExpectNonEmptyPlan: false,
				PlanOnly:           true,
			},
		},
	})
}

func TestNetworkResource_ReadUpdate_6019(t *testing.T) {
	var mu sync.Mutex
	isDefault := false
	cfgTrue := true
	var stored client.NetworkDto

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/networks":
			var req client.NetworkDto
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.ID = "net-home"
			req.Default = &isDefault
			req.Metadata = &client.MetadataDto{Origin: "USER_DEFINED", Configurable: &cfgTrue}
			stored = req
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodGet && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/networks/net-home":
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodPut && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/networks/net-home":
			var req client.NetworkDto
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.ID = "net-home"
			req.Default = &isDefault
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
resource "unifi_network" "home" {
  site_id                 = "site-1"
  name                    = "Home"
  management              = "GATEWAY"
  enabled                 = true
  vlan_id                 = 10
  zone_id                 = "z-internal"
  isolation_enabled       = false
  mdns_forwarding_enabled = true
  ipv4_configuration = {
    auto_scale_enabled = false
    host_ip_address    = "10.10.0.1"
    prefix_length      = 16
    dhcp_configuration = {
      mode                             = "SERVER"
      dns_server_ip_addresses_override = ["10.10.10.10", "1.1.1.1"]
      lease_time_seconds               = 86400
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
resource "unifi_network" "home" {
  site_id                 = "site-1"
  name                    = "Home"
  management              = "GATEWAY"
  enabled                 = true
  vlan_id                 = 10
  zone_id                 = "z-internal"
  isolation_enabled       = true
  mdns_forwarding_enabled = true
  ipv4_configuration = {
    auto_scale_enabled = false
    host_ip_address    = "10.10.0.1"
    prefix_length      = 16
    dhcp_configuration = {
      mode                             = "SERVER"
      dns_server_ip_addresses_override = ["10.10.10.10", "9.9.9.9"]
      lease_time_seconds               = 86400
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
					resource.TestCheckResourceAttr("unifi_network.home", "id", "net-home"),
					resource.TestCheckResourceAttr("unifi_network.home", "vlan_id", "10"),
					resource.TestCheckResourceAttr("unifi_network.home", "zone_id", "z-internal"),
					resource.TestCheckResourceAttr("unifi_network.home", "mdns_forwarding_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_network.home", "isolation_enabled", "false"),
					resource.TestCheckResourceAttr("unifi_network.home", "ipv4_configuration.host_ip_address", "10.10.0.1"),
					resource.TestCheckResourceAttr("unifi_network.home", "ipv4_configuration.prefix_length", "16"),
					resource.TestCheckResourceAttr("unifi_network.home", "ipv4_configuration.dhcp_configuration.dns_server_ip_addresses_override.0", "10.10.10.10"),
				),
			},
			{
				Config: cfgUpdate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_network.home", "isolation_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_network.home", "ipv4_configuration.dhcp_configuration.dns_server_ip_addresses_override.1", "9.9.9.9"),
				),
			},
		},
	})
}

func TestNetworkResource_UpgradeStateV0(t *testing.T) {
	ctx := context.Background()
	r := netres.NewNetworkResource().(fwresource.ResourceWithUpgradeState)
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)

	upgrader, ok := r.UpgradeState(ctx)[0]
	if !ok {
		t.Fatal("missing v0 state upgrader")
	}

	rawV0 := []byte(`{"id":"net-1","site_id":"site-1","name":"Home","type":"GATEWAY_MANAGED","gateway_managed":{"vlan_id":10,"ipv4":null}}`)
	resp := fwresource.UpgradeStateResponse{
		State: tfsdk.State{Schema: schemaResp.Schema},
	}
	upgrader.StateUpgrader(ctx, fwresource.UpgradeStateRequest{
		RawState: &tfprotov6.RawState{JSON: rawV0},
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("UpgradeState error: %v", resp.Diagnostics)
	}
	var upgraded netres.NetworkResourceModel
	if diags := resp.State.Get(ctx, &upgraded); diags.HasError() {
		t.Fatalf("State.Get error: %v", diags)
	}
	if upgraded.ID.ValueString() != "net-1" || upgraded.SiteID.ValueString() != "site-1" || upgraded.Name.ValueString() != "Home" {
		t.Fatalf("unexpected upgraded state: %+v", upgraded)
	}
}
