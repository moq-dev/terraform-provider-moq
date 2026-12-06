package provider

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/moq-dev/terraform-provider-moq/internal/client"
)

var (
	_ resource.ResourceWithConfigure   = &webhookResource{}
	_ resource.ResourceWithImportState = &webhookResource{}
)

type webhookResource struct {
	client *client.Client
}

type webhookModel struct {
	ProjectID types.String `tfsdk:"project_id"`
	ID        types.String `tfsdk:"id"`
	URL       types.String `tfsdk:"url"`
	Events    types.Set    `tfsdk:"events"`
	Prefix    types.String `tfsdk:"prefix"`
	Format    types.String `tfsdk:"format"`
	Enabled   types.Bool   `tfsdk:"enabled"`
	Secret    types.String `tfsdk:"secret"`
}

func newWebhookResource() resource.Resource {
	return &webhookResource{}
}

func (r *webhookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook"
}

func (r *webhookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "An endpoint that receives a project's events: signed JSON callbacks, or Slack and Discord messages. " +
			"See [webhooks](https://doc.moq.pro/webhooks) for the events, payloads, signature, and retries. A project holds up to 10 endpoints.\n\n" +
			"Managing an endpoint needs a token with `media:write`; creating one or changing its `url` also needs `keys:write`.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.StringAttribute{
				MarkdownDescription: "The project's immutable ID.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Webhook endpoint ID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "Where deliveries go: an HTTPS URL on a public host, with no IP literal or user:password. " +
					"A `slack` or `discord` endpoint takes that platform's incoming-webhook URL. Sensitive, since a URL can carry a credential. " +
					"A token without `keys:write` reads back only the origin, so the configured URL is kept, as after an import by such a token.",
				Required:   true,
				Sensitive:  true,
				Validators: []validator.String{stringvalidator.LengthBetween(1, 2000)},
			},
			"events": schema.SetAttribute{
				MarkdownDescription: "Event types to deliver, such as `broadcast.started` or `recording.ready`. " +
					"`billing.*` events also need the project's owner and a token with `billing:read` reaching every project.",
				ElementType: types.StringType,
				Required:    true,
				Validators:  []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"prefix": schema.StringAttribute{
				MarkdownDescription: "Broadcast path prefix, relative to the project: media events for that path and everything beneath it. " +
					"Defaults to `\"\"`, every path. Null for an endpoint saved with a legacy pattern no prefix names, which receives no media events until one is set.",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString(""),
				Validators: []validator.String{stringvalidator.LengthAtMost(500)},
			},
			"format": schema.StringAttribute{
				MarkdownDescription: "`json` signs each delivery with `secret`; `slack` and `discord` post an unsigned message to that platform. " +
					"Fixed at creation: changing it replaces the endpoint.",
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString("json"),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.OneOf("json", "slack", "discord")},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the endpoint receives deliveries. Repeated failures disable it; while this is `true`, the next apply re-enables it.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"secret": schema.StringAttribute{
				MarkdownDescription: "The `whsec_...` key that signs `json` deliveries. Returned only at creation, so an imported endpoint leaves this null. " +
					"It never changes; to rotate it, create a replacement endpoint as [webhooks](https://doc.moq.pro/webhooks) describes.",
				Computed:      true,
				Sensitive:     true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *webhookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFrom(req.ProviderData, &resp.Diagnostics)
}

func (r *webhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan webhookModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := map[string]any{
		"url":    plan.URL.ValueString(),
		"events": setStrings(ctx, plan.Events, &resp.Diagnostics),
		"prefix": plan.Prefix.ValueString(),
		"format": plan.Format.ValueString(),
	}
	if resp.Diagnostics.HasError() {
		return
	}
	var hook client.Webhook
	err := r.client.Do(ctx, client.Request{
		Method: http.MethodPost, Path: projectPath(plan.ProjectID.ValueString(), "webhooks"), Body: body,
		IdempotencyKey: client.NewIdempotencyKey(), Out: &hook,
	})
	if err != nil {
		resp.Diagnostics.AddError("Creating webhook", err.Error())
		return
	}
	enabled := plan.Enabled.ValueBool()
	plan.Secret = types.StringValue(hook.Secret)
	webhookState(&plan, &hook)
	// Every endpoint is created enabled.
	if !enabled {
		r.patch(ctx, &plan, map[string]any{"enabled": false}, "Disabling webhook", resp.Diagnostics.AddError)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state webhookModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var hook client.Webhook
	err := r.client.Do(ctx, client.Request{
		Method: http.MethodGet, Path: projectPath(state.ProjectID.ValueString(), "webhooks", state.ID.ValueString()), Out: &hook,
	})
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Reading webhook", err.Error())
		return
	}
	webhookState(&state, &hook)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *webhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state webhookModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Only changed fields are sent: setting url needs keys:write, which a token
	// managing only events or enabled may lack.
	patch := map[string]any{}
	// A state URL that is the configured URL's origin is a withheld read, as after
	// an import by a token without keys:write: there is nothing to write.
	if !plan.URL.Equal(state.URL) && !withheld(plan.URL, state.URL.ValueString()) {
		patch["url"] = plan.URL.ValueString()
	}
	if !plan.Events.Equal(state.Events) {
		patch["events"] = setStrings(ctx, plan.Events, &resp.Diagnostics)
	}
	if !plan.Prefix.Equal(state.Prefix) {
		patch["prefix"] = plan.Prefix.ValueString()
	}
	if !plan.Enabled.Equal(state.Enabled) {
		patch["enabled"] = plan.Enabled.ValueBool()
	}
	if resp.Diagnostics.HasError() {
		return
	}
	plan.Secret = state.Secret
	r.patch(ctx, &plan, patch, "Updating webhook", resp.Diagnostics.AddError)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookResource) patch(ctx context.Context, m *webhookModel, body map[string]any, summary string, fail func(string, string)) {
	var hook client.Webhook
	err := r.client.Do(ctx, client.Request{
		Method: http.MethodPatch, Path: projectPath(m.ProjectID.ValueString(), "webhooks", m.ID.ValueString()),
		Body: body, Out: &hook,
	})
	if err != nil {
		fail(summary, err.Error())
		return
	}
	webhookState(m, &hook)
}

func (r *webhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state webhookModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.Do(ctx, client.Request{
		Method: http.MethodDelete, Path: projectPath(state.ProjectID.ValueString(), "webhooks", state.ID.ValueString()),
	})
	if err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Deleting webhook", err.Error())
	}
}

func (r *webhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, err := importParts(req.ID, "project_id", "id")
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// webhookState copies a read into the model. The secret is left alone: only the
// create returns it.
func webhookState(m *webhookModel, h *client.Webhook) {
	m.ID = types.StringValue(h.ID)
	m.URL = webhookURL(m.URL, h.URL)
	m.Events = stringSet(h.Events)
	m.Prefix = optionalString(h.Prefix)
	m.Format = types.StringValue(h.Format)
	m.Enabled = types.BoolValue(h.Enabled)
}

// webhookURL keeps the known URL when the API read back only its origin, as it
// does for a token without keys:write, since a path or query may hold a
// credential. Any other difference is drift.
func webhookURL(known types.String, read string) types.String {
	if withheld(known, read) {
		return known
	}
	return types.StringValue(read)
}

// withheld reports whether read is the origin the API returns in place of full.
func withheld(full types.String, read string) bool {
	if full.IsNull() || full.IsUnknown() {
		return false
	}
	u, err := url.Parse(full.ValueString())
	return err == nil && u.Host != "" && strings.EqualFold(u.Scheme+"://"+u.Host, read)
}
