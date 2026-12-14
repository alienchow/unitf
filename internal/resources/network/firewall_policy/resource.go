package network

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alienchow/unitf/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	_ resource.Resource                 = &FirewallPolicyResource{}
	_ resource.ResourceWithConfigure    = &FirewallPolicyResource{}
	_ resource.ResourceWithImportState  = &FirewallPolicyResource{}
	_ resource.ResourceWithUpgradeState = &FirewallPolicyResource{}
)

type FirewallPolicyResource struct {
	client client.NetworkClient
}

type FirewallPolicyResourceModel struct {
	ID                    types.String         `tfsdk:"id"`
	SiteID                types.String         `tfsdk:"site_id"`
	Name                  types.String         `tfsdk:"name"`
	Description           types.String         `tfsdk:"description"`
	Enabled               types.Bool           `tfsdk:"enabled"`
	Index                 types.Int64          `tfsdk:"index"`
	Metadata              types.Object         `tfsdk:"metadata"`
	Action                *FirewallActionModel `tfsdk:"action"`
	IPProtocolScope       types.Object         `tfsdk:"ip_protocol_scope"`
	Source                types.Object         `tfsdk:"source"`
	Destination           types.Object         `tfsdk:"destination"`
	ConnectionStateFilter types.List           `tfsdk:"connection_state_filter"`
	LoggingEnabled        types.Bool           `tfsdk:"logging_enabled"`
	ReportFlowEnabled     types.Bool           `tfsdk:"report_flow_enabled"`
}

type MetadataModel struct {
	Origin       types.String `tfsdk:"origin"`
	Configurable types.Bool   `tfsdk:"configurable"`
}

type FirewallActionModel struct {
	Type               types.String `tfsdk:"type"`
	AllowReturnTraffic types.Bool   `tfsdk:"allow_return_traffic"`
}

type IPProtocolScopeModel struct {
	IPVersion      types.String `tfsdk:"ip_version"`
	ProtocolFilter types.Object `tfsdk:"protocol_filter"`
}

type ProtocolFilterModel struct {
	Type           types.String `tfsdk:"type"`
	MatchOpposite  types.Bool   `tfsdk:"match_opposite"`
	ProtocolName   types.String `tfsdk:"protocol_name"`
	PresetName     types.String `tfsdk:"preset_name"`
	ProtocolNumber types.Int64  `tfsdk:"protocol_number"`
}

type FirewallEndpointModel struct {
	ZoneID        types.String `tfsdk:"zone_id"`
	TrafficFilter types.Object `tfsdk:"traffic_filter"`
}

type TrafficFilterModel struct {
	Type              types.String            `tfsdk:"type"`
	NetworkFilter     *NetworkFilterModel     `tfsdk:"network_filter"`
	IPAddressFilter   *IPAddressFilterModel   `tfsdk:"ip_address_filter"`
	PortFilter        *PortFilterModel        `tfsdk:"port_filter"`
	MACAddressFilter  *MACAddressFilterModel  `tfsdk:"mac_address_filter"`
	DomainFilter      *DomainFilterModel      `tfsdk:"domain_filter"`
	ApplicationFilter *ApplicationFilterModel `tfsdk:"application_filter"`
}

type NetworkFilterModel struct {
	NetworkIDs    []types.String `tfsdk:"network_ids"`
	MatchOpposite types.Bool     `tfsdk:"match_opposite"`
}

type FilterItemModel struct {
	Type  types.String `tfsdk:"type"`
	Value types.String `tfsdk:"value"`
	Start types.String `tfsdk:"start"`
	Stop  types.String `tfsdk:"stop"`
}

type IPAddressFilterModel struct {
	Type                  types.String `tfsdk:"type"`
	MatchOpposite         types.Bool   `tfsdk:"match_opposite"`
	TrafficMatchingListID types.String `tfsdk:"traffic_matching_list_id"`
	Items                 types.List   `tfsdk:"items"`
}

type PortFilterModel struct {
	Type                  types.String `tfsdk:"type"`
	MatchOpposite         types.Bool   `tfsdk:"match_opposite"`
	TrafficMatchingListID types.String `tfsdk:"traffic_matching_list_id"`
	Items                 types.List   `tfsdk:"items"`
}

