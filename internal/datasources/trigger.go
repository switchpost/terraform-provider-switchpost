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

package datasources

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
)

var _ datasource.DataSource = &TriggerDataSource{}

type TriggerDataSource struct {
	client *client.Client
}

type TriggerDataSourceModel struct {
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

func NewTriggerDataSource() datasource.DataSource {
	return &TriggerDataSource{}
}

func (d *TriggerDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_trigger"
}

func (d *TriggerDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a SwitchPost trigger by composite ID (task_id/trigger_id).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Composite ID in format task_id/trigger_id.",
				Required:    true,
			},
			"task_id": schema.StringAttribute{
				Computed: true,
			},
			"type": schema.StringAttribute{
				Computed: true,
			},
			"name": schema.StringAttribute{
				Computed: true,
			},
			"enabled": schema.BoolAttribute{
				Computed: true,
			},
			"default_payload": schema.StringAttribute{
				Computed: true,
			},
			"schedule": schema.StringAttribute{
				Computed: true,
			},
			"timezone": schema.StringAttribute{
				Computed: true,
			},
			"source_task_id": schema.StringAttribute{
				Computed: true,
			},
			"on_status": schema.StringAttribute{
				Computed: true,
			},
			"forward_result": schema.BoolAttribute{
				Computed: true,
			},
		},
	}
}

func (d *TriggerDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", "Expected *client.Client")
		return
	}
	d.client = c
}

func (d *TriggerDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg TriggerDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parts := strings.SplitN(cfg.ID.ValueString(), "/", 2)
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid ID", "Expected format: task_id/trigger_id")
		return
	}

	trigger, err := d.client.GetTrigger(ctx, parts[0], parts[1])
	if err != nil {
		resp.Diagnostics.AddError("Error reading trigger", err.Error())
		return
	}

	cfg.TaskID = types.StringValue(trigger.TaskID)
	cfg.Type = types.StringValue(trigger.Type)
	cfg.Name = types.StringValue(trigger.Name)
	cfg.Enabled = types.BoolValue(trigger.Enabled)

	if trigger.DefaultPayload != nil {
		cfg.DefaultPayload = types.StringValue(*trigger.DefaultPayload)
	} else {
		cfg.DefaultPayload = types.StringNull()
	}
	if trigger.Schedule != nil {
		cfg.Schedule = types.StringValue(*trigger.Schedule)
	} else {
		cfg.Schedule = types.StringNull()
	}
	if trigger.Timezone != nil {
		cfg.Timezone = types.StringValue(*trigger.Timezone)
	} else {
		cfg.Timezone = types.StringNull()
	}
	if trigger.SourceTaskID != nil {
		cfg.SourceTaskID = types.StringValue(*trigger.SourceTaskID)
	} else {
		cfg.SourceTaskID = types.StringNull()
	}
	if trigger.OnStatus != nil {
		cfg.OnStatus = types.StringValue(*trigger.OnStatus)
	} else {
		cfg.OnStatus = types.StringNull()
	}
	if trigger.ForwardResult != nil {
		cfg.ForwardResult = types.BoolValue(*trigger.ForwardResult)
	} else {
		cfg.ForwardResult = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
