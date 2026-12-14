package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alienchow/unitf/internal/client"
)

func TestCompat6019_TrafficMatchingList_RoundTrip(t *testing.T) {
	rawIP := `{
		"id": "21358fe2-3299-4195-bae8-1b56ddfa8235",
		"name": "Local Networks RFC1918",
		"type": "IPV4_ADDRESSES",
		"items": [
			{"type": "SUBNET", "value": "10.0.0.0/8"},
			{"type": "SUBNET", "value": "172.16.0.0/12"},
			{"type": "IP_ADDRESS", "value": "192.168.1.1"}
		]
	}`
	var ipList client.TrafficMatchingListDto
	if err := json.Unmarshal([]byte(rawIP), &ipList); err != nil {
		t.Fatalf("unmarshal IP TML: %v", err)
	}
	if len(ipList.Items) != 3 || ipList.Items[0].Type != "SUBNET" || ipList.Items[0].Value != "10.0.0.0/8" || ipList.Items[2].Value != "192.168.1.1" {
		t.Fatalf("unexpected IP TML items: %+v", ipList.Items)
	}
	marshaledIP, err := json.Marshal(ipList)
	if err != nil {
		t.Fatalf("marshal IP TML: %v", err)
	}
	var ipRT client.TrafficMatchingListDto
	if err := json.Unmarshal(marshaledIP, &ipRT); err != nil {
		t.Fatalf("round-trip unmarshal IP TML: %v", err)
	}
	if len(ipRT.Items) != 3 || ipRT.Items[1].Value != "172.16.0.0/12" {
		t.Fatalf("IP TML round-trip mismatch: %+v", ipRT)
	}

	rawPorts := `{
		"id": "2cfe9396-8916-4667-a091-dfdd1183c732",
		"name": "Gateway Access Ports",
		"type": "PORTS",
		"items": [
			{"type": "PORT_NUMBER", "value": 80},
			{"type": "PORT_NUMBER", "value": 443},
			{"type": "PORT_NUMBER", "value": "22"}
		]
	}`
	var portList client.TrafficMatchingListDto
	if err := json.Unmarshal([]byte(rawPorts), &portList); err != nil {
		t.Fatalf("unmarshal Port TML: %v", err)
	}
	if len(portList.Items) != 3 || portList.Items[0].Value != "80" || portList.Items[1].Value != "443" || portList.Items[2].Value != "22" {
		t.Fatalf("unexpected Port TML items: %+v", portList.Items)
	}

	// Verify PORT_NUMBER marshals value as a JSON number for UniFi OS 6.0.19.
	marshaledPorts, err := json.Marshal(portList)
	if err != nil {
		t.Fatalf("marshal Port TML: %v", err)
	}
	var wireCheck struct {
		Items []struct {
			Type  string `json:"type"`
			Value any    `json:"value"`
		} `json:"items"`
	}
	if err := json.Unmarshal(marshaledPorts, &wireCheck); err != nil {
		t.Fatalf("decode wire port TML: %v", err)
	}
	if _, ok := wireCheck.Items[0].Value.(float64); !ok {
		t.Fatalf("expected PORT_NUMBER value to marshal as JSON number, got %T (%v)", wireCheck.Items[0].Value, wireCheck.Items[0].Value)
	}
}

