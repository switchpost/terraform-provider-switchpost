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

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
)

var _ datasource.DataSource = &TaskDataSource{}

type TaskDataSource struct {
	client *client.Client
}

type TaskDataSourceModel struct {
	ID                    types.String  `tfsdk:"id"`
	Name                  types.String  `tfsdk:"name"`
	EndpointURL           types.String  `tfsdk:"endpoint_url"`
	TimeoutMs             types.Int64   `tfsdk:"timeout_ms"`
	MaxAttempts           types.Int64   `tfsdk:"max_attempts"`
	InitialDelayMs        types.Int64   `tfsdk:"initial_delay_ms"`
	Multiplier            types.Float64 `tfsdk:"multiplier"`
	MaxDelayMs            types.Int64   `tfsdk:"max_delay_ms"`
	StoreResponse         types.Bool    `tfsdk:"store_response"`
	ResultTTLSeconds      types.Int64   `tfsdk:"result_ttl_seconds"`
	MaxConcurrency        types.Int64   `tfsdk:"max_concurrency"`
	RateLimitMaxPerSecond types.Int64   `tfsdk:"rate_limit_max_per_second"`
}

func NewTaskDataSource() datasource.DataSource {
	return &TaskDataSource{}
}

func (d *TaskDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_task"
}

func (d *TaskDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a SwitchPost task by ID.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The task ID.",
				Required:    true,
			},
			"name": schema.StringAttribute{
				Computed: true,
			},
			"endpoint_url": schema.StringAttribute{
				Computed: true,
			},
			"timeout_ms": schema.Int64Attribute{
				Computed: true,
			},
			"max_attempts": schema.Int64Attribute{
				Computed: true,
			},
			"initial_delay_ms": schema.Int64Attribute{
				Computed: true,
			},
			"multiplier": schema.Float64Attribute{
				Computed: true,
			},
			"max_delay_ms": schema.Int64Attribute{
				Computed: true,
			},
			"store_response": schema.BoolAttribute{
				Computed: true,
			},
			"result_ttl_seconds": schema.Int64Attribute{
				Computed: true,
			},
			"max_concurrency": schema.Int64Attribute{
				Computed: true,
			},
			"rate_limit_max_per_second": schema.Int64Attribute{
				Computed: true,
			},
		},
	}
}

func (d *TaskDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *TaskDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg TaskDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	task, err := d.client.GetTask(ctx, cfg.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading task", err.Error())
		return
	}

	cfg.Name = types.StringValue(task.Name)
	cfg.EndpointURL = types.StringValue(task.EndpointURL)
	cfg.TimeoutMs = types.Int64Value(task.TimeoutMs)
	cfg.StoreResponse = types.BoolValue(task.StoreResponse)

	if task.RetryPolicy != nil {
		cfg.MaxAttempts = types.Int64Value(int64(task.RetryPolicy.MaxAttempts))
		cfg.InitialDelayMs = types.Int64Value(int64(task.RetryPolicy.InitialDelayMs))
		cfg.Multiplier = types.Float64Value(task.RetryPolicy.Multiplier)
		cfg.MaxDelayMs = types.Int64Value(int64(task.RetryPolicy.MaxDelayMs))
	}

	if task.ResultTTLSeconds != nil {
		cfg.ResultTTLSeconds = types.Int64Value(*task.ResultTTLSeconds)
	} else {
		cfg.ResultTTLSeconds = types.Int64Null()
	}
	if task.MaxConcurrency != nil {
		cfg.MaxConcurrency = types.Int64Value(*task.MaxConcurrency)
	} else {
		cfg.MaxConcurrency = types.Int64Null()
	}
	if task.RateLimit != nil {
		cfg.RateLimitMaxPerSecond = types.Int64Value(int64(task.RateLimit.MaxPerSecond))
	} else {
		cfg.RateLimitMaxPerSecond = types.Int64Null()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