type MACAddressFilterModel struct {
	MACAddresses  []types.String `tfsdk:"mac_addresses"`
	MatchOpposite types.Bool     `tfsdk:"match_opposite"`
}

type DomainFilterModel struct {
	Type    types.String   `tfsdk:"type"`
	Domains []types.String `tfsdk:"domains"`
}

type ApplicationFilterModel struct {
	ApplicationIDs []types.Int64 `tfsdk:"application_ids"`
}

var (
	metadataAttrTypes = map[string]attr.Type{
		"origin":       types.StringType,
		"configurable": types.BoolType,
	}
	protocolFilterAttrTypes = map[string]attr.Type{
		"type":            types.StringType,
		"match_opposite":  types.BoolType,
		"protocol_name":   types.StringType,
		"preset_name":     types.StringType,
		"protocol_number": types.Int64Type,
	}
	ipProtocolScopeAttrTypes = map[string]attr.Type{
		"ip_version":      types.StringType,
		"protocol_filter": types.ObjectType{AttrTypes: protocolFilterAttrTypes},
	}
	filterItemAttrTypes = map[string]attr.Type{
		"type":  types.StringType,
		"value": types.StringType,
		"start": types.StringType,
		"stop":  types.StringType,
	}
	networkFilterAttrTypes = map[string]attr.Type{
		"network_ids":    types.ListType{ElemType: types.StringType},
		"match_opposite": types.BoolType,
	}
	ipAddressFilterAttrTypes = map[string]attr.Type{
		"type":                     types.StringType,
		"match_opposite":           types.BoolType,
		"traffic_matching_list_id": types.StringType,
		"items":                    types.ListType{ElemType: types.ObjectType{AttrTypes: filterItemAttrTypes}},
	}
	portFilterAttrTypes = map[string]attr.Type{
		"type":                     types.StringType,
		"match_opposite":           types.BoolType,
		"traffic_matching_list_id": types.StringType,
		"items":                    types.ListType{ElemType: types.ObjectType{AttrTypes: filterItemAttrTypes}},
	}
	macAddressFilterAttrTypes = map[string]attr.Type{
		"mac_addresses":  types.ListType{ElemType: types.StringType},
		"match_opposite": types.BoolType,
	}
	domainFilterAttrTypes = map[string]attr.Type{
		"type":    types.StringType,
		"domains": types.ListType{ElemType: types.StringType},
	}
	applicationFilterAttrTypes = map[string]attr.Type{
		"application_ids": types.ListType{ElemType: types.Int64Type},
	}
	trafficFilterAttrTypes = map[string]attr.Type{
		"type":               types.StringType,
		"network_filter":     types.ObjectType{AttrTypes: networkFilterAttrTypes},
		"ip_address_filter":  types.ObjectType{AttrTypes: ipAddressFilterAttrTypes},
		"port_filter":        types.ObjectType{AttrTypes: portFilterAttrTypes},
		"mac_address_filter": types.ObjectType{AttrTypes: macAddressFilterAttrTypes},
		"domain_filter":      types.ObjectType{AttrTypes: domainFilterAttrTypes},
		"application_filter": types.ObjectType{AttrTypes: applicationFilterAttrTypes},
	}
	endpointAttrTypes = map[string]attr.Type{
		"zone_id":        types.StringType,
		"traffic_filter": types.ObjectType{AttrTypes: trafficFilterAttrTypes},
	}
)

func NewFirewallPolicyResource() resource.Resource {
	return &FirewallPolicyResource{}
}

func (r *FirewallPolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_policy"
}

func filterItemsSchemaAttribute() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Inline typed items (IP_ADDRESS, SUBNET, PORT_NUMBER, etc.).",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"type":  schema.StringAttribute{Required: true},
				"value": schema.StringAttribute{Optional: true, Computed: true},
				"start": schema.StringAttribute{Optional: true},
				"stop":  schema.StringAttribute{Optional: true},
			},
		},
	}
}

