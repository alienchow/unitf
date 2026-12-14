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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	_ resource.Resource                 = &NetworkResource{}
	_ resource.ResourceWithConfigure    = &NetworkResource{}
	_ resource.ResourceWithImportState  = &NetworkResource{}
	_ resource.ResourceWithUpgradeState = &NetworkResource{}
)

type NetworkResource struct {
	client client.NetworkClient
}

type NetworkMetadataModel struct {
	Origin       types.String `tfsdk:"origin"`
	Configurable types.Bool   `tfsdk:"configurable"`
}

type NetworkResourceModel struct {
	ID                    types.String `tfsdk:"id"`
	SiteID                types.String `tfsdk:"site_id"`
	Name                  types.String `tfsdk:"name"`
	Management            types.String `tfsdk:"management"`
	Enabled               types.Bool   `tfsdk:"enabled"`
	VlanID                types.Int64  `tfsdk:"vlan_id"`
	ZoneID                types.String `tfsdk:"zone_id"`
	IsDefault             types.Bool   `tfsdk:"is_default"`
	IsolationEnabled      types.Bool   `tfsdk:"isolation_enabled"`
	MDNSForwardingEnabled types.Bool   `tfsdk:"mdns_forwarding_enabled"`
	InternetAccessEnabled types.Bool   `tfsdk:"internet_access_enabled"`
	CellularBackupEnabled types.Bool   `tfsdk:"cellular_backup_enabled"`
	Metadata              types.Object `tfsdk:"metadata"`
	IPv4Configuration     types.Object `tfsdk:"ipv4_configuration"`
	DHCPGuarding          types.Object `tfsdk:"dhcp_guarding"`
}

type IPv4ConfigurationModel struct {
	AutoScaleEnabled  types.Bool   `tfsdk:"auto_scale_enabled"`
	HostIPAddress     types.String `tfsdk:"host_ip_address"`
	PrefixLength      types.Int64  `tfsdk:"prefix_length"`
	DHCPConfiguration types.Object `tfsdk:"dhcp_configuration"`
}

type DHCPConfigurationModel struct {
	Mode                         types.String `tfsdk:"mode"`
	IPAddressRange               types.Object `tfsdk:"ip_address_range"`
	DNSServerIPAddressesOverride types.List   `tfsdk:"dns_server_ip_addresses_override"`
	LeaseTimeSeconds             types.Int64  `tfsdk:"lease_time_seconds"`
	DomainName                   types.String `tfsdk:"domain_name"`
	PingConflictDetectionEnabled types.Bool   `tfsdk:"ping_conflict_detection_enabled"`
}

type IPAddressRangeModel struct {
	Start types.String `tfsdk:"start"`
	Stop  types.String `tfsdk:"stop"`
}

type DHCPGuardingModel struct {
	Enabled   types.Bool `tfsdk:"enabled"`
	ServerIPs types.List `tfsdk:"server_ips"`
}

var (
	networkMetadataAttrTypes = map[string]attr.Type{
		"origin":       types.StringType,
		"configurable": types.BoolType,
	}
	ipAddressRangeAttrTypes = map[string]attr.Type{
		"start": types.StringType,
		"stop":  types.StringType,
	}
	dhcpConfigurationAttrTypes = map[string]attr.Type{
		"mode":                             types.StringType,
		"ip_address_range":                 types.ObjectType{AttrTypes: ipAddressRangeAttrTypes},
		"dns_server_ip_addresses_override": types.ListType{ElemType: types.StringType},
		"lease_time_seconds":               types.Int64Type,
		"domain_name":                      types.StringType,
		"ping_conflict_detection_enabled":  types.BoolType,
	}
	ipv4ConfigurationAttrTypes = map[string]attr.Type{
		"auto_scale_enabled": types.BoolType,
		"host_ip_address":    types.StringType,
		"prefix_length":      types.Int64Type,
		"dhcp_configuration": types.ObjectType{AttrTypes: dhcpConfigurationAttrTypes},
	}
	dhcpGuardingAttrTypes = map[string]attr.Type{
		"enabled":    types.BoolType,
		"server_ips": types.ListType{ElemType: types.StringType},
	}
)

