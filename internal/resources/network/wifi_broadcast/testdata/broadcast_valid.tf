provider "unifi" {
	host    = "https://127.0.0.1"
	api_key = "test-key"
}

resource "unifi_wifi_broadcast" "test" {
	site_id                                 = "default"
	name                                    = "IoT"
	type                                    = "IOT_OPTIMIZED"
	enabled                                 = true
	network_id                              = "network-123"
	client_isolation_enabled                = true
	multicast_to_unicast_conversion_enabled = true

	security_configuration = {
		type       = "WPA2_PERSONAL"
		passphrase = "supersecretpassword"
	}
}