func endpointSchemaAttribute(desc string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:    true,
		Computed:    true,
		Description: desc,
		Attributes: map[string]schema.Attribute{
			"zone_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Firewall zone UUID.",
			},
			"traffic_filter": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Typed traffic filter for this endpoint.",
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Required:    true,
						Description: "Filter type: NETWORK, IP_ADDRESS, PORT, MAC_ADDRESS, DOMAIN, APPLICATION.",
					},
					"network_filter": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"network_ids": schema.ListAttribute{
								ElementType: types.StringType,
								Required:    true,
							},
							"match_opposite": schema.BoolAttribute{
								Optional: true,
								Computed: true,
							},
						},
					},
					"ip_address_filter": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{Required: true},
							"match_opposite": schema.BoolAttribute{
								Optional: true,
								Computed: true,
							},
							"traffic_matching_list_id": schema.StringAttribute{
								Optional: true,
							},
							"items": filterItemsSchemaAttribute(),
						},
					},
					"port_filter": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{Required: true},
							"match_opposite": schema.BoolAttribute{
								Optional: true,
								Computed: true,
							},
							"traffic_matching_list_id": schema.StringAttribute{
								Optional: true,
							},
							"items": filterItemsSchemaAttribute(),
						},
					},
					"mac_address_filter": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"mac_addresses": schema.ListAttribute{
								ElementType: types.StringType,
								Required:    true,
							},
							"match_opposite": schema.BoolAttribute{
								Optional: true,
								Computed: true,
							},
						},
					},
					"domain_filter": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{Optional: true, Computed: true},
							"domains": schema.ListAttribute{
								ElementType: types.StringType,
								Required:    true,
							},
						},
					},
					"application_filter": schema.SingleNestedAttribute{
						Optional: true,
						Attributes: map[string]schema.Attribute{
							"application_ids": schema.ListAttribute{
								ElementType: types.Int64Type,
								Required:    true,
							},
						},
					},
				},
			},
		},
	}
}

func (r *FirewallPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:     1,
		Description: "Manages a UniFi Firewall Policy (UniFi OS 6.0.19+ Integration API v1).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique Firewall Policy UUID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"site_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the site.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the firewall policy.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Optional description of the firewall policy.",
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the policy is enabled.",
			},
			"index": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Evaluation order index of the policy.",
			},
			"metadata": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "Read-only metadata reported by UniFi.",
				Attributes: map[string]schema.Attribute{
					"origin": schema.StringAttribute{
						Computed:    true,
						Description: "Policy origin (e.g. USER_DEFINED, SYSTEM_DEFINED).",
					},
					"configurable": schema.BoolAttribute{
						Computed:    true,
						Description: "Whether the policy is configurable.",
					},
				},
			},
			"logging_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Enable syslog logging for this policy.",
			},
			"report_flow_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Enable flow reporting for this policy.",
			},
			"connection_state_filter": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "Connection states to match (e.g. NEW, ESTABLISHED, RELATED, INVALID).",
			},
			"action": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Action to take when the policy matches.",
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Required:    true,
						Description: "Verdict type: ALLOW, BLOCK, or REJECT.",
						Validators: []validator.String{
							stringvalidator.OneOf("ALLOW", "BLOCK", "REJECT"),
						},
					},
					"allow_return_traffic": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether return traffic is automatically allowed (applicable to ALLOW).",
					},
				},
			},
			"ip_protocol_scope": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "IP version and optional protocol filter.",
				Attributes: map[string]schema.Attribute{
					"ip_version": schema.StringAttribute{
						Required: true,
						Validators: []validator.String{
							stringvalidator.OneOf("IPV4", "IPV6", "IPV4_AND_IPV6"),
						},
					},
					"protocol_filter": schema.SingleNestedAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Optional protocol filter within this IP version scope.",
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{
								Required:    true,
								Description: "Protocol filter type (e.g. NAMED_PROTOCOL, PRESET, PROTOCOL_NUMBER).",
							},
							"match_opposite": schema.BoolAttribute{
								Optional: true,
								Computed: true,
							},
							"protocol_name": schema.StringAttribute{
								Optional:    true,
								Description: "Named protocol (maps to protocol.name, e.g. TCP, UDP, ICMP).",
							},
							"preset_name": schema.StringAttribute{
								Optional:    true,
								Description: "Protocol preset (maps to preset.name, e.g. TCP_UDP).",
							},
							"protocol_number": schema.Int64Attribute{
								Optional:    true,
								Description: "Numeric IP protocol number.",
							},
						},
					},
				},
			},
			"source":      endpointSchemaAttribute("Source zone and traffic filter."),
			"destination": endpointSchemaAttribute("Destination zone and traffic filter."),
		},
	}
}

