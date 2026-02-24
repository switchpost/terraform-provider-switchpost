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

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/switchpost/terraform-provider-switchpost/internal/client"
)

var (
	_ resource.Resource                = &TaskResource{}
	_ resource.ResourceWithImportState = &TaskResource{}
)

type TaskResource struct {
	client *client.Client
}

type TaskResourceModel struct {
	ID                    types.String `tfsdk:"id"`
	Name                  types.String `tfsdk:"name"`
	EndpointURL           types.String `tfsdk:"endpoint_url"`
	TimeoutMs             types.Int64  `tfsdk:"timeout_ms"`
	MaxAttempts           types.Int64  `tfsdk:"max_attempts"`
	InitialDelayMs        types.Int64  `tfsdk:"initial_delay_ms"`
	Multiplier            types.Float64 `tfsdk:"multiplier"`
	MaxDelayMs            types.Int64  `tfsdk:"max_delay_ms"`
	SuccessCodes          types.List   `tfsdk:"success_codes"`
	PermanentFailureCodes types.List   `tfsdk:"permanent_failure_codes"`
	StoreResponse         types.Bool   `tfsdk:"store_response"`
	ResultTTLSeconds      types.Int64  `tfsdk:"result_ttl_seconds"`
	MaxConcurrency        types.Int64  `tfsdk:"max_concurrency"`
	RateLimitMaxPerSecond types.Int64  `tfsdk:"rate_limit_max_per_second"`
}

func NewTaskResource() resource.Resource {
	return &TaskResource{}
}

func (r *TaskResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_task"
}

func (r *TaskResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a SwitchPost task.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The task ID.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Unique task name within the tenant. Must match [a-z0-9-_], max 100 chars.",
				Required:    true,
			},
			"endpoint_url": schema.StringAttribute{
				Description: "HTTPS URL to POST task payloads to. Max 2048 chars.",
				Required:    true,
			},
			"timeout_ms": schema.Int64Attribute{
				Description: "HTTP request timeout in milliseconds (1–30000000). Default 30000.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(30000),
			},
			"max_attempts": schema.Int64Attribute{
				Description: "Maximum retry attempts (1–20). Default 3.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(3),
			},
			"initial_delay_ms": schema.Int64Attribute{
				Description: "Initial retry delay in milliseconds. Default 1000.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(1000),
			},
			"multiplier": schema.Float64Attribute{
				Description: "Backoff multiplier (1.0–10.0). Default 2.0.",
				Optional:    true,
				Computed:    true,
			},
			"max_delay_ms": schema.Int64Attribute{
				Description: "Maximum retry delay in milliseconds. Default 60000.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(60000),
			},
			"success_codes": schema.ListAttribute{
				Description: "HTTP status codes indicating success. Default [200,201,202,203,204].",
				Optional:    true,
				Computed:    true,
				ElementType: types.Int64Type,
			},
			"permanent_failure_codes": schema.ListAttribute{
				Description: "HTTP status codes indicating permanent failure. Default [400,401,403,404,422].",
				Optional:    true,
				Computed:    true,
				ElementType: types.Int64Type,
			},
			"store_response": schema.BoolAttribute{
				Description: "Whether to store response bodies. Default true.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
			},
			"result_ttl_seconds": schema.Int64Attribute{
				Description: "TTL for stored results in seconds. Null means no expiry.",
				Optional:    true,
			},
			"max_concurrency": schema.Int64Attribute{
				Description: "Maximum concurrent in-progress attempts (1–10000). Null means unlimited.",
				Optional:    true,
			},
			"rate_limit_max_per_second": schema.Int64Attribute{
				Description: "Maximum attempts per second (1–10000). Null means unlimited.",
				Optional:    true,
			},
		},
	}
}

func (r *TaskResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *TaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	task := r.modelToAPI(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateTask(ctx, task)
	if err != nil {
		resp.Diagnostics.AddError("Error creating task", err.Error())
		return
	}

	r.apiToModel(ctx, created, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	task, err := r.client.GetTask(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading task", err.Error())
		return
	}

	r.apiToModel(ctx, task, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state TaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	task := r.modelToAPI(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateTask(ctx, state.ID.ValueString(), task)
	if err != nil {
		resp.Diagnostics.AddError("Error updating task", err.Error())
		return
	}

	r.apiToModel(ctx, updated, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TaskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteTask(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting task", err.Error())
	}
}

func (r *TaskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	task, err := r.client.GetTask(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error importing task", err.Error())
		return
	}

	var model TaskResourceModel
	r.apiToModel(ctx, task, &model, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *TaskResource) modelToAPI(_ context.Context, m TaskResourceModel, _ interface{}) *client.Task {
	task := &client.Task{
		Name:          m.Name.ValueString(),
		EndpointURL:   m.EndpointURL.ValueString(),
		TimeoutMs:     m.TimeoutMs.ValueInt64(),
		StoreResponse: m.StoreResponse.ValueBool(),
		RetryPolicy: &client.RetryPolicy{
			MaxAttempts:    int(m.MaxAttempts.ValueInt64()),
			InitialDelayMs: int(m.InitialDelayMs.ValueInt64()),
			Multiplier:     m.Multiplier.ValueFloat64(),
			MaxDelayMs:     int(m.MaxDelayMs.ValueInt64()),
		},
	}

	if !m.ResultTTLSeconds.IsNull() {
		v := m.ResultTTLSeconds.ValueInt64()
		task.ResultTTLSeconds = &v
	}
	if !m.MaxConcurrency.IsNull() {
		v := m.MaxConcurrency.ValueInt64()
		task.MaxConcurrency = &v
	}
	if !m.RateLimitMaxPerSecond.IsNull() {
		task.RateLimit = &client.RateLimit{MaxPerSecond: int(m.RateLimitMaxPerSecond.ValueInt64())}
	}

	return task
}

func (r *TaskResource) apiToModel(_ context.Context, t *client.Task, m *TaskResourceModel, _ interface{}) {
	m.ID = types.StringValue(t.ID)
	m.Name = types.StringValue(t.Name)
	m.EndpointURL = types.StringValue(t.EndpointURL)
	m.TimeoutMs = types.Int64Value(t.TimeoutMs)
	m.StoreResponse = types.BoolValue(t.StoreResponse)

	if t.RetryPolicy != nil {
		m.MaxAttempts = types.Int64Value(int64(t.RetryPolicy.MaxAttempts))
		m.InitialDelayMs = types.Int64Value(int64(t.RetryPolicy.InitialDelayMs))
		m.Multiplier = types.Float64Value(t.RetryPolicy.Multiplier)
		m.MaxDelayMs = types.Int64Value(int64(t.RetryPolicy.MaxDelayMs))
	}

	if t.ResultTTLSeconds != nil {
		m.ResultTTLSeconds = types.Int64Value(*t.ResultTTLSeconds)
	} else {
		m.ResultTTLSeconds = types.Int64Null()
	}

	if t.MaxConcurrency != nil {
		m.MaxConcurrency = types.Int64Value(*t.MaxConcurrency)
	} else {
		m.MaxConcurrency = types.Int64Null()
	}

	if t.RateLimit != nil {
		m.RateLimitMaxPerSecond = types.Int64Value(int64(t.RateLimit.MaxPerSecond))
	} else {
		m.RateLimitMaxPerSecond = types.Int64Null()
	}

}
