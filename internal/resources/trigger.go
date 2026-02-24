// Copyright 2026 SwitchPost Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package resources

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
)

var (
	_ resource.Resource                = &TriggerResource{}
	_ resource.ResourceWithImportState = &TriggerResource{}
)

type TriggerResource struct {
	client *client.Client
}

type TriggerResourceModel struct {
	ID             types.String `tfsdk:"id"`
	TaskID         types.String `tfsdk:"task_id"`
	Type           types.String `tfsdk:"type"`
	Name           types.String `tfsdk:"name"`
	Enabled        types.Bool   `tfsdk:"enabled"`
	DefaultPayload types.String `tfsdk:"default_payload"`
	Schedule       types.String `tfsdk:"schedule"`
	Timezone       types.String `tfsdk:"timezone"`
	SourceTaskID   types.String `tfsdk:"source_task_id"`
	OnStatus       types.String `tfsdk:"on_status"`
	ForwardResult  types.Bool   `tfsdk:"forward_result"`
}

func NewTriggerResource() resource.Resource {
	return &TriggerResource{}
}

func (r *TriggerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_trigger"
}

func (r *TriggerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a SwitchPost trigger.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"task_id": schema.StringAttribute{
				Description: "The task this trigger belongs to.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Description: "Trigger type: HTTP, CRON, EVENT, or QUEUE.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Human-readable trigger name.",
				Required:    true,
			},
			"enabled": schema.BoolAttribute{
				Description: "Whether the trigger is active. Default true.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
			},
			"default_payload": schema.StringAttribute{
				Description: "Default JSON payload for triggered runs.",
				Optional:    true,
			},
			"schedule": schema.StringAttribute{
				Description: "Cron schedule (6-field with seconds). Required for CRON triggers.",
				Optional:    true,
			},
			"timezone": schema.StringAttribute{
				Description: "IANA timezone for CRON schedule. Default UTC.",
				Optional:    true,
			},
			"source_task_id": schema.StringAttribute{
				Description: "Source task ID for EVENT triggers.",
				Optional:    true,
			},
			"on_status": schema.StringAttribute{
				Description: "Status to match for EVENT triggers: COMPLETED, FAILED, CANCELLED, or ANY.",
				Optional:    true,
			},
			"forward_result": schema.BoolAttribute{
				Description: "Whether to forward source task result as payload. EVENT triggers only.",
				Optional:    true,
			},
		},
	}
}

func (r *TriggerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", "Expected *client.Client")
		return
	}
	r.client = c
}

func (r *TriggerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	trigger := modelToTrigger(plan)
	created, err := r.client.CreateTrigger(ctx, plan.TaskID.ValueString(), trigger)
	if err != nil {
		resp.Diagnostics.AddError("Error creating trigger", err.Error())
		return
	}

	triggerToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TriggerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	trigger, err := r.client.GetTrigger(ctx, state.TaskID.ValueString(), state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading trigger", err.Error())
		return
	}

	triggerToModel(trigger, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TriggerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	trigger := modelToTrigger(plan)
	updated, err := r.client.UpdateTrigger(ctx, state.TaskID.ValueString(), state.ID.ValueString(), trigger)
	if err != nil {
		resp.Diagnostics.AddError("Error updating trigger", err.Error())
		return
	}

	triggerToModel(updated, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TriggerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteTrigger(ctx, state.TaskID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting trigger", err.Error())
	}
}

func (r *TriggerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", "Expected format: task_id/trigger_id")
		return
	}

	trigger, err := r.client.GetTrigger(ctx, parts[0], parts[1])
	if err != nil {
		resp.Diagnostics.AddError("Error importing trigger", err.Error())
		return
	}

	var model TriggerResourceModel
	model.TaskID = types.StringValue(parts[0])
	triggerToModel(trigger, &model)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func modelToTrigger(m TriggerResourceModel) *client.Trigger {
	t := &client.Trigger{
		Type:    m.Type.ValueString(),
		Name:    m.Name.ValueString(),
		Enabled: m.Enabled.ValueBool(),
	}
	if !m.DefaultPayload.IsNull() {
		v := m.DefaultPayload.ValueString()
		t.DefaultPayload = &v
	}
	if !m.Schedule.IsNull() {
		v := m.Schedule.ValueString()
		t.Schedule = &v
	}
	if !m.Timezone.IsNull() {
		v := m.Timezone.ValueString()
		t.Timezone = &v
	}
	if !m.SourceTaskID.IsNull() {
		v := m.SourceTaskID.ValueString()
		t.SourceTaskID = &v
	}
	if !m.OnStatus.IsNull() {
		v := m.OnStatus.ValueString()
		t.OnStatus = &v
	}
	if !m.ForwardResult.IsNull() {
		v := m.ForwardResult.ValueBool()
		t.ForwardResult = &v
	}
	return t
}

func triggerToModel(t *client.Trigger, m *TriggerResourceModel) {
	m.ID = types.StringValue(t.ID)
	m.TaskID = types.StringValue(t.TaskID)
	m.Type = types.StringValue(t.Type)
	m.Name = types.StringValue(t.Name)
	m.Enabled = types.BoolValue(t.Enabled)

	if t.DefaultPayload != nil {
		m.DefaultPayload = types.StringValue(*t.DefaultPayload)
	} else {
		m.DefaultPayload = types.StringNull()
	}
	if t.Schedule != nil {
		m.Schedule = types.StringValue(*t.Schedule)
	} else {
		m.Schedule = types.StringNull()
	}
	if t.Timezone != nil {
		m.Timezone = types.StringValue(*t.Timezone)
	} else {
		m.Timezone = types.StringNull()
	}
	if t.SourceTaskID != nil {
		m.SourceTaskID = types.StringValue(*t.SourceTaskID)
	} else {
		m.SourceTaskID = types.StringNull()
	}
	if t.OnStatus != nil {
		m.OnStatus = types.StringValue(*t.OnStatus)
	} else {
		m.OnStatus = types.StringNull()
	}
	if t.ForwardResult != nil {
		m.ForwardResult = types.BoolValue(*t.ForwardResult)
	} else {
		m.ForwardResult = types.BoolNull()
	}
}
