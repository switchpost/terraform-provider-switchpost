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

// Package client provides an HTTP client for the SwitchPost REST API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client communicates with the SwitchPost API.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// New creates a new SwitchPost API client.
func New(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// APIError represents an error response from the SwitchPost API.
type APIError struct {
	StatusCode int
	Code       string `json:"code"`
	Message    string `json:"error"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("switchpost api: %d %s: %s", e.StatusCode, e.Code, e.Message)
}

func (c *Client) do(ctx context.Context, method, path string, body interface{}, result interface{}) error {
	u, err := url.JoinPath(c.baseURL, path)
	if err != nil {
		return fmt.Errorf("build url: %w", err)
	}

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "ApiKey "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		if err := json.NewDecoder(resp.Body).Decode(apiErr); err != nil {
			apiErr.Message = resp.Status
		}
		return apiErr
	}

	if result != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}

	return nil
}

// ── Task ───────────────────────────────────────────────────────────────────

// Task represents a SwitchPost task.
type Task struct {
	ID                    string       `json:"id"`
	Name                  string       `json:"name"`
	EndpointURL           string       `json:"endpoint_url"`
	TimeoutMs             int64        `json:"timeout_ms"`
	RetryPolicy           *RetryPolicy `json:"retry_policy,omitempty"`
	SuccessCodes          []int        `json:"success_codes,omitempty"`
	PermanentFailureCodes []int        `json:"permanent_failure_codes,omitempty"`
	StoreResponse         bool         `json:"store_response"`
	ResultTTLSeconds      *int64       `json:"result_ttl_seconds,omitempty"`
	MaxConcurrency        *int64       `json:"max_concurrency,omitempty"`
	RateLimit             *RateLimit   `json:"rate_limit,omitempty"`
}

type RetryPolicy struct {
	MaxAttempts    int     `json:"max_attempts"`
	InitialDelayMs int    `json:"initial_delay_ms"`
	Multiplier     float64 `json:"multiplier"`
	MaxDelayMs     int     `json:"max_delay_ms"`
}

type RateLimit struct {
	MaxPerSecond int `json:"max_per_second"`
}

func (c *Client) CreateTask(ctx context.Context, task *Task) (*Task, error) {
	var result Task
	if err := c.do(ctx, http.MethodPost, "/tasks", task, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetTask(ctx context.Context, id string) (*Task, error) {
	var result Task
	if err := c.do(ctx, http.MethodGet, "/tasks/"+id, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateTask(ctx context.Context, id string, task *Task) (*Task, error) {
	var result Task
	if err := c.do(ctx, http.MethodPatch, "/tasks/"+id, task, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteTask(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/tasks/"+id, nil, nil)
}

// ── Trigger ────────────────────────────────────────────────────────────────

type Trigger struct {
	ID             string  `json:"id"`
	TaskID         string  `json:"task_id"`
	Type           string  `json:"type"`
	Name           string  `json:"name"`
	Enabled        bool    `json:"enabled"`
	DefaultPayload *string `json:"default_payload,omitempty"`
	Schedule       *string `json:"schedule,omitempty"`
	Timezone       *string `json:"timezone,omitempty"`
	SourceTaskID   *string `json:"source_task_id,omitempty"`
	OnStatus       *string `json:"on_status,omitempty"`
	ForwardResult  *bool   `json:"forward_result,omitempty"`
}

func (c *Client) CreateTrigger(ctx context.Context, taskID string, trigger *Trigger) (*Trigger, error) {
	var result Trigger
	if err := c.do(ctx, http.MethodPost, "/tasks/"+taskID+"/triggers", trigger, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetTrigger(ctx context.Context, taskID, triggerID string) (*Trigger, error) {
	var result Trigger
	if err := c.do(ctx, http.MethodGet, "/tasks/"+taskID+"/triggers/"+triggerID, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateTrigger(ctx context.Context, taskID, triggerID string, trigger *Trigger) (*Trigger, error) {
	var result Trigger
	if err := c.do(ctx, http.MethodPatch, "/tasks/"+taskID+"/triggers/"+triggerID, trigger, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteTrigger(ctx context.Context, taskID, triggerID string) error {
	return c.do(ctx, http.MethodDelete, "/tasks/"+taskID+"/triggers/"+triggerID, nil, nil)
}

// ── Principal ──────────────────────────────────────────────────────────────

type Principal struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Name      string  `json:"name"`
	Email     *string `json:"email,omitempty"`
	KeyPrefix *string `json:"key_prefix,omitempty"`
	ExpiresAt *string `json:"expires_at,omitempty"`
	APIKey    *string `json:"api_key,omitempty"` // only on create
}

func (c *Client) CreatePrincipal(ctx context.Context, principal *Principal) (*Principal, error) {
	var result Principal
	if err := c.do(ctx, http.MethodPost, "/principals", principal, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetPrincipal(ctx context.Context, id string) (*Principal, error) {
	var result Principal
	if err := c.do(ctx, http.MethodGet, "/principals/"+id, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeletePrincipal(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/principals/"+id, nil, nil)
}

// ── Policy Bindings ────────────────────────────────────────────────────────

type PolicyBinding struct {
	ID           string `json:"id"`
	PrincipalID  string `json:"principal_id"`
	Role         string `json:"role"`
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
}

type PolicyBindingList struct {
	Items []PolicyBinding `json:"items"`
	Total int             `json:"total"`
}

func (c *Client) CreateBinding(ctx context.Context, principalID string, binding *PolicyBinding) (*PolicyBinding, error) {
	var result PolicyBinding
	if err := c.do(ctx, http.MethodPost, "/principals/"+principalID+"/bindings", binding, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListBindings(ctx context.Context, principalID string) (*PolicyBindingList, error) {
	var result PolicyBindingList
	if err := c.do(ctx, http.MethodGet, "/principals/"+principalID+"/bindings", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListBindingsForResource(ctx context.Context, resourceType, resourceID string) (*PolicyBindingList, error) {
	// The API doesn't have a direct endpoint for this, but we can filter server-side
	// For now, we return an empty list — the iam_binding resource will manage this
	return &PolicyBindingList{}, nil
}

func (c *Client) DeleteBinding(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/bindings/"+id, nil, nil)
}

// ── Settings ───────────────────────────────────────────────────────────────

type TenantSettings struct {
	DefaultMaxAttempts      int      `json:"default_max_attempts"`
	DefaultInitialDelayMs   int      `json:"default_initial_delay_ms"`
	DefaultResultTTLSeconds *int     `json:"default_result_ttl_seconds,omitempty"`
	WebhookAllowedDomains   []string `json:"webhook_allowed_domains"`
	OAuthAutoProvisioning   bool     `json:"oauth_auto_provisioning"`
	APIRateLimitPerMinute   int      `json:"api_rate_limit_per_minute"`
	APIRateLimitBurstSize   int      `json:"api_rate_limit_burst_size"`
	MaxBatchSize            int      `json:"max_batch_size"`
	DefaultPriority         int      `json:"default_priority"`
}

func (c *Client) GetSettings(ctx context.Context) (*TenantSettings, error) {
	var result TenantSettings
	if err := c.do(ctx, http.MethodGet, "/settings", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateSettings(ctx context.Context, settings *TenantSettings) (*TenantSettings, error) {
	var result TenantSettings
	if err := c.do(ctx, http.MethodPut, "/settings", settings, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ── Tenant (Admin) ─────────────────────────────────────────────────────────

type Tenant struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}

type CreateTenantResponse struct {
	Tenant       Tenant `json:"tenant"`
	BootstrapKey string `json:"bootstrap_api_key"`
}

type TenantList struct {
	Items []Tenant `json:"items"`
	Total int      `json:"total"`
}

func (c *Client) CreateTenant(ctx context.Context, name, displayName string) (*CreateTenantResponse, error) {
	var result CreateTenantResponse
	body := map[string]string{"name": name, "display_name": displayName}
	if err := c.do(ctx, http.MethodPost, "/admin/tenants", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetTenant(ctx context.Context, id string) (*Tenant, error) {
	var result Tenant
	if err := c.do(ctx, http.MethodGet, "/admin/tenants/"+id, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateTenant(ctx context.Context, id string, tenant *Tenant) (*Tenant, error) {
	var result Tenant
	if err := c.do(ctx, http.MethodPatch, "/admin/tenants/"+id, tenant, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteTenant(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/admin/tenants/"+id, nil, nil)
}

func (c *Client) ListTenants(ctx context.Context) (*TenantList, error) {
	var result TenantList
	if err := c.do(ctx, http.MethodGet, "/admin/tenants", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// IsNotFound checks if the error is a 404.
func IsNotFound(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == http.StatusNotFound
	}
	return false
}
