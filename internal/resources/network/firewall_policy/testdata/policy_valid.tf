provider "unifi" {
	host    = "https://127.0.0.1"
	api_key = "test-key"
}

resource "unifi_firewall_policy" "test" {
	site_id         = "default"
	name            = "Test Policy"
	enabled         = true
	logging_enabled = true

	action = {
		type                 = "ALLOW"
		allow_return_traffic = true
	}

	ip_protocol_scope = {
		ip_version = "IPV4"
		protocol_filter = {
			type          = "NAMED_PROTOCOL"
			protocol_name = "TCP"
		}
	}

	connection_state_filter = ["NEW", "ESTABLISHED", "RELATED"]

	source = {
		zone_id = "zone-1"
		traffic_filter = {
			type = "MAC_ADDRESS"
			mac_address_filter = {
				mac_addresses = ["aa:bb:cc:dd:ee:ff"]
			}
		}
	}

	destination = {
		zone_id = "zone-2"
		traffic_filter = {
			type = "IP_ADDRESS"
			ip_address_filter = {
				type                     = "TRAFFIC_MATCHING_LIST"
				traffic_matching_list_id = "tml-1"
			}
			port_filter = {
				type = "PORTS"
				items = [
					{
						type  = "PORT_NUMBER"
						value = "443"
					}
				]
			}
		}
	}
}