func (r *FirewallPolicyResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var raw struct {
					ID      string `json:"id"`
					SiteID  string `json:"site_id"`
					Name    string `json:"name"`
					Enabled *bool  `json:"enabled"`
					Logging *bool  `json:"logging"`
				}
				if req.RawState != nil && len(req.RawState.JSON) > 0 {
					if err := json.Unmarshal(req.RawState.JSON, &raw); err != nil {
						resp.Diagnostics.AddError("Error Upgrading Firewall Policy State", err.Error())
						return
					}
				}
				enabled := true
				if raw.Enabled != nil {
					enabled = *raw.Enabled
				}
				logging := false
				if raw.Logging != nil {
					logging = *raw.Logging
				}
				upgraded := FirewallPolicyResourceModel{
					ID:                    types.StringValue(raw.ID),
					SiteID:                types.StringValue(raw.SiteID),
					Name:                  types.StringValue(raw.Name),
					Description:           types.StringNull(),
					Enabled:               types.BoolValue(enabled),
					Index:                 types.Int64Null(),
					Metadata:              types.ObjectNull(metadataAttrTypes),
					IPProtocolScope:       types.ObjectNull(ipProtocolScopeAttrTypes),
					Source:                types.ObjectNull(endpointAttrTypes),
					Destination:           types.ObjectNull(endpointAttrTypes),
					ConnectionStateFilter: types.ListNull(types.StringType),
					LoggingEnabled:        types.BoolValue(logging),
					ReportFlowEnabled:     types.BoolNull(),
				}
				resp.Diagnostics.Append(resp.State.Set(ctx, &upgraded)...)
			},
		},
	}
}

func (r *FirewallPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", "Expected *client.Client")
		return
	}
	r.client = c.Network
}

func filterItemsListToDto(ctx context.Context, list types.List) ([]client.TrafficMatchingListItemDto, diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	var items []FilterItemModel
	diags := list.ElementsAs(ctx, &items, false)
	if diags.HasError() || len(items) == 0 {
		return nil, diags
	}
	out := make([]client.TrafficMatchingListItemDto, 0, len(items))
	for _, it := range items {
		d := client.TrafficMatchingListItemDto{
			Type: it.Type.ValueString(),
		}
		if !it.Value.IsNull() && !it.Value.IsUnknown() {
			d.Value = it.Value.ValueString()
		}
		if !it.Start.IsNull() && !it.Start.IsUnknown() {
			d.Start = it.Start.ValueString()
		}
		if !it.Stop.IsNull() && !it.Stop.IsUnknown() {
			d.Stop = it.Stop.ValueString()
		}
		out = append(out, d)
	}
	return out, diags
}

func filterItemsDtoToList(ctx context.Context, items []client.TrafficMatchingListItemDto) (types.List, diag.Diagnostics) {
	elemType := types.ObjectType{AttrTypes: filterItemAttrTypes}
	if len(items) == 0 {
		return types.ListNull(elemType), nil
	}
	out := make([]FilterItemModel, len(items))
	for i, it := range items {
		m := FilterItemModel{
			Type:  types.StringValue(it.Type),
			Value: types.StringNull(),
			Start: types.StringNull(),
			Stop:  types.StringNull(),
		}
		if it.Value != "" {
			m.Value = types.StringValue(it.Value)
		}
		if it.Start != "" {
			m.Start = types.StringValue(it.Start)
		}
		if it.Stop != "" {
			m.Stop = types.StringValue(it.Stop)
		}
		out[i] = m
	}
	return types.ListValueFrom(ctx, elemType, out)
}