func TestCompat6019_FirewallPolicy_RoundTrip(t *testing.T) {
	raw := `{
		"id": "633ffbd3-eb38-4124-bea2-be8a05b8382b",
		"name": "Allow IoT Control",
		"description": "Allow Home MAC to IoT ports",
		"enabled": true,
		"index": 10000,
		"metadata": {"origin": "USER_DEFINED", "configurable": true},
		"action": {"type": "ALLOW", "allowReturnTraffic": true},
		"source": {
			"zoneId": "z-internal",
			"trafficFilter": {
				"type": "MAC_ADDRESS",
				"macAddressFilter": {"macAddresses": ["aa:bb:cc:dd:ee:ff"], "matchOpposite": false}
			}
		},
		"destination": {
			"zoneId": "z-iot",
			"trafficFilter": {
				"type": "IP_ADDRESS",
				"ipAddressFilter": {
					"type": "TRAFFIC_MATCHING_LIST",
					"matchOpposite": false,
					"trafficMatchingListId": "tml-ip-1"
				},
				"portFilter": {
					"type": "PORTS",
					"matchOpposite": false,
					"items": [{"type": "PORT_NUMBER", "value": 443}]
				}
			}
		},
		"ipProtocolScope": {
			"ipVersion": "IPV4",
			"protocolFilter": {
				"type": "NAMED_PROTOCOL",
				"matchOpposite": false,
				"protocol": {"name": "TCP"}
			}
		},
		"connectionStateFilter": ["NEW", "ESTABLISHED", "RELATED"],
		"loggingEnabled": true,
		"reportFlowEnabled": false
	}`

	var pol client.FirewallPolicyDto
	if err := json.Unmarshal([]byte(raw), &pol); err != nil {
		t.Fatalf("unmarshal firewall policy: %v", err)
	}
	if pol.Action == nil || pol.Action.Type != "ALLOW" || pol.Action.AllowReturnTraffic == nil || !*pol.Action.AllowReturnTraffic {
		t.Fatalf("unexpected action: %+v", pol.Action)
	}
	if pol.Index == nil || *pol.Index != 10000 {
		t.Fatalf("unexpected index: %v", pol.Index)
	}
	if pol.Metadata == nil || pol.Metadata.Origin != "USER_DEFINED" || pol.Metadata.Configurable == nil || !*pol.Metadata.Configurable {
		t.Fatalf("unexpected metadata: %+v", pol.Metadata)
	}
	if !pol.LoggingEnabled || pol.ReportFlowEnabled == nil || *pol.ReportFlowEnabled {
		t.Fatalf("unexpected logging/reportFlow: logging=%v report=%v", pol.LoggingEnabled, pol.ReportFlowEnabled)
	}
	if len(pol.ConnectionStateFilter) != 3 || pol.ConnectionStateFilter[0] != "NEW" {
		t.Fatalf("unexpected connectionStateFilter: %+v", pol.ConnectionStateFilter)
	}
	if pol.Source == nil || pol.Source.TrafficFilter == nil || pol.Source.TrafficFilter.MACAddressFilter == nil || pol.Source.TrafficFilter.MACAddressFilter.MACAddresses[0] != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("unexpected source filter: %+v", pol.Source)
	}
	if pol.Destination == nil || pol.Destination.TrafficFilter == nil || pol.Destination.TrafficFilter.IPAddressFilter == nil || pol.Destination.TrafficFilter.PortFilter == nil {
		t.Fatalf("unexpected destination dual filter: %+v", pol.Destination)
	}
	if pol.Destination.TrafficFilter.PortFilter.Items[0].Value != "443" {
		t.Fatalf("unexpected port filter item: %+v", pol.Destination.TrafficFilter.PortFilter.Items)
	}
	if pol.IPProtocolScope == nil || pol.IPProtocolScope.ProtocolFilter == nil || pol.IPProtocolScope.ProtocolFilter.Protocol == nil || pol.IPProtocolScope.ProtocolFilter.Protocol.Name != "TCP" {
		t.Fatalf("unexpected protocol scope: %+v", pol.IPProtocolScope)
	}

	b, err := json.Marshal(pol)
	if err != nil {
		t.Fatalf("marshal firewall policy: %v", err)
	}
	var rt client.FirewallPolicyDto
	if err := json.Unmarshal(b, &rt); err != nil {
		t.Fatalf("round-trip unmarshal firewall policy: %v", err)
	}
	if rt.Action.Type != "ALLOW" || rt.Destination.TrafficFilter.IPAddressFilter.TrafficMatchingListID != "tml-ip-1" {
		t.Fatalf("round-trip mismatch: %+v", rt)
	}
}