func NewNetworkResource() resource.Resource {
	return &NetworkResource{}
}

func (r *NetworkResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network"
}

func (r *NetworkResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:     1,
		Description: "Manages a UniFi Network (UniFi OS 6.0.19+ Integration API v1).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique Network UUID.",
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
				Description: "Name of the network.",
			},
			"management": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Network management mode: GATEWAY, SWITCH, or UNMANAGED.",
				Validators: []validator.String{
					stringvalidator.OneOf("GATEWAY", "SWITCH", "UNMANAGED"),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the network is enabled.",
			},
			"vlan_id": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "VLAN ID (1-4094).",
			},
			"zone_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Firewall zone UUID assigned to this network.",
			},
			"is_default": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether this is the default network (maps to JSON 'default').",
			},
			"isolation_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether network isolation is enabled.",
			},
			"mdns_forwarding_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether mDNS forwarding is enabled.",
			},
			"internet_access_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether internet access is enabled for this network.",
			},
			"cellular_backup_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether cellular backup is enabled for this network.",
			},
			"metadata": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "Read-only metadata reported by UniFi.",
				Attributes: map[string]schema.Attribute{
					"origin": schema.StringAttribute{
						Computed: true,
					},
					"configurable": schema.BoolAttribute{
						Computed: true,
					},
				},
			},
			"ipv4_configuration": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "IPv4 subnet and DHCP configuration.",
				Attributes: map[string]schema.Attribute{
					"auto_scale_enabled": schema.BoolAttribute{
						Optional: true,
						Computed: true,
					},
					"host_ip_address": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Gateway IPv4 host address (e.g. 10.10.0.1).",
					},
					"prefix_length": schema.Int64Attribute{
						Optional:    true,
						Computed:    true,
						Description: "IPv4 CIDR prefix length (e.g. 24, 16).",
					},
					"dhcp_configuration": schema.SingleNestedAttribute{
						Optional:    true,
						Computed:    true,
						Description: "DHCP server configuration.",
						Attributes: map[string]schema.Attribute{
							"mode": schema.StringAttribute{
								Optional:    true,
								Computed:    true,
								Description: "DHCP mode (e.g. SERVER, RELAY, NONE).",
							},
							"ip_address_range": schema.SingleNestedAttribute{
								Optional: true,
								Computed: true,
								Attributes: map[string]schema.Attribute{
									"start": schema.StringAttribute{Optional: true, Computed: true},
									"stop":  schema.StringAttribute{Optional: true, Computed: true},
								},
							},
							"dns_server_ip_addresses_override": schema.ListAttribute{
								ElementType: types.StringType,
								Optional:    true,
								Computed:    true,
								Description: "Custom DHCP DNS server IPv4 addresses.",
							},
							"lease_time_seconds": schema.Int64Attribute{
								Optional: true,
								Computed: true,
							},
							"domain_name": schema.StringAttribute{
								Optional: true,
								Computed: true,
							},
							"ping_conflict_detection_enabled": schema.BoolAttribute{
								Optional: true,
								Computed: true,
							},
						},
					},
				},
			},
			"dhcp_guarding": schema.SingleNestedAttribute{
				Optional: true,
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{Required: true},
					"server_ips": schema.ListAttribute{
						ElementType: types.StringType,
						Optional:    true,
						Computed:    true,
					},
				},
			},
		},
	}
}

