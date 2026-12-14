package client

import (
	"context"
	"encoding/json"
)

type WifiBroadcastNetworkDto struct {
	Type      string `json:"type,omitempty"` // SPECIFIC, NATIVE
	NetworkID string `json:"networkId,omitempty"`
}

type WifiSecurityConfigurationDto struct {
	Type               string `json:"type,omitempty"` // OPEN, WPA2_PERSONAL, WPA3_PERSONAL, WPA2_WPA3_PERSONAL
	Passphrase         string `json:"passphrase,omitempty"`
	FastRoamingEnabled *bool  `json:"fastRoamingEnabled,omitempty"`
}

type WifiHotspotConfigurationDto struct {
	Type string `json:"type,omitempty"`
}

type WifiBroadcastDto struct {
	ID                                  string                        `json:"id,omitempty"`
	Name                                string                        `json:"name"`
	Type                                string                        `json:"type,omitempty"` // STANDARD, IOT_OPTIMIZED
	Enabled                             bool                          `json:"enabled"`
	Metadata                            *MetadataDto                  `json:"metadata,omitempty"`
	Network                             *WifiBroadcastNetworkDto      `json:"network,omitempty"`
	NetworkID                           string                        `json:"-"`
	SecurityConfiguration               *WifiSecurityConfigurationDto `json:"securityConfiguration,omitempty"`
	ClientIsolationEnabled              *bool                         `json:"clientIsolationEnabled,omitempty"`
	MulticastToUnicastConversionEnabled *bool                         `json:"multicastToUnicastConversionEnabled,omitempty"`
	HideName                            *bool                         `json:"hideName,omitempty"`
	UapsdEnabled                        bool                          `json:"uapsdEnabled"`
	Channel2gLockedTo6                  *bool                         `json:"channel2gLockedTo6,omitempty"`
	DtimPeriod2gLockedTo3               *bool                         `json:"dtimPeriod2gLockedTo3,omitempty"`
	BroadcastingFrequenciesGHz          []float64                     `json:"broadcastingFrequenciesGHz,omitempty"`
	HotspotConfiguration                *WifiHotspotConfigurationDto  `json:"hotspotConfiguration,omitempty"`
}

// UnmarshalJSON populates NetworkID from network.networkId or a top-level networkId fallback.
func (w *WifiBroadcastDto) UnmarshalJSON(data []byte) error {
	type alias WifiBroadcastDto
	var aux struct {
		alias
		TopLevelNetworkID string `json:"networkId"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*w = WifiBroadcastDto(aux.alias)
	if w.Network != nil && w.Network.NetworkID != "" {
		w.NetworkID = w.Network.NetworkID
	} else if aux.TopLevelNetworkID != "" {
		w.NetworkID = aux.TopLevelNetworkID
		if w.Network == nil {
			w.Network = &WifiBroadcastNetworkDto{
				Type:      "SPECIFIC",
				NetworkID: aux.TopLevelNetworkID,
			}
		}
	}
	return nil
}

func (h *NetworkHandler) CreateWifiBroadcast(ctx context.Context, siteID string, req *WifiBroadcastDto) (*WifiBroadcastDto, error) {
	path := "/v1/sites/" + siteID + "/wifi/broadcasts"
	var resp WifiBroadcastDto
	if err := h.Request(ctx, "POST", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) GetWifiBroadcast(ctx context.Context, siteID, wlanID string) (*WifiBroadcastDto, error) {
	path := "/v1/sites/" + siteID + "/wifi/broadcasts/" + wlanID
	var resp WifiBroadcastDto
	if err := h.Request(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) UpdateWifiBroadcast(ctx context.Context, siteID, wlanID string, req *WifiBroadcastDto) (*WifiBroadcastDto, error) {
	path := "/v1/sites/" + siteID + "/wifi/broadcasts/" + wlanID
	var resp WifiBroadcastDto
	if err := h.Request(ctx, "PUT", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) DeleteWifiBroadcast(ctx context.Context, siteID, wlanID string) error {
	path := "/v1/sites/" + siteID + "/wifi/broadcasts/" + wlanID
	return h.Request(ctx, "DELETE", path, nil, nil)
}

func (h *NetworkHandler) ListWifiBroadcasts(ctx context.Context, siteID string) ([]WifiBroadcastDto, error) {
	path := "/v1/sites/" + siteID + "/wifi/broadcasts"
	var resp struct {
		Data []WifiBroadcastDto `json:"data"`
	}
	if err := h.Request(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
