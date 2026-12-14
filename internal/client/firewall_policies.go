package client

import (
	"context"
)

type FirewallPolicyDto struct {
	ID                    string               `json:"id,omitempty"`
	Name                  string               `json:"name"`
	Description           string               `json:"description,omitempty"`
	Enabled               bool                 `json:"enabled"`
	Index                 *int                 `json:"index,omitempty"`
	Metadata              *MetadataDto         `json:"metadata,omitempty"`
	Action                *FirewallActionDto   `json:"action"`
	IPProtocolScope       *IPProtocolScopeDto  `json:"ipProtocolScope,omitempty"`
	Source                *FirewallEndpointDto `json:"source,omitempty"`
	Destination           *FirewallEndpointDto `json:"destination,omitempty"`
	ConnectionStateFilter []string             `json:"connectionStateFilter,omitempty"`
	LoggingEnabled        bool                 `json:"loggingEnabled"`
	ReportFlowEnabled     *bool                `json:"reportFlowEnabled,omitempty"`
	Schedule              *ScheduleDto         `json:"schedule,omitempty"`
}

type FirewallActionDto struct {
	Type               string `json:"type"` // ALLOW, BLOCK, REJECT
	AllowReturnTraffic *bool  `json:"allowReturnTraffic,omitempty"`
}

type IPProtocolScopeDto struct {
	IPVersion      string             `json:"ipVersion"` // IPV4, IPV6, IPV4_AND_IPV6
	ProtocolFilter *ProtocolFilterDto `json:"protocolFilter,omitempty"`
}

type ProtocolFilterDto struct {
	Type           string        `json:"type"` // NAMED_PROTOCOL, PRESET, PROTOCOL_NUMBER
	MatchOpposite  bool          `json:"matchOpposite,omitempty"`
	Protocol       *NamedValueDto `json:"protocol,omitempty"`
	Preset         *NamedValueDto `json:"preset,omitempty"`
	ProtocolNumber *int          `json:"protocolNumber,omitempty"`
}

type NamedValueDto struct {
	Name string `json:"name"`
}

type FirewallEndpointDto struct {
	ZoneID        string            `json:"zoneId,omitempty"`
	TrafficFilter *TrafficFilterDto `json:"trafficFilter,omitempty"`
}

type TrafficFilterDto struct {
	Type              string                `json:"type"` // NETWORK, IP_ADDRESS, PORT, MAC_ADDRESS, DOMAIN, APPLICATION
	NetworkFilter     *NetworkFilterDto     `json:"networkFilter,omitempty"`
	IPAddressFilter   *IPAddressFilterDto   `json:"ipAddressFilter,omitempty"`
	PortFilter        *PortFilterDto        `json:"portFilter,omitempty"`
	MACAddressFilter  *MACAddressFilterDto  `json:"macAddressFilter,omitempty"`
	DomainFilter      *DomainFilterDto      `json:"domainFilter,omitempty"`
	ApplicationFilter *ApplicationFilterDto `json:"applicationFilter,omitempty"`
}

type NetworkFilterDto struct {
	NetworkIDs    []string `json:"networkIds"`
	MatchOpposite bool     `json:"matchOpposite,omitempty"`
}

type IPAddressFilterDto struct {
	Type                  string                       `json:"type"`
	MatchOpposite         bool                         `json:"matchOpposite,omitempty"`
	TrafficMatchingListID string                       `json:"trafficMatchingListId,omitempty"`
	Items                 []TrafficMatchingListItemDto `json:"items,omitempty"`
}

type PortFilterDto struct {
	Type                  string                       `json:"type"`
	MatchOpposite         bool                         `json:"matchOpposite,omitempty"`
	TrafficMatchingListID string                       `json:"trafficMatchingListId,omitempty"`
	Items                 []TrafficMatchingListItemDto `json:"items,omitempty"`
}

type MACAddressFilterDto struct {
	MACAddresses  []string `json:"macAddresses"`
	MatchOpposite bool     `json:"matchOpposite,omitempty"`
}

type DomainFilterDto struct {
	Type    string   `json:"type,omitempty"`
	Domains []string `json:"domains"`
}

type ApplicationFilterDto struct {
	ApplicationIDs []int `json:"applicationIds"`
}

type ScheduleDto struct {
	Mode      string        `json:"mode"`
	TimeRange *TimeRangeDto `json:"timeRange,omitempty"`
}

type TimeRangeDto struct {
	StartTime string   `json:"startTime"`
	EndTime   string   `json:"endTime"`
	Days      []string `json:"days"`
}

func (h *NetworkHandler) CreateFirewallPolicy(ctx context.Context, siteID string, req *FirewallPolicyDto) (*FirewallPolicyDto, error) {
	path := "/v1/sites/" + siteID + "/firewall/policies"
	var resp FirewallPolicyDto
	if err := h.Request(ctx, "POST", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) GetFirewallPolicy(ctx context.Context, siteID, policyID string) (*FirewallPolicyDto, error) {
	path := "/v1/sites/" + siteID + "/firewall/policies/" + policyID
	var resp FirewallPolicyDto
	if err := h.Request(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) UpdateFirewallPolicy(ctx context.Context, siteID, policyID string, req *FirewallPolicyDto) (*FirewallPolicyDto, error) {
	path := "/v1/sites/" + siteID + "/firewall/policies/" + policyID
	var resp FirewallPolicyDto
	if err := h.Request(ctx, "PUT", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) DeleteFirewallPolicy(ctx context.Context, siteID, policyID string) error {
	path := "/v1/sites/" + siteID + "/firewall/policies/" + policyID
	return h.Request(ctx, "DELETE", path, nil, nil)
}

func (h *NetworkHandler) ListFirewallPolicies(ctx context.Context, siteID string) ([]FirewallPolicyDto, error) {
	path := "/v1/sites/" + siteID + "/firewall/policies"
	var resp struct {
		Data []FirewallPolicyDto `json:"data"`
	}
	if err := h.Request(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
