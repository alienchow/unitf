provider "unifi" {
	host    = "https://127.0.0.1"
	api_key = "test-key"
}

resource "unifi_traffic_matching_list" "test" {
	site_id = "default"
	name    = "Local Networks RFC1918"
	type    = "IPV4_ADDRESSES"
	items = [
		{
			type  = "SUBNET"
			value = "10.0.0.0/8"
		},
		{
			type  = "IP_ADDRESS"
			value = "192.168.1.1"
		}
	]
}