func TestCompat6019_Network_GetByID(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/proxy/network/integration/v1/sites/site-1/networks/net-home" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{
			"id": "net-home",
			"name": "Home",
			"management": "GATEWAY",
			"enabled": true,
			"vlanId": 10,
			"zoneId": "z-internal",
			"default": false,
			"isolationEnabled": false,
			"mdnsForwardingEnabled": true,
			"internetAccessEnabled": true,
			"cellularBackupEnabled": false,
			"metadata": {"origin": "USER_DEFINED", "configurable": true},
			"ipv4Configuration": {
				"autoScaleEnabled": false,
				"hostIpAddress": "10.10.0.1",
				"prefixLength": 16,
				"dhcpConfiguration": {
					"mode": "SERVER",
					"ipAddressRange": {"start": "10.10.0.6", "stop": "10.10.255.254"},
					"dnsServerIpAddressesOverride": ["10.10.10.10", "1.1.1.1"],
					"leaseTimeSeconds": 86400,
					"domainName": "home.arpa",
					"pingConflictDetectionEnabled": false
				}
			}
		}`))
	}))
	defer ts.Close()

	c, err := client.NewClient(ts.URL, "test-key", "site-1", true)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	net, err := c.Network.GetNetwork(context.Background(), "site-1", "net-home")
	if err != nil {
		t.Fatalf("GetNetwork: %v", err)
	}
	if net.Management != "GATEWAY" || net.VlanID == nil || *net.VlanID != 10 || net.ZoneID != "z-internal" {
		t.Fatalf("unexpected network top-level fields: %+v", net)
	}
	if net.MDNSForwardingEnabled == nil || !*net.MDNSForwardingEnabled || net.IsolationEnabled == nil || *net.IsolationEnabled {
		t.Fatalf("unexpected mdns/isolation flags: %+v", net)
	}
	if net.IPv4Configuration == nil || net.IPv4Configuration.HostIPAddress != "10.10.0.1" || net.IPv4Configuration.PrefixLength == nil || *net.IPv4Configuration.PrefixLength != 16 {
		t.Fatalf("unexpected ipv4Configuration: %+v", net.IPv4Configuration)
	}
	dhcp := net.IPv4Configuration.DHCPConfiguration
	if dhcp == nil || dhcp.Mode != "SERVER" || len(dhcp.DNSServerIPAddressesOverride) != 2 || dhcp.DNSServerIPAddressesOverride[0] != "10.10.10.10" {
		t.Fatalf("unexpected dhcpConfiguration: %+v", dhcp)
	}
}

func TestCompat6019_WifiBroadcast_GetByID_PathAndFields(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verifies the 6.0.19 path /wifi/broadcasts/{id} (NOT /wifi-broadcasts/{id}).
		if r.URL.Path != "/proxy/network/integration/v1/sites/site-1/wifi/broadcasts/w-iot" {
			t.Errorf("unexpected wifi broadcast path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{
			"id": "w-iot",
			"name": "IoT",
			"type": "IOT_OPTIMIZED",
			"enabled": true,
			"metadata": {"origin": "USER_DEFINED", "configurable": true},
			"network": {"type": "SPECIFIC", "networkId": "net-iot"},
			"securityConfiguration": {"type": "WPA2_PERSONAL", "fastRoamingEnabled": false},
			"clientIsolationEnabled": true,
			"multicastToUnicastConversionEnabled": true,
			"hideName": false,
			"broadcastingFrequenciesGHz": [2.4, 5]
		}`))
	}))
	defer ts.Close()

	c, err := client.NewClient(ts.URL, "test-key", "site-1", true)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	w, err := c.Network.GetWifiBroadcast(context.Background(), "site-1", "w-iot")
	if err != nil {
		t.Fatalf("GetWifiBroadcast: %v", err)
	}
	if w.Name != "IoT" || w.Type != "IOT_OPTIMIZED" || !w.Enabled || w.NetworkID != "net-iot" {
		t.Fatalf("unexpected wifi broadcast fields: %+v", w)
	}
	if w.ClientIsolationEnabled == nil || !*w.ClientIsolationEnabled {
		t.Fatalf("expected clientIsolationEnabled=true, got %+v", w.ClientIsolationEnabled)
	}
	if w.MulticastToUnicastConversionEnabled == nil || !*w.MulticastToUnicastConversionEnabled {
		t.Fatalf("expected multicastToUnicastConversionEnabled=true, got %+v", w.MulticastToUnicastConversionEnabled)
	}
	if len(w.BroadcastingFrequenciesGHz) != 2 || w.BroadcastingFrequenciesGHz[0] != 2.4 {
		t.Fatalf("unexpected broadcastingFrequenciesGHz: %+v", w.BroadcastingFrequenciesGHz)
	}
}
