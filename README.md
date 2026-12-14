# OpenTofu Provider for UniFi (unitf)

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/Go-1.27.5+-00ADD8?logo=go)
![OpenTofu](https://img.shields.io/badge/OpenTofu-1.13.11+-E0C323?logo=opentofu)
![UniFi OS](https://img.shields.io/badge/UniFi%20OS-6.0.19+-0559C9?logo=ubiquiti)

OpenTofu and Terraform provider (`terraform-plugin-framework` v6) for UniFi Network and UniFi Protect via the local UniFi OS Integration API v1 (`/proxy/network/integration/v1/` and `/proxy/protect/integration/v1/`).

- **Go**: `1.27.5+`
- **OpenTofu**: `1.13.11+`
- **UniFi OS**: `6.0.19+` (`v0.7.0` Integration API v1 schemas)

## Installation

```hcl
terraform {
  required_version = ">= 1.13.11"

  required_providers {
    unifi = {
      source  = "alienchow/unitf"
      version = "~> 0.7.0"
    }
  }
}
```

Run `tofu init` or `terraform init` to install the provider.

## Configuration

Configure the provider directly or via environment variables (`UNIFI_HOST`, `UNIFI_API_KEY`, `UNIFI_SITE_ID`, `UNIFI_INSECURE`):

```hcl
provider "unifi" {
  host     = "https://192.168.1.1" # Env: UNIFI_HOST
  api_key  = "your-api-key"        # Env: UNIFI_API_KEY (recommended)
  site_id  = "default"             # Env: UNIFI_SITE_ID
  insecure = true                  # Env: UNIFI_INSECURE (skip TLS verification for self-signed certs)
}
```

## Usage Examples

### Site Lookup & Network (`unifi_network`)

```hcl
data "unifi_sites" "default" {}

locals {
  site_id = data.unifi_sites.default.sites[0].id
}

resource "unifi_network" "corporate" {
  site_id                 = local.site_id
  name                    = "Corporate VLAN"
  management              = "GATEWAY"
  enabled                 = true
  vlan_id                 = 10
  zone_id                 = "zone-internal"
  isolation_enabled       = false
  mdns_forwarding_enabled = true

  ipv4_configuration = {
    auto_scale_enabled = false
    host_ip_address    = "10.0.10.1"
    prefix_length      = 24

    dhcp_configuration = {
      mode                             = "SERVER"
      dns_server_ip_addresses_override = ["10.0.10.10", "1.1.1.1"]
      lease_time_seconds               = 86400
      ip_address_range = {
        start = "10.0.10.100"
        stop  = "10.0.10.200"
      }
    }
  }
}
```

### Traffic Matching List (`unifi_traffic_matching_list`)

```hcl
resource "unifi_traffic_matching_list" "rfc1918" {
  site_id = local.site_id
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
    },
  ]
}
```

### Firewall Policy (`unifi_firewall_policy`)

```hcl
resource "unifi_firewall_policy" "allow_https" {
  site_id         = local.site_id
  name            = "Allow HTTPS to Internal"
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
        traffic_matching_list_id = unifi_traffic_matching_list.rfc1918.id
      }
      port_filter = {
        type = "PORTS"
        items = [
          {
            type  = "PORT_NUMBER"
            value = "443"
          },
        ]
      }
    }
  }
}
```

### Wi-Fi Broadcast (`unifi_wifi_broadcast`)

```hcl
resource "unifi_wifi_broadcast" "iot" {
  site_id                                 = local.site_id
  name                                    = "IoT"
  type                                    = "IOT_OPTIMIZED"
  enabled                                 = true
  network_id                              = unifi_network.corporate.id
  client_isolation_enabled                = true
  multicast_to_unicast_conversion_enabled = true

  security_configuration = {
    type       = "WPA2_PERSONAL"
    passphrase = "supersecretpassword"
  }
}
```

### UniFi Protect Camera (`unifi_protect_camera`)

```hcl
data "unifi_cameras" "all" {}

locals {
  front_cam = [for c in data.unifi_cameras.all.items : c if c.name == "Front Door"][0]
}

resource "unifi_protect_camera" "front_door" {
  id                = local.front_cam.id
  name              = "Front Door"
  video_mode        = "highFps"
  record_everything = true

  osd_settings = {
    is_name_enabled = true
    is_date_enabled = true
  }

  smart_detect_settings = {
    object_types = ["person", "vehicle", "package"]
  }
}
```

## Importing Existing Resources

Use `import` blocks with `tofu plan -generate-config-out=baseline.tf` to generate configuration for existing resources:

```hcl
import {
  id = "your-network-uuid-here"
  to = unifi_network.corporate
}
```

To bulk-generate `import` blocks from existing Console state, query the corresponding list data source (for example `data "unifi_cameras"`, `data "unifi_networks"`, `data "unifi_firewall_policies"`, or `data "unifi_wifi_broadcasts"`) and write `explicit_imports.tf` with `local_file`, then run `tofu apply -target=local_file.explicit_imports` followed by `tofu plan -generate-config-out=baseline.tf`.

## Contributing

See [AGENTS.md](AGENTS.md) for architecture, testing, and code conventions.

## License

MIT License.

## OpenAPI Specifications

- Network: https://developer.ui.com/network/v10.4.57/openapi.json
- Protect: https://developer.ui.com/protect/v7.1.87/openapi.json