func mapToEndpointDto(ctx context.Context, obj types.Object) (*client.FirewallEndpointDto, diag.Diagnostics) {
	var diags diag.Diagnostics
	if obj.IsNull() || obj.IsUnknown() {
		return nil, diags
	}
	var model FirewallEndpointModel
	diags.Append(obj.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil, diags
	}
	dto := &client.FirewallEndpointDto{}
	if !model.ZoneID.IsNull() && !model.ZoneID.IsUnknown() {
		dto.ZoneID = model.ZoneID.ValueString()
	}
	if !model.TrafficFilter.IsNull() && !model.TrafficFilter.IsUnknown() {
		var tfm TrafficFilterModel
		diags.Append(model.TrafficFilter.As(ctx, &tfm, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return nil, diags
		}
		tf := &client.TrafficFilterDto{}
		if !tfm.Type.IsNull() && !tfm.Type.IsUnknown() {
			tf.Type = tfm.Type.ValueString()
		}
		if nf := tfm.NetworkFilter; nf != nil {
			nfd := &client.NetworkFilterDto{
				MatchOpposite: !nf.MatchOpposite.IsNull() && !nf.MatchOpposite.IsUnknown() && nf.MatchOpposite.ValueBool(),
			}
			for _, id := range nf.NetworkIDs {
				if !id.IsNull() && !id.IsUnknown() {
					nfd.NetworkIDs = append(nfd.NetworkIDs, id.ValueString())
				}
			}
			tf.NetworkFilter = nfd
		}
		if ipf := tfm.IPAddressFilter; ipf != nil {
			items, d := filterItemsListToDto(ctx, ipf.Items)
			diags.Append(d...)
			ipfd := &client.IPAddressFilterDto{
				Type:          ipf.Type.ValueString(),
				MatchOpposite: !ipf.MatchOpposite.IsNull() && !ipf.MatchOpposite.IsUnknown() && ipf.MatchOpposite.ValueBool(),
				Items:         items,
			}
			if !ipf.TrafficMatchingListID.IsNull() && !ipf.TrafficMatchingListID.IsUnknown() {
				ipfd.TrafficMatchingListID = ipf.TrafficMatchingListID.ValueString()
			}
			tf.IPAddressFilter = ipfd
		}
		if pf := tfm.PortFilter; pf != nil {
			items, d := filterItemsListToDto(ctx, pf.Items)
			diags.Append(d...)
			pfd := &client.PortFilterDto{
				Type:          pf.Type.ValueString(),
				MatchOpposite: !pf.MatchOpposite.IsNull() && !pf.MatchOpposite.IsUnknown() && pf.MatchOpposite.ValueBool(),
				Items:         items,
			}
			if !pf.TrafficMatchingListID.IsNull() && !pf.TrafficMatchingListID.IsUnknown() {
				pfd.TrafficMatchingListID = pf.TrafficMatchingListID.ValueString()
			}
			tf.PortFilter = pfd
		}
		if mf := tfm.MACAddressFilter; mf != nil {
			mfd := &client.MACAddressFilterDto{
				MatchOpposite: !mf.MatchOpposite.IsNull() && !mf.MatchOpposite.IsUnknown() && mf.MatchOpposite.ValueBool(),
			}
			for _, mac := range mf.MACAddresses {
				if !mac.IsNull() && !mac.IsUnknown() {
					mfd.MACAddresses = append(mfd.MACAddresses, mac.ValueString())
				}
			}
			tf.MACAddressFilter = mfd
		}
		if df := tfm.DomainFilter; df != nil {
			dfd := &client.DomainFilterDto{}
			if !df.Type.IsNull() && !df.Type.IsUnknown() {
				dfd.Type = df.Type.ValueString()
			}
			for _, dom := range df.Domains {
				if !dom.IsNull() && !dom.IsUnknown() {
					dfd.Domains = append(dfd.Domains, dom.ValueString())
				}
			}
			tf.DomainFilter = dfd
		}
		if af := tfm.ApplicationFilter; af != nil {
			afd := &client.ApplicationFilterDto{}
			for _, aid := range af.ApplicationIDs {
				if !aid.IsNull() && !aid.IsUnknown() {
					afd.ApplicationIDs = append(afd.ApplicationIDs, int(aid.ValueInt64()))
				}
			}
			tf.ApplicationFilter = afd
		}
		dto.TrafficFilter = tf
	}
	return dto, diags
}

func mapToEndpointObject(ctx context.Context, dto *client.FirewallEndpointDto) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	if dto == nil || (dto.ZoneID == "" && dto.TrafficFilter == nil) {
		return types.ObjectNull(endpointAttrTypes), diags
	}

	model := FirewallEndpointModel{
		ZoneID:        types.StringNull(),
		TrafficFilter: types.ObjectNull(trafficFilterAttrTypes),
	}
	if dto.ZoneID != "" {
		model.ZoneID = types.StringValue(dto.ZoneID)
	}
	if tf := dto.TrafficFilter; tf != nil {
		tfm := TrafficFilterModel{
			Type: types.StringValue(tf.Type),
		}
		if nf := tf.NetworkFilter; nf != nil {
			nfm := &NetworkFilterModel{
				MatchOpposite: types.BoolValue(nf.MatchOpposite),
				NetworkIDs:    make([]types.String, len(nf.NetworkIDs)),
			}
			for i, id := range nf.NetworkIDs {
				nfm.NetworkIDs[i] = types.StringValue(id)
			}
			tfm.NetworkFilter = nfm
		}
		if ipf := tf.IPAddressFilter; ipf != nil {
			itemsList, d := filterItemsDtoToList(ctx, ipf.Items)
			diags.Append(d...)
			ipfm := &IPAddressFilterModel{
				Type:                  types.StringValue(ipf.Type),
				MatchOpposite:         types.BoolValue(ipf.MatchOpposite),
				TrafficMatchingListID: types.StringNull(),
				Items:                 itemsList,
			}
			if ipf.TrafficMatchingListID != "" {
				ipfm.TrafficMatchingListID = types.StringValue(ipf.TrafficMatchingListID)
			}
			tfm.IPAddressFilter = ipfm
		}
		if pf := tf.PortFilter; pf != nil {
			itemsList, d := filterItemsDtoToList(ctx, pf.Items)
			diags.Append(d...)
			pfm := &PortFilterModel{
				Type:                  types.StringValue(pf.Type),
				MatchOpposite:         types.BoolValue(pf.MatchOpposite),
				TrafficMatchingListID: types.StringNull(),
				Items:                 itemsList,
			}
			if pf.TrafficMatchingListID != "" {
				pfm.TrafficMatchingListID = types.StringValue(pf.TrafficMatchingListID)
			}
			tfm.PortFilter = pfm
		}
		if mf := tf.MACAddressFilter; mf != nil {
			mfm := &MACAddressFilterModel{
				MatchOpposite: types.BoolValue(mf.MatchOpposite),
				MACAddresses:  make([]types.String, len(mf.MACAddresses)),
			}
			for i, mac := range mf.MACAddresses {
				mfm.MACAddresses[i] = types.StringValue(mac)
			}
			tfm.MACAddressFilter = mfm
		}
		if df := tf.DomainFilter; df != nil {
			dfm := &DomainFilterModel{
				Type:    types.StringNull(),
				Domains: make([]types.String, len(df.Domains)),
			}
			if df.Type != "" {
				dfm.Type = types.StringValue(df.Type)
			}
			for i, dom := range df.Domains {
				dfm.Domains[i] = types.StringValue(dom)
			}
			tfm.DomainFilter = dfm
		}
		if af := tf.ApplicationFilter; af != nil {
			afm := &ApplicationFilterModel{
				ApplicationIDs: make([]types.Int64, len(af.ApplicationIDs)),
			}
			for i, aid := range af.ApplicationIDs {
				afm.ApplicationIDs[i] = types.Int64Value(int64(aid))
			}
			tfm.ApplicationFilter = afm
		}
		tfObj, d := types.ObjectValueFrom(ctx, trafficFilterAttrTypes, tfm)
		diags.Append(d...)
		model.TrafficFilter = tfObj
	}
	epObj, d := types.ObjectValueFrom(ctx, endpointAttrTypes, model)
	diags.Append(d...)
	return epObj, diags
}