func (r *NetworkResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var raw struct {
					ID     string `json:"id"`
					SiteID string `json:"site_id"`
					Name   string `json:"name"`
				}
				if req.RawState != nil && len(req.RawState.JSON) > 0 {
					if err := json.Unmarshal(req.RawState.JSON, &raw); err != nil {
						resp.Diagnostics.AddError("Error Upgrading Network State", err.Error())
						return
					}
				}
				upgraded := NetworkResourceModel{
					ID:                    types.StringValue(raw.ID),
					SiteID:                types.StringValue(raw.SiteID),
					Name:                  types.StringValue(raw.Name),
					Management:            types.StringNull(),
					Enabled:               types.BoolNull(),
					VlanID:                types.Int64Null(),
					ZoneID:                types.StringNull(),
					IsDefault:             types.BoolNull(),
					IsolationEnabled:      types.BoolNull(),
					MDNSForwardingEnabled: types.BoolNull(),
					InternetAccessEnabled: types.BoolNull(),
					CellularBackupEnabled: types.BoolNull(),
					Metadata:              types.ObjectNull(networkMetadataAttrTypes),
					IPv4Configuration:     types.ObjectNull(ipv4ConfigurationAttrTypes),
					DHCPGuarding:          types.ObjectNull(dhcpGuardingAttrTypes),
				}
				resp.Diagnostics.Append(resp.State.Set(ctx, &upgraded)...)
			},
		},
	}
}

