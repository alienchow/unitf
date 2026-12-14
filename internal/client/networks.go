package client

import "context"

type NetworkDto struct {
	ID                    string                `json:"id,omitempty"`
	Name                  string                `json:"name"`
	Management            string                `json:"management,omitempty"` // GATEWAY, SWITCH, UNMANAGED
	Enabled               *bool                 `json:"enabled,omitempty"`
	VlanID                *int                  `json:"vlanId,omitempty"`
	ZoneID                string                `json:"zoneId,omitempty"`
	Default               *bool                 `json:"default,omitempty"`
	IsolationEnabled      *bool                 `json:"isolationEnabled,omitempty"`
	MDNSForwardingEnabled *bool                 `json:"mdnsForwardingEnabled,omitempty"`
	InternetAccessEnabled *bool                 `json:"internetAccessEnabled,omitempty"`
	CellularBackupEnabled *bool                 `json:"cellularBackupEnabled,omitempty"`
	IPv4Configuration     *IPv4ConfigurationDto `json:"ipv4Configuration,omitempty"`
	DHCPGuarding          *NetworkDHCPGuarding  `json:"dhcpGuarding,omitempty"`
	Metadata              *MetadataDto          `json:"metadata,omitempty"`
}

type IPv4ConfigurationDto struct {
	AutoScaleEnabled  *bool                 `json:"autoScaleEnabled,omitempty"`
	HostIPAddress     string                `json:"hostIpAddress,omitempty"`
	PrefixLength      *int                  `json:"prefixLength,omitempty"`
	DHCPConfiguration *DHCPConfigurationDto `json:"dhcpConfiguration,omitempty"`
}

type DHCPConfigurationDto struct {
	Mode                         string             `json:"mode,omitempty"` // SERVER, RELAY, NONE
	IPAddressRange               *IPAddressRangeDto `json:"ipAddressRange,omitempty"`
	DNSServerIPAddressesOverride []string           `json:"dnsServerIpAddressesOverride,omitempty"`
	LeaseTimeSeconds             *int64             `json:"leaseTimeSeconds,omitempty"`
	DomainName                   string             `json:"domainName,omitempty"`
	PingConflictDetectionEnabled *bool              `json:"pingConflictDetectionEnabled,omitempty"`
}

type IPAddressRangeDto struct {
	Start string `json:"start,omitempty"`
	Stop  string `json:"stop,omitempty"`
}

type NetworkDHCPGuarding struct {
	Enabled   bool     `json:"enabled"`
	ServerIPs []string `json:"serverIps,omitempty"`
}

func (h *NetworkHandler) CreateNetwork(ctx context.Context, siteID string, req *NetworkDto) (*NetworkDto, error) {
	path := "/v1/sites/" + siteID + "/networks"
	var resp NetworkDto
	if err := h.Request(ctx, "POST", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) GetNetwork(ctx context.Context, siteID, networkID string) (*NetworkDto, error) {
	path := "/v1/sites/" + siteID + "/networks/" + networkID
	var resp NetworkDto
	if err := h.Request(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) UpdateNetwork(ctx context.Context, siteID, networkID string, req *NetworkDto) (*NetworkDto, error) {
	path := "/v1/sites/" + siteID + "/networks/" + networkID
	var resp NetworkDto
	if err := h.Request(ctx, "PUT", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) DeleteNetwork(ctx context.Context, siteID, networkID string) error {
	path := "/v1/sites/" + siteID + "/networks/" + networkID
	return h.Request(ctx, "DELETE", path, nil, nil)
}

func (h *NetworkHandler) ListNetworks(ctx context.Context, siteID string) ([]NetworkDto, error) {
	path := "/v1/sites/" + siteID + "/networks"
	var resp struct {
		Data []NetworkDto `json:"data"`
	}
	if err := h.Request(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
