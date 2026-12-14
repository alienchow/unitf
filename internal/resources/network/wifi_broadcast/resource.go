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
	_ resource.Resource                 = &WifiBroadcastResource{}
	_ resource.ResourceWithConfigure    = &WifiBroadcastResource{}
	_ resource.ResourceWithImportState  = &WifiBroadcastResource{}
	_ resource.ResourceWithUpgradeState = &WifiBroadcastResource{}
)

type WifiBroadcastResource struct {
	client client.NetworkClient
}

type WifiMetadataModel struct {
	Origin       types.String `tfsdk:"origin"`
	Configurable types.Bool   `tfsdk:"configurable"`
}

type WifiSecurityConfigurationModel struct {
	Type               types.String `tfsdk:"type"`
	Passphrase         types.String `tfsdk:"passphrase"`
	FastRoamingEnabled types.Bool   `tfsdk:"fast_roaming_enabled"`
}

type WifiHotspotConfigurationModel struct {
	Type types.String `tfsdk:"type"`
}

type WifiBroadcastResourceModel struct {
	ID                                  types.String `tfsdk:"id"`
	SiteID                              types.String `tfsdk:"site_id"`
	Name                                types.String `tfsdk:"name"`
	Type                                types.String `tfsdk:"type"`
	Enabled                             types.Bool   `tfsdk:"enabled"`
	NetworkID                           types.String `tfsdk:"network_id"`
	SecurityConfiguration               types.Object `tfsdk:"security_configuration"`
	ClientIsolationEnabled              types.Bool   `tfsdk:"client_isolation_enabled"`
	MulticastToUnicastConversionEnabled types.Bool   `tfsdk:"multicast_to_unicast_conversion_enabled"`
	HideName                            types.Bool   `tfsdk:"hide_name"`
	BroadcastingFrequenciesGHz          types.List   `tfsdk:"broadcasting_frequencies_ghz"`
	HotspotConfiguration                types.Object `tfsdk:"hotspot_configuration"`
	Metadata                            types.Object `tfsdk:"metadata"`
}

var (
	wifiMetadataAttrTypes = map[string]attr.Type{
		"origin":       types.StringType,
		"configurable": types.BoolType,
	}
	wifiSecurityConfigAttrTypes = map[string]attr.Type{
		"type":                 types.StringType,
		"passphrase":           types.StringType,
		"fast_roaming_enabled": types.BoolType,
	}
	wifiHotspotConfigAttrTypes = map[string]attr.Type{
		"type": types.StringType,
	}
)

func NewWifiBroadcastResource() resource.Resource {
	return &WifiBroadcastResource{}
}

func (r *WifiBroadcastResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_wifi_broadcast"
}

func (r *WifiBroadcastResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:     1,
		Description: "Manages a UniFi WiFi Broadcast (UniFi OS 6.0.19+ Integration API v1).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique WiFi Broadcast UUID.",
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
				Description: "SSID name of the WiFi broadcast.",
			},
			"type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "WiFi broadcast type: STANDARD or IOT_OPTIMIZED.",
				Validators: []validator.String{
					stringvalidator.OneOf("STANDARD", "IOT_OPTIMIZED"),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the WiFi broadcast is enabled.",
			},
			"network_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the network bound to this WiFi broadcast.",
			},
			"security_configuration": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "WiFi security configuration.",
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Required:    true,
						Description: "Security protocol (e.g. OPEN, WPA2_PERSONAL, WPA3_PERSONAL, WPA2_WPA3_PERSONAL).",
					},
					"passphrase": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Sensitive:   true,
						Description: "WiFi passphrase.",
					},
					"fast_roaming_enabled": schema.BoolAttribute{
						Optional: true,
						Computed: true,
					},
				},
			},
			"client_isolation_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether client device isolation is enabled.",
			},
			"multicast_to_unicast_conversion_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether multicast-to-unicast conversion is enabled.",
			},
			"hide_name": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the SSID is hidden.",
			},
			"broadcasting_frequencies_ghz": schema.ListAttribute{
				ElementType: types.Float64Type,
				Optional:    true,
				Computed:    true,
				Description: "Radio frequency bands in GHz (e.g. [2.4, 5]).",
			},
			"hotspot_configuration": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Optional hotspot configuration.",
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Required: true,
					},
				},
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
		},
	}
}

