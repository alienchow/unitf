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
)

var (
	_ resource.Resource                 = &TrafficMatchingListResource{}
	_ resource.ResourceWithConfigure    = &TrafficMatchingListResource{}
	_ resource.ResourceWithImportState  = &TrafficMatchingListResource{}
	_ resource.ResourceWithUpgradeState = &TrafficMatchingListResource{}
)

type TrafficMatchingListResource struct {
	client client.NetworkClient
}

type TrafficMatchingListItemModel struct {
	Type  types.String `tfsdk:"type"`
	Value types.String `tfsdk:"value"`
	Start types.String `tfsdk:"start"`
	Stop  types.String `tfsdk:"stop"`
}

var trafficMatchingListItemAttrTypes = map[string]attr.Type{
	"type":  types.StringType,
	"value": types.StringType,
	"start": types.StringType,
	"stop":  types.StringType,
}

type TrafficMatchingListResourceModel struct {
	ID        types.String `tfsdk:"id"`
	SiteID    types.String `tfsdk:"site_id"`
	Name      types.String `tfsdk:"name"`
	Type      types.String `tfsdk:"type"`
	Items     types.List   `tfsdk:"items"`
	Addresses types.List   `tfsdk:"addresses"`
	Ports     types.List   `tfsdk:"ports"`
}

func NewTrafficMatchingListResource() resource.Resource {
	return &TrafficMatchingListResource{}
}

func (r *TrafficMatchingListResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_traffic_matching_list"
}

func (r *TrafficMatchingListResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:     1,
		Description: "Manages a UniFi Traffic Matching List (UniFi OS 6.0.19+ Integration API v1).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique List UUID.",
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
				Description: "Name of the list.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "List type: IPV4_ADDRESSES, IPV6_ADDRESSES, PORTS (or legacy IPV4, IPV6, PORT).",
				Validators: []validator.String{
					stringvalidator.OneOf("IPV4", "IPV6", "PORT", "IPV4_ADDRESSES", "IPV6_ADDRESSES", "PORTS"),
				},
			},
			"items": schema.ListNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Typed items in the traffic matching list (IP_ADDRESS, SUBNET, IP_ADDRESS_RANGE, PORT_NUMBER, PORT_NUMBER_RANGE).",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Required:    true,
							Description: "Item type (e.g. IP_ADDRESS, SUBNET, IP_ADDRESS_RANGE, PORT_NUMBER, PORT_NUMBER_RANGE).",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Computed:    true,
							Description: "Item value (IP address, CIDR subnet, or port number as string).",
						},
						"start": schema.StringAttribute{
							Optional:    true,
							Description: "Range start (for range item types).",
						},
						"stop": schema.StringAttribute{
							Optional:    true,
							Description: "Range stop (for range item types).",
						},
					},
				},
			},
			"addresses": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "Convenience list of IP addresses/CIDRs (synced with items for IP lists).",
			},
			"ports": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "Convenience list of ports (synced with items for port lists).",
			},
		},
	}
}

func (r *TrafficMatchingListResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				var raw struct {
					ID        string   `json:"id"`
					SiteID    string   `json:"site_id"`
					Name      string   `json:"name"`
					Type      string   `json:"type"`
					Addresses []string `json:"addresses"`
					Ports     []string `json:"ports"`
				}
				if req.RawState != nil && len(req.RawState.JSON) > 0 {
					if err := json.Unmarshal(req.RawState.JSON, &raw); err != nil {
						resp.Diagnostics.AddError("Error Upgrading Traffic Matching List State", err.Error())
						return
					}
				}
				if raw.Addresses == nil {
					raw.Addresses = []string{}
				}
				if raw.Ports == nil {
					raw.Ports = []string{}
				}
				addrs, d1 := types.ListValueFrom(ctx, types.StringType, raw.Addresses)
				resp.Diagnostics.Append(d1...)
				ports, d2 := types.ListValueFrom(ctx, types.StringType, raw.Ports)
				resp.Diagnostics.Append(d2...)
				items := types.ListNull(types.ObjectType{AttrTypes: trafficMatchingListItemAttrTypes})

				upgraded := TrafficMatchingListResourceModel{
					ID:        types.StringValue(raw.ID),
					SiteID:    types.StringValue(raw.SiteID),
					Name:      types.StringValue(raw.Name),
					Type:      types.StringValue(raw.Type),
					Items:     items,
					Addresses: addrs,
					Ports:     ports,
				}
				resp.Diagnostics.Append(resp.State.Set(ctx, &upgraded)...)
			},
		},
	}
}