func (r *FirewallPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FirewallPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto, diags := r.modelToDto(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.CreateFirewallPolicy(ctx, plan.SiteID.ValueString(), dto)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating UniFi Firewall Policy", err.Error())
		return
	}

	state, diags := r.dtoToModel(ctx, plan.SiteID.ValueString(), res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *FirewallPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FirewallPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.GetFirewallPolicy(ctx, state.SiteID.ValueString(), state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading UniFi Firewall Policy", err.Error())
		return
	}

	newState, diags := r.dtoToModel(ctx, state.SiteID.ValueString(), res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *FirewallPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan FirewallPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto, diags := r.modelToDto(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.UpdateFirewallPolicy(ctx, plan.SiteID.ValueString(), plan.ID.ValueString(), dto)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating UniFi Firewall Policy", err.Error())
		return
	}

	state, diags := r.dtoToModel(ctx, plan.SiteID.ValueString(), res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *FirewallPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state FirewallPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteFirewallPolicy(ctx, state.SiteID.ValueString(), state.ID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting UniFi Firewall Policy", err.Error())
		return
	}
}

func (r *FirewallPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import Identifier", fmt.Sprintf("Expected 'site_id/policy_id', got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("site_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func (r *FirewallPolicyResource) dtoToModel(ctx context.Context, siteID string, res *client.FirewallPolicyDto) (FirewallPolicyResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	state := FirewallPolicyResourceModel{
		ID:                    types.StringValue(res.ID),
		SiteID:                types.StringValue(siteID),
		Name:                  types.StringValue(res.Name),
		Description:           types.StringNull(),
		Enabled:               types.BoolValue(res.Enabled),
		Index:                 types.Int64Null(),
		Metadata:              types.ObjectNull(metadataAttrTypes),
		IPProtocolScope:       types.ObjectNull(ipProtocolScopeAttrTypes),
		Source:                types.ObjectNull(endpointAttrTypes),
		Destination:           types.ObjectNull(endpointAttrTypes),
		ConnectionStateFilter: types.ListNull(types.StringType),
		LoggingEnabled:        types.BoolValue(res.LoggingEnabled),
		ReportFlowEnabled:     types.BoolNull(),
	}

	if res.Description != "" {
		state.Description = types.StringValue(res.Description)
	}
	if res.Index != nil {
		state.Index = types.Int64Value(int64(*res.Index))
	}
	if res.ReportFlowEnabled != nil {
		state.ReportFlowEnabled = types.BoolValue(*res.ReportFlowEnabled)
	}

	if res.Metadata != nil {
		meta := MetadataModel{
			Origin:       types.StringNull(),
			Configurable: types.BoolNull(),
		}
		if res.Metadata.Origin != "" {
			meta.Origin = types.StringValue(res.Metadata.Origin)
		}
		if res.Metadata.Configurable != nil {
			meta.Configurable = types.BoolValue(*res.Metadata.Configurable)
		}
		metaObj, d := types.ObjectValueFrom(ctx, metadataAttrTypes, meta)
		diags.Append(d...)
		state.Metadata = metaObj
	}

	if res.Action != nil {
		act := &FirewallActionModel{
			Type:               types.StringValue(res.Action.Type),
			AllowReturnTraffic: types.BoolNull(),
		}
		if res.Action.AllowReturnTraffic != nil {
			act.AllowReturnTraffic = types.BoolValue(*res.Action.AllowReturnTraffic)
		}
		state.Action = act
	}

	if res.IPProtocolScope != nil {
		scope := IPProtocolScopeModel{
			IPVersion:      types.StringValue(res.IPProtocolScope.IPVersion),
			ProtocolFilter: types.ObjectNull(protocolFilterAttrTypes),
		}
		if pf := res.IPProtocolScope.ProtocolFilter; pf != nil {
			pfm := ProtocolFilterModel{
				Type:           types.StringValue(pf.Type),
				MatchOpposite:  types.BoolValue(pf.MatchOpposite),
				ProtocolName:   types.StringNull(),
				PresetName:     types.StringNull(),
				ProtocolNumber: types.Int64Null(),
			}
			if pf.Protocol != nil && pf.Protocol.Name != "" {
				pfm.ProtocolName = types.StringValue(pf.Protocol.Name)
			}
			if pf.Preset != nil && pf.Preset.Name != "" {
				pfm.PresetName = types.StringValue(pf.Preset.Name)
			}
			if pf.ProtocolNumber != nil {
				pfm.ProtocolNumber = types.Int64Value(int64(*pf.ProtocolNumber))
			}
			pfObj, d := types.ObjectValueFrom(ctx, protocolFilterAttrTypes, pfm)
			diags.Append(d...)
			scope.ProtocolFilter = pfObj
		}
		scopeObj, d := types.ObjectValueFrom(ctx, ipProtocolScopeAttrTypes, scope)
		diags.Append(d...)
		state.IPProtocolScope = scopeObj
	}

	if len(res.ConnectionStateFilter) > 0 {
		csList, d := types.ListValueFrom(ctx, types.StringType, res.ConnectionStateFilter)
		diags.Append(d...)
		state.ConnectionStateFilter = csList
	}

	srcObj, d := mapToEndpointObject(ctx, res.Source)
	diags.Append(d...)
	state.Source = srcObj

	dstObj, d := mapToEndpointObject(ctx, res.Destination)
	diags.Append(d...)
	state.Destination = dstObj

	return state, diags
}

func (r *FirewallPolicyResource) modelToDto(ctx context.Context, model FirewallPolicyResourceModel) (*client.FirewallPolicyDto, diag.Diagnostics) {
	var diags diag.Diagnostics
	dto := &client.FirewallPolicyDto{}
	if !model.Name.IsNull() && !model.Name.IsUnknown() {
		dto.Name = model.Name.ValueString()
	}
	if !model.Description.IsNull() && !model.Description.IsUnknown() {
		dto.Description = model.Description.ValueString()
	}
	if !model.Enabled.IsNull() && !model.Enabled.IsUnknown() {
		dto.Enabled = model.Enabled.ValueBool()
	}
	// Note: UniFi OS 6.0.19 Integration API v1 rejects $.index on POST/PUT
	// (api.request.unknown-property); index is read-only from GET/POST/PUT responses.
	if !model.LoggingEnabled.IsNull() && !model.LoggingEnabled.IsUnknown() {
		dto.LoggingEnabled = model.LoggingEnabled.ValueBool()
	}
	if !model.ReportFlowEnabled.IsNull() && !model.ReportFlowEnabled.IsUnknown() {
		rf := model.ReportFlowEnabled.ValueBool()
		dto.ReportFlowEnabled = &rf
	}

	if model.Action != nil {
		dto.Action = &client.FirewallActionDto{
			Type: model.Action.Type.ValueString(),
		}
		if !model.Action.AllowReturnTraffic.IsNull() && !model.Action.AllowReturnTraffic.IsUnknown() {
			art := model.Action.AllowReturnTraffic.ValueBool()
			dto.Action.AllowReturnTraffic = &art
		}
	}

	if !model.IPProtocolScope.IsNull() && !model.IPProtocolScope.IsUnknown() {
		var scopeModel IPProtocolScopeModel
		diags.Append(model.IPProtocolScope.As(ctx, &scopeModel, basetypes.ObjectAsOptions{})...)
		if !diags.HasError() {
			scope := &client.IPProtocolScopeDto{}
			if !scopeModel.IPVersion.IsNull() && !scopeModel.IPVersion.IsUnknown() {
				scope.IPVersion = scopeModel.IPVersion.ValueString()
			}
			if !scopeModel.ProtocolFilter.IsNull() && !scopeModel.ProtocolFilter.IsUnknown() {
				var pf ProtocolFilterModel
				diags.Append(scopeModel.ProtocolFilter.As(ctx, &pf, basetypes.ObjectAsOptions{})...)
				if !diags.HasError() {
					pfd := &client.ProtocolFilterDto{
						Type:          pf.Type.ValueString(),
						MatchOpposite: !pf.MatchOpposite.IsNull() && !pf.MatchOpposite.IsUnknown() && pf.MatchOpposite.ValueBool(),
					}
					if !pf.ProtocolName.IsNull() && !pf.ProtocolName.IsUnknown() && pf.ProtocolName.ValueString() != "" {
						pfd.Protocol = &client.NamedValueDto{Name: pf.ProtocolName.ValueString()}
					}
					if !pf.PresetName.IsNull() && !pf.PresetName.IsUnknown() && pf.PresetName.ValueString() != "" {
						pfd.Preset = &client.NamedValueDto{Name: pf.PresetName.ValueString()}
					}
					if !pf.ProtocolNumber.IsNull() && !pf.ProtocolNumber.IsUnknown() {
						pn := int(pf.ProtocolNumber.ValueInt64())
						pfd.ProtocolNumber = &pn
					}
					scope.ProtocolFilter = pfd
				}
			}
			dto.IPProtocolScope = scope
		}
	}

	if !model.ConnectionStateFilter.IsNull() && !model.ConnectionStateFilter.IsUnknown() {
		var cs []string
		diags.Append(model.ConnectionStateFilter.ElementsAs(ctx, &cs, false)...)
		dto.ConnectionStateFilter = cs
	}

	src, d := mapToEndpointDto(ctx, model.Source)
	diags.Append(d...)
	dto.Source = src

	dst, d := mapToEndpointDto(ctx, model.Destination)
	diags.Append(d...)
	dto.Destination = dst

	return dto, diags
}