func (r *WifiBroadcastResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var raw struct {
					ID        string `json:"id"`
					SiteID    string `json:"site_id"`
					Name      string `json:"name"`
					Enabled   *bool  `json:"enabled"`
					NetworkID string `json:"network_id"`
				}
				if req.RawState != nil && len(req.RawState.JSON) > 0 {
					if err := json.Unmarshal(req.RawState.JSON, &raw); err != nil {
						resp.Diagnostics.AddError("Error Upgrading WiFi Broadcast State", err.Error())
						return
					}
				}
				enabled := true
				if raw.Enabled != nil {
					enabled = *raw.Enabled
				}
				upgraded := WifiBroadcastResourceModel{
					ID:                                  types.StringValue(raw.ID),
					SiteID:                              types.StringValue(raw.SiteID),
					Name:                                types.StringValue(raw.Name),
					Type:                                types.StringNull(),
					Enabled:                             types.BoolValue(enabled),
					NetworkID:                           types.StringValue(raw.NetworkID),
					SecurityConfiguration:               types.ObjectNull(wifiSecurityConfigAttrTypes),
					ClientIsolationEnabled:              types.BoolNull(),
					MulticastToUnicastConversionEnabled: types.BoolNull(),
					HideName:                            types.BoolNull(),
					BroadcastingFrequenciesGHz:          types.ListNull(types.Float64Type),
					HotspotConfiguration:                types.ObjectNull(wifiHotspotConfigAttrTypes),
					Metadata:                            types.ObjectNull(wifiMetadataAttrTypes),
				}
				resp.Diagnostics.Append(resp.State.Set(ctx, &upgraded)...)
			},
		},
	}
}