func (r *TrafficMatchingListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *TrafficMatchingListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TrafficMatchingListResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto, diags := r.modelToDto(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.CreateTrafficMatchingList(ctx, plan.SiteID.ValueString(), dto)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating UniFi Traffic Matching List", err.Error())
		return
	}

	state, diags := r.dtoToModel(ctx, plan.SiteID.ValueString(), res.ID, res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TrafficMatchingListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TrafficMatchingListResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.GetTrafficMatchingList(ctx, state.SiteID.ValueString(), state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading UniFi Traffic Matching List", err.Error())
		return
	}

	newState, diags := r.dtoToModel(ctx, state.SiteID.ValueString(), state.ID.ValueString(), res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *TrafficMatchingListResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TrafficMatchingListResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto, diags := r.modelToDto(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.UpdateTrafficMatchingList(ctx, plan.SiteID.ValueString(), plan.ID.ValueString(), dto)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating UniFi Traffic Matching List", err.Error())
		return
	}

	state, diags := r.dtoToModel(ctx, plan.SiteID.ValueString(), res.ID, res)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TrafficMatchingListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TrafficMatchingListResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteTrafficMatchingList(ctx, state.SiteID.ValueString(), state.ID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting UniFi Traffic Matching List", err.Error())
		return
	}
}

func (r *TrafficMatchingListResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import Identifier", fmt.Sprintf("Expected 'site_id/list_id', got %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("site_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func isPortListType(listType string) bool {
	return listType == "PORTS" || listType == "PORT"
}

func (r *TrafficMatchingListResource) dtoToModel(ctx context.Context, siteID string, id string, res *client.TrafficMatchingListDto) (TrafficMatchingListResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	state := TrafficMatchingListResourceModel{
		ID:     types.StringValue(id),
		SiteID: types.StringValue(siteID),
		Name:   types.StringValue(res.Name),
		Type:   types.StringValue(res.Type),
	}

	addrs := make([]string, 0)
	ports := make([]string, 0)
	items := make([]TrafficMatchingListItemModel, 0)

	if len(res.Items) > 0 {
		for _, it := range res.Items {
			m := TrafficMatchingListItemModel{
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
			items = append(items, m)

			entryVal := it.Value
			if entryVal == "" && it.Start != "" && it.Stop != "" {
				entryVal = it.Start + "-" + it.Stop
			}
			if entryVal != "" {
				if isPortListType(res.Type) {
					ports = append(ports, entryVal)
				} else {
					addrs = append(addrs, entryVal)
				}
			}
		}
	} else {
		for _, a := range res.Addresses {
			addrs = append(addrs, a)
			itemType := "IP_ADDRESS"
			if strings.Contains(a, "/") {
				itemType = "SUBNET"
			}
			items = append(items, TrafficMatchingListItemModel{
				Type:  types.StringValue(itemType),
				Value: types.StringValue(a),
				Start: types.StringNull(),
				Stop:  types.StringNull(),
			})
		}
		for _, p := range res.Ports {
			ports = append(ports, p)
			items = append(items, TrafficMatchingListItemModel{
				Type:  types.StringValue("PORT_NUMBER"),
				Value: types.StringValue(p),
				Start: types.StringNull(),
				Stop:  types.StringNull(),
			})
		}
	}

	itemList, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: trafficMatchingListItemAttrTypes}, items)
	diags.Append(d...)
	addrList, d := types.ListValueFrom(ctx, types.StringType, addrs)
	diags.Append(d...)
	portList, d := types.ListValueFrom(ctx, types.StringType, ports)
	diags.Append(d...)

	state.Items = itemList
	state.Addresses = addrList
	state.Ports = portList
	return state, diags
}

func (r *TrafficMatchingListResource) modelToDto(ctx context.Context, plan TrafficMatchingListResourceModel) (*client.TrafficMatchingListDto, diag.Diagnostics) {
	var diags diag.Diagnostics
	dto := &client.TrafficMatchingListDto{}

	if !plan.Name.IsNull() && !plan.Name.IsUnknown() {
		dto.Name = plan.Name.ValueString()
	}
	if !plan.Type.IsNull() && !plan.Type.IsUnknown() {
		dto.Type = plan.Type.ValueString()
	}

	if !plan.Items.IsNull() && !plan.Items.IsUnknown() {
		var items []TrafficMatchingListItemModel
		diags.Append(plan.Items.ElementsAs(ctx, &items, false)...)
		if diags.HasError() {
			return nil, diags
		}
		if len(items) > 0 {
			dto.Items = make([]client.TrafficMatchingListItemDto, 0, len(items))
			for _, it := range items {
				itemDto := client.TrafficMatchingListItemDto{
					Type: it.Type.ValueString(),
				}
				if !it.Value.IsNull() && !it.Value.IsUnknown() {
					itemDto.Value = it.Value.ValueString()
				}
				if !it.Start.IsNull() && !it.Start.IsUnknown() {
					itemDto.Start = it.Start.ValueString()
				}
				if !it.Stop.IsNull() && !it.Stop.IsUnknown() {
					itemDto.Stop = it.Stop.ValueString()
				}
				dto.Items = append(dto.Items, itemDto)
			}
			return dto, diags
		}
	}

	if !plan.Addresses.IsNull() && !plan.Addresses.IsUnknown() {
		var addrs []string
		diags.Append(plan.Addresses.ElementsAs(ctx, &addrs, false)...)
		for _, val := range addrs {
			itemType := "IP_ADDRESS"
			if strings.Contains(val, "/") {
				itemType = "SUBNET"
			}
			dto.Items = append(dto.Items, client.TrafficMatchingListItemDto{
				Type:  itemType,
				Value: val,
			})
		}
	}
	if !plan.Ports.IsNull() && !plan.Ports.IsUnknown() {
		var ports []string
		diags.Append(plan.Ports.ElementsAs(ctx, &ports, false)...)
		for _, val := range ports {
			dto.Items = append(dto.Items, client.TrafficMatchingListItemDto{
				Type:  "PORT_NUMBER",
				Value: val,
			})
		}
	}

	return dto, diags
}
