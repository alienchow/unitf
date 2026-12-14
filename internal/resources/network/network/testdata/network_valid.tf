provider "unifi" {
	host    = "https://127.0.0.1"
	api_key = "test-key"
}

resource "unifi_network" "test" {
	site_id                 = "default"
	name                    = "Home"
	management              = "GATEWAY"
	enabled                 = true
	vlan_id                 = 10
	zone_id                 = "zone-internal"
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
			ip_address_range = {
				start = "10.10.0.6"
				stop  = "10.10.255.254"
			}
		}
	}
}