func (r *WifiBroadcastResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *WifiBroadcastResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WifiBroadcastResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto, diags := r.modelToDto(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.CreateWifiBroadcast(ctx, plan.SiteID.ValueString(), dto)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating UniFi WiFi Broadcast", err.Error())
		return
	}

	state, diags := r.dtoToModel(ctx, plan.SiteID.ValueString(), res.ID, res, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *WifiBroadcastResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WifiBroadcastResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Calls per-ID GET /v1/sites/{siteId}/wifi/broadcasts/{id} to retrieve full 6.0.19 WiFi details.
	res, err := r.client.GetWifiBroadcast(ctx, state.SiteID.ValueString(), state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading UniFi WiFi Broadcast", err.Error())
		return
	}

	newState, diags := r.dtoToModel(ctx, state.SiteID.ValueString(), state.ID.ValueString(), res, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *WifiBroadcastResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan WifiBroadcastResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto, diags := r.modelToDto(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Preserve UniFi OS 6.0.19 required radio flags not modeled in HCL.
	if existing, err := r.client.GetWifiBroadcast(ctx, plan.SiteID.ValueString(), plan.ID.ValueString()); err == nil && existing != nil {
		dto.UapsdEnabled = existing.UapsdEnabled
		dto.Channel2gLockedTo6 = existing.Channel2gLockedTo6
		dto.DtimPeriod2gLockedTo3 = existing.DtimPeriod2gLockedTo3
	}

	res, err := r.client.UpdateWifiBroadcast(ctx, plan.SiteID.ValueString(), plan.ID.ValueString(), dto)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating UniFi WiFi Broadcast", err.Error())
		return
	}

	state, diags := r.dtoToModel(ctx, plan.SiteID.ValueString(), res.ID, res, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *WifiBroadcastResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state WifiBroadcastResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteWifiBroadcast(ctx, state.SiteID.ValueString(), state.ID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting UniFi WiFi Broadcast", err.Error())
		return
	}
}

func (r *WifiBroadcastResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import Identifier", fmt.Sprintf("Expected 'site_id/wlan_id', got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("site_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func (r *WifiBroadcastResource) dtoToModel(ctx context.Context, siteID string, id string, res *client.WifiBroadcastDto, prior WifiBroadcastResourceModel) (WifiBroadcastResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	networkID := res.NetworkID
	if networkID == "" && res.Network != nil {
		networkID = res.Network.NetworkID
	}

	state := WifiBroadcastResourceModel{
		ID:                                  types.StringValue(id),
		SiteID:                              types.StringValue(siteID),
		Name:                                types.StringValue(res.Name),
		Type:                                types.StringNull(),
		Enabled:                             types.BoolValue(res.Enabled),
		NetworkID:                           types.StringValue(networkID),
		SecurityConfiguration:               types.ObjectNull(wifiSecurityConfigAttrTypes),
		ClientIsolationEnabled:              types.BoolNull(),
		MulticastToUnicastConversionEnabled: types.BoolNull(),
		HideName:                            types.BoolNull(),
		BroadcastingFrequenciesGHz:          types.ListNull(types.Float64Type),
		HotspotConfiguration:                types.ObjectNull(wifiHotspotConfigAttrTypes),
		Metadata:                            types.ObjectNull(wifiMetadataAttrTypes),
	}

	if res.Type != "" {
		state.Type = types.StringValue(res.Type)
	}
	if res.ClientIsolationEnabled != nil {
		state.ClientIsolationEnabled = types.BoolValue(*res.ClientIsolationEnabled)
	}
	if res.MulticastToUnicastConversionEnabled != nil {
		state.MulticastToUnicastConversionEnabled = types.BoolValue(*res.MulticastToUnicastConversionEnabled)
	}
	if res.HideName != nil {
		state.HideName = types.BoolValue(*res.HideName)
	}
	if len(res.BroadcastingFrequenciesGHz) > 0 {
		freqs, d := types.ListValueFrom(ctx, types.Float64Type, res.BroadcastingFrequenciesGHz)
		diags.Append(d...)
		state.BroadcastingFrequenciesGHz = freqs
	}
	if res.HotspotConfiguration != nil && res.HotspotConfiguration.Type != "" {
		hsObj, d := types.ObjectValueFrom(ctx, wifiHotspotConfigAttrTypes, WifiHotspotConfigurationModel{
			Type: types.StringValue(res.HotspotConfiguration.Type),
		})
		diags.Append(d...)
		state.HotspotConfiguration = hsObj
	}
	if res.SecurityConfiguration != nil {
		sec := WifiSecurityConfigurationModel{
			Type:               types.StringValue(res.SecurityConfiguration.Type),
			Passphrase:         types.StringNull(),
			FastRoamingEnabled: types.BoolNull(),
		}
		if res.SecurityConfiguration.Passphrase != "" {
			sec.Passphrase = types.StringValue(res.SecurityConfiguration.Passphrase)
		} else if !prior.SecurityConfiguration.IsNull() && !prior.SecurityConfiguration.IsUnknown() {
			var priorSec WifiSecurityConfigurationModel
			if d := prior.SecurityConfiguration.As(ctx, &priorSec, basetypes.ObjectAsOptions{}); !d.HasError() {
				sec.Passphrase = priorSec.Passphrase
			}
		}
		if res.SecurityConfiguration.FastRoamingEnabled != nil {
			sec.FastRoamingEnabled = types.BoolValue(*res.SecurityConfiguration.FastRoamingEnabled)
		}
		secObj, d := types.ObjectValueFrom(ctx, wifiSecurityConfigAttrTypes, sec)
		diags.Append(d...)
		state.SecurityConfiguration = secObj
	}
	if res.Metadata != nil {
		meta := WifiMetadataModel{
			Origin:       types.StringNull(),
			Configurable: types.BoolNull(),
		}
		if res.Metadata.Origin != "" {
			meta.Origin = types.StringValue(res.Metadata.Origin)
		}
		if res.Metadata.Configurable != nil {
			meta.Configurable = types.BoolValue(*res.Metadata.Configurable)
		}
		metaObj, d := types.ObjectValueFrom(ctx, wifiMetadataAttrTypes, meta)
		diags.Append(d...)
		state.Metadata = metaObj
	}

	return state, diags
}

func (r *WifiBroadcastResource) modelToDto(ctx context.Context, plan WifiBroadcastResourceModel) (*client.WifiBroadcastDto, diag.Diagnostics) {
	var diags diag.Diagnostics
	dto := &client.WifiBroadcastDto{}

	if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
		dto.Name = plan.Name.ValueString()
	}
	if !plan.Type.IsNull() && !plan.Type.IsUnknown() {
		dto.Type = plan.Type.ValueString()
	}
	if !plan.Enabled.IsNull() && !plan.Enabled.IsUnknown() {
		dto.Enabled = plan.Enabled.ValueBool()
	}
	if !plan.NetworkID.IsNull() && !plan.NetworkID.IsUnknown() {
		dto.Network = &client.WifiBroadcastNetworkDto{
			Type:      "SPECIFIC",
			NetworkID: plan.NetworkID.ValueString(),
		}
	}
	if !plan.SecurityConfiguration.IsNull() && !plan.SecurityConfiguration.IsUnknown() {
		var secModel WifiSecurityConfigurationModel
		diags.Append(plan.SecurityConfiguration.As(ctx, &secModel, basetypes.ObjectAsOptions{})...)
		if !diags.HasError() {
			sec := &client.WifiSecurityConfigurationDto{
				Type: secModel.Type.ValueString(),
			}
			if !secModel.Passphrase.IsNull() && !secModel.Passphrase.IsUnknown() {
				sec.Passphrase = secModel.Passphrase.ValueString()
			}
			if !secModel.FastRoamingEnabled.IsNull() && !secModel.FastRoamingEnabled.IsUnknown() {
				v := secModel.FastRoamingEnabled.ValueBool()
				sec.FastRoamingEnabled = &v
			}
			dto.SecurityConfiguration = sec
		}
	}
	if !plan.ClientIsolationEnabled.IsNull() && !plan.ClientIsolationEnabled.IsUnknown() {
		v := plan.ClientIsolationEnabled.ValueBool()
		dto.ClientIsolationEnabled = &v
	}
	if !plan.MulticastToUnicastConversionEnabled.IsNull() && !plan.MulticastToUnicastConversionEnabled.IsUnknown() {
		v := plan.MulticastToUnicastConversionEnabled.ValueBool()
		dto.MulticastToUnicastConversionEnabled = &v
	}
	if !plan.HideName.IsNull() && !plan.HideName.IsUnknown() {
		v := plan.HideName.ValueBool()
		dto.HideName = &v
	}
	if !plan.BroadcastingFrequenciesGHz.IsNull() && !plan.BroadcastingFrequenciesGHz.IsUnknown() {
		var freqs []float64
		diags.Append(plan.BroadcastingFrequenciesGHz.ElementsAs(ctx, &freqs, false)...)
		dto.BroadcastingFrequenciesGHz = freqs
	}
	if !plan.HotspotConfiguration.IsNull() && !plan.HotspotConfiguration.IsUnknown() {
		var hsModel WifiHotspotConfigurationModel
		diags.Append(plan.HotspotConfiguration.As(ctx, &hsModel, basetypes.ObjectAsOptions{})...)
		if !diags.HasError() && !hsModel.Type.IsNull() && !hsModel.Type.IsUnknown() {
			dto.HotspotConfiguration = &client.WifiHotspotConfigurationDto{
				Type: hsModel.Type.ValueString(),
			}
		}
	}
	return dto, diags
}
