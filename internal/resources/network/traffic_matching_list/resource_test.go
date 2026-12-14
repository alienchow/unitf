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
	tmlres "github.com/alienchow/unitf/internal/resources/network/traffic_matching_list"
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

func TestAccTrafficMatchingListResource_SchemaValidation(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             getTestData(t, "list_valid.tf"),
				ExpectError:        nil,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestTrafficMatchingListResource_ReadUpdate_6019(t *testing.T) {
	var mu sync.Mutex
	stored := client.TrafficMatchingListDto{
		ID:   "tml-ports-1",
		Name: "Gateway Access Ports",
		Type: "PORTS",
		Items: []client.TrafficMatchingListItemDto{
			{Type: "PORT_NUMBER", Value: "80"},
			{Type: "PORT_NUMBER", Value: "443"},
		},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/traffic-matching-lists":
			var req client.TrafficMatchingListDto
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.ID = stored.ID
			stored = req
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodGet && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/traffic-matching-lists/tml-ports-1":
			_ = json.NewEncoder(w).Encode(stored)
		case r.Method == http.MethodPut && r.URL.Path == "/proxy/network/integration/v1/sites/site-1/traffic-matching-lists/tml-ports-1":
			var req client.TrafficMatchingListDto
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.ID = stored.ID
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
resource "unifi_traffic_matching_list" "ports" {
  site_id = "site-1"
  name    = "Gateway Access Ports"
  type    = "PORTS"
  items = [
    { type = "PORT_NUMBER", value = "80" },
    { type = "PORT_NUMBER", value = "443" },
  ]
}
`, ts.URL)

	cfgUpdate := fmt.Sprintf(`
provider "unifi" {
  host     = %q
  api_key  = "test-key"
  insecure = true
}
resource "unifi_traffic_matching_list" "ports" {
  site_id = "site-1"
  name    = "Gateway Access Ports"
  type    = "PORTS"
  items = [
    { type = "PORT_NUMBER", value = "80" },
    { type = "PORT_NUMBER", value = "443" },
    { type = "PORT_NUMBER", value = "22" },
  ]
}
`, ts.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfgCreate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "id", "tml-ports-1"),
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "items.#", "2"),
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "items.0.type", "PORT_NUMBER"),
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "items.0.value", "80"),
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "ports.#", "2"),
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "ports.1", "443"),
				),
			},
			{
				Config: cfgUpdate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "items.#", "3"),
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "items.2.value", "22"),
					resource.TestCheckResourceAttr("unifi_traffic_matching_list.ports", "ports.2", "22"),
				),
			},
		},
	})
}

func TestTrafficMatchingListResource_UpgradeStateV0(t *testing.T) {
	ctx := context.Background()
	r := tmlres.NewTrafficMatchingListResource().(fwresource.ResourceWithUpgradeState)
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)

	upgrader, ok := r.UpgradeState(ctx)[0]
	if !ok {
		t.Fatal("missing v0 state upgrader")
	}

	rawV0 := []byte(`{"id":"tml-1","site_id":"site-1","name":"RFC1918","type":"IPV4_ADDRESSES","addresses":[],"ports":[]}`)
	resp := fwresource.UpgradeStateResponse{
		State: tfsdk.State{Schema: schemaResp.Schema},
	}
	upgrader.StateUpgrader(ctx, fwresource.UpgradeStateRequest{
		RawState: &tfprotov6.RawState{JSON: rawV0},
	}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("UpgradeState error: %v", resp.Diagnostics)
	}
	var upgraded tmlres.TrafficMatchingListResourceModel
	if diags := resp.State.Get(ctx, &upgraded); diags.HasError() {
		t.Fatalf("State.Get error: %v", diags)
	}
	if upgraded.ID.ValueString() != "tml-1" || upgraded.SiteID.ValueString() != "site-1" || upgraded.Type.ValueString() != "IPV4_ADDRESSES" {
		t.Fatalf("unexpected upgraded state: %+v", upgraded)
	}
}
