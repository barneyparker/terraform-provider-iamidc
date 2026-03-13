package saml

import (
	"context"

	"github.com/bparkeyparker/terraform-provider-iamidc/internal/conns"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/swbservice"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewSamlApplicationSpConfigResource() resource.Resource {
	return &samlApplicationSpConfigResource{}
}

type samlApplicationSpConfigResource struct {
	client *conns.AWSClient
}

func (r *samlApplicationSpConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "iamidc_saml_application_sp_config"
}

func (r *samlApplicationSpConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Resource for managing SAML Application Service Provider Configuration",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The instance ID of the SAML application",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"instance_id": schema.StringAttribute{
				MarkdownDescription: "The instance ID of the SAML application",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"acs_url": schema.StringAttribute{
				MarkdownDescription: "Assertion Consumer Service URL",
				Required:            true,
			},
			"audience": schema.StringAttribute{
				MarkdownDescription: "Service Provider entity ID / audience",
				Required:            true,
			},
			"binding": schema.StringAttribute{
				MarkdownDescription: "SAML binding type",
				Optional:            true,
			},
			"require_request_signature": schema.BoolAttribute{
				MarkdownDescription: "Whether to require request signature",
				Optional:            true,
			},
			"name_id_format": schema.StringAttribute{
				MarkdownDescription: "NameID format",
				Optional:            true,
			},
			"session_ttl": schema.StringAttribute{
				MarkdownDescription: "Session TTL (ISO 8601 duration, e.g., PT1H)",
				Optional:            true,
			},
		},
	}
}

func (r *samlApplicationSpConfigResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*conns.AWSClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Configure Type", "Expected *conns.AWSClient")
		return
	}

	r.client = client
}

func (r *samlApplicationSpConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan samlApplicationSpConfigResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := plan.InstanceID.ValueString()

	binding := "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST"
	if !plan.Binding.IsNull() {
		binding = plan.Binding.ValueString()
	}

	spConfigInput := &swbservice.UpdateApplicationInstanceServiceProviderConfigurationInput{
		InstanceID: instanceID,
		ServiceProviderConfig: &swbservice.ServiceProviderConfig{
			Audience:                plan.Audience.ValueString(),
			RequireRequestSignature: plan.RequireRequestSignature.ValueBool(),
			Consumers: []swbservice.Consumer{
				{
					Location: plan.AcsUrl.ValueString(),
					Binding:  binding,
				},
			},
		},
	}

	err := r.client.SWBServiceClient.UpdateApplicationInstanceServiceProviderConfiguration(ctx, spConfigInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update SP configuration", err.Error())
		return
	}

	sessionTTL := "PT1H"
	if !plan.SessionTtl.IsNull() {
		sessionTTL = plan.SessionTtl.ValueString()
	}

	responseConfigInput := &swbservice.UpdateApplicationInstanceResponseConfigurationInput{
		InstanceID: instanceID,
		ResponseConfig: &swbservice.ResponseConfig{
			TTL: sessionTTL,
		},
	}

	err = r.client.SWBServiceClient.UpdateApplicationInstanceResponseConfiguration(ctx, responseConfigInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update response configuration", err.Error())
		return
	}

	responseSchemaInput := &swbservice.UpdateApplicationInstanceResponseSchemaConfigurationInput{
		InstanceID:           instanceID,
		ResponseSchemaConfig: &swbservice.ResponseSchemaConfig{},
	}

	if !plan.NameIdFormat.IsNull() {
		responseSchemaInput.ResponseSchemaConfig.Subject = &swbservice.ResponseSchemaSubject{
			NameIDFormat: plan.NameIdFormat.ValueString(),
			Include:      "REQUIRED",
		}
	}

	err = r.client.SWBServiceClient.UpdateApplicationInstanceResponseSchemaConfiguration(ctx, responseSchemaInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update response schema configuration", err.Error())
		return
	}

	plan.ID = types.StringValue(instanceID)

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *samlApplicationSpConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state samlApplicationSpConfigResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := state.InstanceID.ValueString()
	if instanceID == "" {
		instanceID = state.ID.ValueString()
	}

	input := &swbservice.GetApplicationInstanceInput{
		InstanceID: instanceID,
	}

	_, err := r.client.SWBServiceClient.GetApplicationInstance(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read SAML application", err.Error())
		return
	}

	state.ID = types.StringValue(instanceID)
	state.InstanceID = types.StringValue(instanceID)

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *samlApplicationSpConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan samlApplicationSpConfigResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := plan.InstanceID.ValueString()

	binding := "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST"
	if !plan.Binding.IsNull() {
		binding = plan.Binding.ValueString()
	}

	spConfigInput := &swbservice.UpdateApplicationInstanceServiceProviderConfigurationInput{
		InstanceID: instanceID,
		ServiceProviderConfig: &swbservice.ServiceProviderConfig{
			Audience:                plan.Audience.ValueString(),
			RequireRequestSignature: plan.RequireRequestSignature.ValueBool(),
			Consumers: []swbservice.Consumer{
				{
					Location: plan.AcsUrl.ValueString(),
					Binding:  binding,
				},
			},
		},
	}

	err := r.client.SWBServiceClient.UpdateApplicationInstanceServiceProviderConfiguration(ctx, spConfigInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update SP configuration", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *samlApplicationSpConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state samlApplicationSpConfigResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := state.InstanceID.ValueString()
	if instanceID == "" {
		instanceID = state.ID.ValueString()
	}

	spConfigInput := &swbservice.UpdateApplicationInstanceServiceProviderConfigurationInput{
		InstanceID: instanceID,
		ServiceProviderConfig: &swbservice.ServiceProviderConfig{
			Audience:  "",
			Consumers: []swbservice.Consumer{},
		},
	}

	err := r.client.SWBServiceClient.UpdateApplicationInstanceServiceProviderConfiguration(ctx, spConfigInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to clear SP configuration", err.Error())
		return
	}
}

func (r *samlApplicationSpConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("instance_id"), req.ID)...)
}

type samlApplicationSpConfigResourceModel struct {
	ID                      types.String `tfsdk:"id"`
	InstanceID              types.String `tfsdk:"instance_id"`
	AcsUrl                  types.String `tfsdk:"acs_url"`
	Audience                types.String `tfsdk:"audience"`
	Binding                 types.String `tfsdk:"binding"`
	RequireRequestSignature types.Bool   `tfsdk:"require_request_signature"`
	NameIdFormat            types.String `tfsdk:"name_id_format"`
	SessionTtl              types.String `tfsdk:"session_ttl"`
}
