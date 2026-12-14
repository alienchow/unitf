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
	wifires "github.com/alienchow/unitf/internal/resources/network/wifi_broadcast"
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

func TestAccWifiBroadcastResource_SchemaValidation(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             getTestData(t, "broadcast_valid.tf"),
				ExpectError:        nil,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestWifiBroadcastResource_ReadUpdate_6019(t *testing.T) {
	var mu sync.Mutex
	cfgTrue := true
	var stored client.WifiBroadcastDto

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/wifi/broadcasts":
			var req client.WifiBroadcastDto
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.ID = "w-iot"
			req.Metadata = &client.MetadataDto{Origin: "USER_DEFINED", Configurable: &cfgTrue}
			stored = req
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodGet && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/wifi/broadcasts/w-iot":
			// Simulate UniFi omitting passphrase on GET.
			respCopy := stored
			if respCopy.SecurityConfiguration != nil {
				secCopy := *respCopy.SecurityConfiguration
				secCopy.Passphrase = ""
				respCopy.SecurityConfiguration = &secCopy
			}
			_ = json.NewEncoder(w).Encode(respCopy)
		case r.Method == http.MethodPut && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/wifi/broadcasts/w-iot":
			var req client.WifiBroadcastDto
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.ID = "w-iot"
			req.Metadata = &client.MetadataDto{Origin: "USER_DEFINED", Configurable: &cfgTrue}
			stored = req
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodDelete && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/wifi/broadcasts/w-iot":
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
resource "unifi_wifi_broadcast" "iot" {
  site_id                                 = "site-1"
  name                                    = "IoT"
  type                                    = "IOT_OPTIMIZED"
  enabled                                 = true
  network_id                              = "net-iot"
  client_isolation_enabled                = true
  multicast_to_unicast_conversion_enabled = true
  security_configuration = {
    type       = "WPA2_PERSONAL"
    passphrase = "test-passphrase-value"
  }
}
`, ts.URL)

	cfgUpdate := fmt.Sprintf(`
provider "unifi" {
  host     = %q
  api_key  = "test-key"
  insecure = true
}
resource "unifi_wifi_broadcast" "iot" {
  site_id                                 = "site-1"
  name                                    = "IoT"
  type                                    = "STANDARD"
  enabled                                 = true
  network_id                              = "net-iot"
  client_isolation_enabled                = false
  multicast_to_unicast_conversion_enabled = true
  security_configuration = {
    type       = "WPA2_PERSONAL"
    passphrase = "test-passphrase-value"
  }
}
`, ts.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfgCreate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "id", "w-iot"),
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "name", "IoT"),
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "type", "IOT_OPTIMIZED"),
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "enabled", "true"),
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "network_id", "net-iot"),
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "client_isolation_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "multicast_to_unicast_conversion_enabled", "true"),
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "metadata.origin", "USER_DEFINED"),
				),
			},
			{
				Config: cfgUpdate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "type", "STANDARD"),
					resource.TestCheckResourceAttr("unifi_wifi_broadcast.iot", "client_isolation_enabled", "false"),
				),
			},
		},
	})
}

func TestWifiBroadcastResource_UpgradeStateV0(t *testing.T) {
	ctx := context.Background()
	r := wifires.NewWifiBroadcastResource().(fwresource.ResourceWithUpgradeState)
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)

	upgrader, ok := r.UpgradeState(ctx)[0]
	if !ok {
		t.Fatal("missing v0 state upgrader")
	}

	rawV0 := []byte(`{"id":"w-iot","site_id":"site-1","name":"IoT","enabled":true,"ssid":"IoT","network_id":"net-iot","security":"WPA2"}`)
	resp := fwresource.UpgradeStateResponse{
		State: tfsdk.State{Schema: schemaResp.Schema},
	}
	upgrader.StateUpgrader(ctx, fwresource.UpgradeStateRequest{
		RawState: &tfprotov6.RawState{JSON: rawV0},
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("UpgradeState error: %v", resp.Diagnostics)
	}
	var upgraded wifires.WifiBroadcastResourceModel
	if diags := resp.State.Get(ctx, &upgraded); diags.HasError() {
		t.Fatalf("State.Get error: %v", diags)
	}
	if upgraded.ID.ValueString() != "w-iot" || upgraded.NetworkID.ValueString() != "net-iot" {
		t.Fatalf("unexpected upgraded state: %+v", upgraded)
	}
}
