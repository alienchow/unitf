package client

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// MetadataDto describes resource origin metadata returned by UniFi Integration API v1.
type MetadataDto struct {
	Origin       string `json:"origin,omitempty"`
	Configurable *bool  `json:"configurable,omitempty"`
}

// TrafficMatchingListItemDto represents a single entry in a Traffic Matching List
// or firewall traffic filter. UniFi OS 6.0.19 encodes IP/subnet values as JSON strings
// and port numbers as JSON numbers.
type TrafficMatchingListItemDto struct {
	Type  string `json:"type"`
	Value string `json:"value,omitempty"`
	Start string `json:"start,omitempty"`
	Stop  string `json:"stop,omitempty"`
}

func decodeStringOrNumber(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, nil
	}
	var n json.Number
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if err := dec.Decode(&n); err == nil {
		return n.String(), nil
	}
	return "", fmt.Errorf("unsupported traffic matching list item value: %s", string(raw))
}

// UnmarshalJSON decodes both string and numeric value/start/stop fields into strings.
func (it *TrafficMatchingListItemDto) UnmarshalJSON(data []byte) error {
	var raw struct {
		Type  string          `json:"type"`
		Value json.RawMessage `json:"value"`
		Start json.RawMessage `json:"start"`
		Stop  json.RawMessage `json:"stop"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	val, err := decodeStringOrNumber(raw.Value)
	if err != nil {
		return err
	}
	start, err := decodeStringOrNumber(raw.Start)
	if err != nil {
		return err
	}
	stop, err := decodeStringOrNumber(raw.Stop)
	if err != nil {
		return err
	}
	it.Type = raw.Type
	it.Value = val
	it.Start = start
	it.Stop = stop
	return nil
}

// MarshalJSON encodes port numbers as JSON numbers and IP/CIDR values as JSON strings.
func (it TrafficMatchingListItemDto) MarshalJSON() ([]byte, error) {
	out := map[string]any{
		"type": it.Type,
	}
	isPortType := it.Type == "PORT_NUMBER" || it.Type == "PORT_NUMBER_RANGE"
	if it.Value != "" {
		if isPortType {
			if n, err := strconv.Atoi(it.Value); err == nil {
				out["value"] = n
			} else {
				out["value"] = it.Value
			}
		} else {
			out["value"] = it.Value
		}
	}
	if it.Start != "" {
		if isPortType {
			if n, err := strconv.Atoi(it.Start); err == nil {
				out["start"] = n
			} else {
				out["start"] = it.Start
			}
		} else {
			out["start"] = it.Start
		}
	}
	if it.Stop != "" {
		if isPortType {
			if n, err := strconv.Atoi(it.Stop); err == nil {
				out["stop"] = n
			} else {
				out["stop"] = it.Stop
			}
		} else {
			out["stop"] = it.Stop
		}
	}
	return json.Marshal(out)
}

type TrafficMatchingListDto struct {
	ID        string                       `json:"id,omitempty"`
	Name      string                       `json:"name"`
	Type      string                       `json:"type"` // IPV4_ADDRESSES, IPV6_ADDRESSES, PORTS (or legacy IPV4, IPV6, PORT)
	Items     []TrafficMatchingListItemDto `json:"items,omitempty"`
	Addresses []string                     `json:"addresses,omitempty"`
	Ports     []string                     `json:"ports,omitempty"`
}

func (h *NetworkHandler) CreateTrafficMatchingList(ctx context.Context, siteID string, req *TrafficMatchingListDto) (*TrafficMatchingListDto, error) {
	path := "/v1/sites/" + siteID + "/traffic-matching-lists"
	var resp TrafficMatchingListDto
	if err := h.Request(ctx, "POST", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) GetTrafficMatchingList(ctx context.Context, siteID, listID string) (*TrafficMatchingListDto, error) {
	path := "/v1/sites/" + siteID + "/traffic-matching-lists/" + listID
	var resp TrafficMatchingListDto
	if err := h.Request(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) UpdateTrafficMatchingList(ctx context.Context, siteID, listID string, req *TrafficMatchingListDto) (*TrafficMatchingListDto, error) {
	path := "/v1/sites/" + siteID + "/traffic-matching-lists/" + listID
	var resp TrafficMatchingListDto
	if err := h.Request(ctx, "PUT", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (h *NetworkHandler) DeleteTrafficMatchingList(ctx context.Context, siteID, listID string) error {
	path := "/v1/sites/" + siteID + "/traffic-matching-lists/" + listID
	return h.Request(ctx, "DELETE", path, nil, nil)
}

func (h *NetworkHandler) ListTrafficMatchingLists(ctx context.Context, siteID string) ([]TrafficMatchingListDto, error) {
	path := "/v1/sites/" + siteID + "/traffic-matching-lists"
	var resp struct {
		Data []TrafficMatchingListDto `json:"data"`
	}
	if err := h.Request(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