func (r *NetworkResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *NetworkResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan NetworkResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto, diags := r.modelToDto(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.CreateNetwork(ctx, plan.SiteID.ValueString(), dto)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating UniFi Network", err.Error())
		return
	}

	state, diags := r.dtoToModel(ctx, plan.SiteID.ValueString(), res.ID, res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *NetworkResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state NetworkResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Calls per-ID GET /v1/sites/{siteId}/networks/{id} to retrieve full 6.0.19 network details.
	res, err := r.client.GetNetwork(ctx, state.SiteID.ValueString(), state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading UniFi Network", err.Error())
		return
	}

	newState, diags := r.dtoToModel(ctx, state.SiteID.ValueString(), state.ID.ValueString(), res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *NetworkResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan NetworkResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto, diags := r.modelToDto(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.UpdateNetwork(ctx, plan.SiteID.ValueString(), plan.ID.ValueString(), dto)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating UniFi Network", err.Error())
		return
	}

	state, diags := r.dtoToModel(ctx, plan.SiteID.ValueString(), res.ID, res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *NetworkResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state NetworkResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteNetwork(ctx, state.SiteID.ValueString(), state.ID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting UniFi Network", err.Error())
		return
	}
}

func (r *NetworkResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import Identifier", fmt.Sprintf("Expected 'site_id/network_id', got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("site_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func (r *NetworkResource) modelToDto(ctx context.Context, plan NetworkResourceModel) (*client.NetworkDto, diag.Diagnostics) {
	var diags diag.Diagnostics
	dto := &client.NetworkDto{}

	if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
		dto.Name = plan.Name.ValueString()
	}
	if !plan.Management.IsNull() && !plan.Management.IsUnknown() {
		dto.Management = plan.Management.ValueString()
	}
	if !plan.Enabled.IsNull() && !plan.Enabled.IsUnknown() {
		v := plan.Enabled.ValueBool()
		dto.Enabled = &v
	}
	if !plan.VlanID.IsNull() && !plan.VlanID.IsUnknown() {
		v := int(plan.VlanID.ValueInt64())
		dto.VlanID = &v
	}
	if !plan.ZoneID.IsNull() && !plan.ZoneID.IsUnknown() {
		dto.ZoneID = plan.ZoneID.ValueString()
	}
	if !plan.IsolationEnabled.IsNull() && !plan.IsolationEnabled.IsUnknown() {
		v := plan.IsolationEnabled.ValueBool()
		dto.IsolationEnabled = &v
	}
	if !plan.MDNSForwardingEnabled.IsNull() && !plan.MDNSForwardingEnabled.IsUnknown() {
		v := plan.MDNSForwardingEnabled.ValueBool()
		dto.MDNSForwardingEnabled = &v
	}
	if !plan.InternetAccessEnabled.IsNull() && !plan.InternetAccessEnabled.IsUnknown() {
		v := plan.InternetAccessEnabled.ValueBool()
		dto.InternetAccessEnabled = &v
	}
	if !plan.CellularBackupEnabled.IsNull() && !plan.CellularBackupEnabled.IsUnknown() {
		v := plan.CellularBackupEnabled.ValueBool()
		dto.CellularBackupEnabled = &v
	}

	if !plan.IPv4Configuration.IsNull() && !plan.IPv4Configuration.IsUnknown() {
		var ipv4Model IPv4ConfigurationModel
		diags.Append(plan.IPv4Configuration.As(ctx, &ipv4Model, basetypes.ObjectAsOptions{})...)
		if !diags.HasError() {
			ipv4 := &client.IPv4ConfigurationDto{}
			if !ipv4Model.AutoScaleEnabled.IsNull() && !ipv4Model.AutoScaleEnabled.IsUnknown() {
				v := ipv4Model.AutoScaleEnabled.ValueBool()
				ipv4.AutoScaleEnabled = &v
			}
			if !ipv4Model.HostIPAddress.IsNull() && !ipv4Model.HostIPAddress.IsUnknown() {
				ipv4.HostIPAddress = ipv4Model.HostIPAddress.ValueString()
			}
			if !ipv4Model.PrefixLength.IsNull() && !ipv4Model.PrefixLength.IsUnknown() {
				v := int(ipv4Model.PrefixLength.ValueInt64())
				ipv4.PrefixLength = &v
			}
			if !ipv4Model.DHCPConfiguration.IsNull() && !ipv4Model.DHCPConfiguration.IsUnknown() {
				var dc DHCPConfigurationModel
				diags.Append(ipv4Model.DHCPConfiguration.As(ctx, &dc, basetypes.ObjectAsOptions{})...)
				if !diags.HasError() {
					dhcp := &client.DHCPConfigurationDto{}
					if !dc.Mode.IsNull() && !dc.Mode.IsUnknown() {
						dhcp.Mode = dc.Mode.ValueString()
					}
					if !dc.IPAddressRange.IsNull() && !dc.IPAddressRange.IsUnknown() {
						var rngModel IPAddressRangeModel
						diags.Append(dc.IPAddressRange.As(ctx, &rngModel, basetypes.ObjectAsOptions{})...)
						if !diags.HasError() {
							rng := &client.IPAddressRangeDto{}
							if !rngModel.Start.IsNull() && !rngModel.Start.IsUnknown() {
								rng.Start = rngModel.Start.ValueString()
							}
							if !rngModel.Stop.IsNull() && !rngModel.Stop.IsUnknown() {
								rng.Stop = rngModel.Stop.ValueString()
							}
							dhcp.IPAddressRange = rng
						}
					}
					if !dc.DNSServerIPAddressesOverride.IsNull() && !dc.DNSServerIPAddressesOverride.IsUnknown() {
						var dns []string
						diags.Append(dc.DNSServerIPAddressesOverride.ElementsAs(ctx, &dns, false)...)
						dhcp.DNSServerIPAddressesOverride = dns
					}
					if !dc.LeaseTimeSeconds.IsNull() && !dc.LeaseTimeSeconds.IsUnknown() {
						v := dc.LeaseTimeSeconds.ValueInt64()
						dhcp.LeaseTimeSeconds = &v
					}
					if !dc.DomainName.IsNull() && !dc.DomainName.IsUnknown() {
						dhcp.DomainName = dc.DomainName.ValueString()
					}
					if !dc.PingConflictDetectionEnabled.IsNull() && !dc.PingConflictDetectionEnabled.IsUnknown() {
						v := dc.PingConflictDetectionEnabled.ValueBool()
						dhcp.PingConflictDetectionEnabled = &v
					}
					ipv4.DHCPConfiguration = dhcp
				}
			}
			dto.IPv4Configuration = ipv4
		}
	}

	if !plan.DHCPGuarding.IsNull() && !plan.DHCPGuarding.IsUnknown() {
		var dgModel DHCPGuardingModel
		diags.Append(plan.DHCPGuarding.As(ctx, &dgModel, basetypes.ObjectAsOptions{})...)
		if !diags.HasError() {
			dg := &client.NetworkDHCPGuarding{}
			if !dgModel.Enabled.IsNull() && !dgModel.Enabled.IsUnknown() {
				dg.Enabled = dgModel.Enabled.ValueBool()
			}
			if !dgModel.ServerIPs.IsNull() && !dgModel.ServerIPs.IsUnknown() {
				var ips []string
				diags.Append(dgModel.ServerIPs.ElementsAs(ctx, &ips, false)...)
				dg.ServerIPs = ips
			}
			dto.DHCPGuarding = dg
		}
	}

	return dto, diags
}

func (r *NetworkResource) dtoToModel(ctx context.Context, siteID string, id string, res *client.NetworkDto) (NetworkResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	state := NetworkResourceModel{
		ID:                    types.StringValue(id),
		SiteID:                types.StringValue(siteID),
		Name:                  types.StringValue(res.Name),
		Management:            types.StringNull(),
		Enabled:               types.BoolNull(),
		VlanID:                types.Int64Null(),
		ZoneID:                types.StringNull(),
		IsDefault:             types.BoolNull(),
		IsolationEnabled:      types.BoolNull(),
		MDNSForwardingEnabled: types.BoolNull(),
		InternetAccessEnabled: types.BoolNull(),
		CellularBackupEnabled: types.BoolNull(),
		Metadata:              types.ObjectNull(networkMetadataAttrTypes),
		IPv4Configuration:     types.ObjectNull(ipv4ConfigurationAttrTypes),
		DHCPGuarding:          types.ObjectNull(dhcpGuardingAttrTypes),
	}

	if res.Management != "" {
		state.Management = types.StringValue(res.Management)
	}
	if res.Enabled != nil {
		state.Enabled = types.BoolValue(*res.Enabled)
	}
	if res.VlanID != nil {
		state.VlanID = types.Int64Value(int64(*res.VlanID))
	}
	if res.ZoneID != "" {
		state.ZoneID = types.StringValue(res.ZoneID)
	}
	if res.Default != nil {
		state.IsDefault = types.BoolValue(*res.Default)
	}
	if res.IsolationEnabled != nil {
		state.IsolationEnabled = types.BoolValue(*res.IsolationEnabled)
	}
	if res.MDNSForwardingEnabled != nil {
		state.MDNSForwardingEnabled = types.BoolValue(*res.MDNSForwardingEnabled)
	}
	if res.InternetAccessEnabled != nil {
		state.InternetAccessEnabled = types.BoolValue(*res.InternetAccessEnabled)
	}
	if res.CellularBackupEnabled != nil {
		state.CellularBackupEnabled = types.BoolValue(*res.CellularBackupEnabled)
	}

	if res.Metadata != nil {
		meta := NetworkMetadataModel{
			Origin:       types.StringNull(),
			Configurable: types.BoolNull(),
		}
		if res.Metadata.Origin != "" {
			meta.Origin = types.StringValue(res.Metadata.Origin)
		}
		if res.Metadata.Configurable != nil {
			meta.Configurable = types.BoolValue(*res.Metadata.Configurable)
		}
		metaObj, d := types.ObjectValueFrom(ctx, networkMetadataAttrTypes, meta)
		diags.Append(d...)
		state.Metadata = metaObj
	}

	if res.IPv4Configuration != nil {
		ipv4 := IPv4ConfigurationModel{
			AutoScaleEnabled:  types.BoolNull(),
			HostIPAddress:     types.StringNull(),
			PrefixLength:      types.Int64Null(),
			DHCPConfiguration: types.ObjectNull(dhcpConfigurationAttrTypes),
		}
		if res.IPv4Configuration.AutoScaleEnabled != nil {
			ipv4.AutoScaleEnabled = types.BoolValue(*res.IPv4Configuration.AutoScaleEnabled)
		}
		if res.IPv4Configuration.HostIPAddress != "" {
			ipv4.HostIPAddress = types.StringValue(res.IPv4Configuration.HostIPAddress)
		}
		if res.IPv4Configuration.PrefixLength != nil {
			ipv4.PrefixLength = types.Int64Value(int64(*res.IPv4Configuration.PrefixLength))
		}
		if dc := res.IPv4Configuration.DHCPConfiguration; dc != nil {
			dhcp := DHCPConfigurationModel{
				Mode:                         types.StringNull(),
				IPAddressRange:               types.ObjectNull(ipAddressRangeAttrTypes),
				DNSServerIPAddressesOverride: types.ListNull(types.StringType),
				LeaseTimeSeconds:             types.Int64Null(),
				DomainName:                   types.StringNull(),
				PingConflictDetectionEnabled: types.BoolNull(),
			}
			if dc.Mode != "" {
				dhcp.Mode = types.StringValue(dc.Mode)
			}
			if dc.IPAddressRange != nil {
				rng := IPAddressRangeModel{
					Start: types.StringNull(),
					Stop:  types.StringNull(),
				}
				if dc.IPAddressRange.Start != "" {
					rng.Start = types.StringValue(dc.IPAddressRange.Start)
				}
				if dc.IPAddressRange.Stop != "" {
					rng.Stop = types.StringValue(dc.IPAddressRange.Stop)
				}
				rngObj, d := types.ObjectValueFrom(ctx, ipAddressRangeAttrTypes, rng)
				diags.Append(d...)
				dhcp.IPAddressRange = rngObj
			}
			if len(dc.DNSServerIPAddressesOverride) > 0 {
				dnsList, d := types.ListValueFrom(ctx, types.StringType, dc.DNSServerIPAddressesOverride)
				diags.Append(d...)
				dhcp.DNSServerIPAddressesOverride = dnsList
			}
			if dc.LeaseTimeSeconds != nil {
				dhcp.LeaseTimeSeconds = types.Int64Value(*dc.LeaseTimeSeconds)
			}
			if dc.DomainName != "" {
				dhcp.DomainName = types.StringValue(dc.DomainName)
			}
			if dc.PingConflictDetectionEnabled != nil {
				dhcp.PingConflictDetectionEnabled = types.BoolValue(*dc.PingConflictDetectionEnabled)
			}
			dhcpObj, d := types.ObjectValueFrom(ctx, dhcpConfigurationAttrTypes, dhcp)
			diags.Append(d...)
			ipv4.DHCPConfiguration = dhcpObj
		}
		ipv4Obj, d := types.ObjectValueFrom(ctx, ipv4ConfigurationAttrTypes, ipv4)
		diags.Append(d...)
		state.IPv4Configuration = ipv4Obj
	}

	if res.DHCPGuarding != nil {
		dg := DHCPGuardingModel{
			Enabled:   types.BoolValue(res.DHCPGuarding.Enabled),
			ServerIPs: types.ListNull(types.StringType),
		}
		if len(res.DHCPGuarding.ServerIPs) > 0 {
			ipsList, d := types.ListValueFrom(ctx, types.StringType, res.DHCPGuarding.ServerIPs)
			diags.Append(d...)
			dg.ServerIPs = ipsList
		}
		dgObj, d := types.ObjectValueFrom(ctx, dhcpGuardingAttrTypes, dg)
		diags.Append(d...)
		state.DHCPGuarding = dgObj
	}

	return state, diags
}
