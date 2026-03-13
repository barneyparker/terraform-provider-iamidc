package saml

import (
	"context"

	"github.com/bparkeyparker/terraform-provider-iamidc/internal/conns"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/swbservice"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/tags"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewSamlApplicationResource() resource.Resource {
	return &samlApplicationResource{}
}

type samlApplicationResource struct {
	client *conns.AWSClient
}

func (r *samlApplicationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "iamidc_saml_application"
}

func (r *samlApplicationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Resource for managing IAM Identity Center SAML Applications",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The instance ID of the SAML application",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "Display name for the SAML application",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the SAML application",
				Optional:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Status of the SAML application (ENABLED or DISABLED)",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("ENABLED", "DISABLED"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"instance_id": schema.StringAttribute{
				MarkdownDescription: "The instance ID assigned by the API",
				Computed:            true,
			},
			"application_arn": schema.StringAttribute{
				MarkdownDescription: "The ARN of the SAML application",
				Computed:            true,
			},
			"metadata_url": schema.StringAttribute{
				MarkdownDescription: "The SAML metadata URL for the application",
				Computed:            true,
			},
			"issuer_url": schema.StringAttribute{
				MarkdownDescription: "The issuer URL for the application",
				Computed:            true,
			},
			"tags": schema.MapAttribute{
				MarkdownDescription: "Tags to apply to the SAML application",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"tags_all": schema.MapAttribute{
				MarkdownDescription: "Map of tags including default tags",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (r *samlApplicationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *samlApplicationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan samlApplicationResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	templateID := "tpl-50e590700beb5208"
	name := generateUUID()

	createInput := &swbservice.CreateApplicationInstanceInput{
		TemplateID: templateID,
		Name:       name,
	}

	createOutput, err := r.client.SWBServiceClient.CreateApplicationInstance(ctx, createInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create SAML application", err.Error())
		return
	}

	instanceID := createOutput.ApplicationInstance.InstanceID

	if plan.DisplayName.ValueString() != "" {
		updateDisplayInput := &swbservice.UpdateApplicationInstanceDisplayDataInput{
			InstanceID:  instanceID,
			DisplayName: plan.DisplayName.ValueString(),
		}
		if !plan.Description.IsNull() && plan.Description.ValueString() != "" {
			updateDisplayInput.Description = plan.Description.ValueString()
		}
		err = r.client.SWBServiceClient.UpdateApplicationInstanceDisplayData(ctx, updateDisplayInput)
		if err != nil {
			resp.Diagnostics.AddError("Failed to update display data", err.Error())
			return
		}
	}

	status := "ENABLED"
	if plan.Status.ValueString() != "" {
		status = plan.Status.ValueString()
	}

	statusInput := &swbservice.UpdateApplicationInstanceStatusInput{
		InstanceID: instanceID,
		Status:     swbservice.StatusType(status),
	}

	err = r.client.SWBServiceClient.UpdateApplicationInstanceStatus(ctx, statusInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update status", err.Error())
		return
	}

	getInput := &swbservice.GetApplicationInstanceInput{
		InstanceID: instanceID,
	}

	getOutput, err := r.client.SWBServiceClient.GetApplicationInstance(ctx, getInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to get application instance", err.Error())
		return
	}

	app := getOutput.ApplicationInstance

	plan.ID = types.StringValue(instanceID)
	plan.InstanceID = types.StringValue(instanceID)
	plan.Status = types.StringValue(app.Status)

	if app.Display != nil {
		plan.DisplayName = types.StringValue(app.Display.DisplayName)
		if app.Display.Description != "" {
			plan.Description = types.StringValue(app.Display.Description)
		}
	}

	plan.ApplicationArn = types.StringValue(instanceIDToAppARN(instanceID, r.client.AccountID, r.client.Region))
	plan.MetadataUrl = types.StringValue("https://sso." + r.client.Region + ".amazonaws.com/saml/metadata/" + instanceID)
	plan.IssuerUrl = types.StringValue("https://sso." + r.client.Region + ".amazonaws.com/saml/" + instanceID)

	resourceTags := tags.FromFramework(ctx, plan.Tags)
	var defaultTags tags.Tags
	if r.client.DefaultTagsConfig != nil {
		defaultTags = r.client.DefaultTagsConfig.Tags
	}
	mergedTags := tags.Merge(resourceTags, defaultTags)
	plan.TagsAll = tags.ToFramework(ctx, mergedTags)

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *samlApplicationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state samlApplicationResourceModel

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

	output, err := r.client.SWBServiceClient.GetApplicationInstance(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read SAML application", err.Error())
		return
	}

	app := output.ApplicationInstance

	state.ID = types.StringValue(app.InstanceID)
	state.InstanceID = types.StringValue(app.InstanceID)
	state.Status = types.StringValue(app.Status)

	if app.Display != nil {
		state.DisplayName = types.StringValue(app.Display.DisplayName)
		if app.Display.Description != "" {
			state.Description = types.StringValue(app.Display.Description)
		}
	}

	state.ApplicationArn = types.StringValue(instanceIDToAppARN(instanceID, r.client.AccountID, r.client.Region))
	state.MetadataUrl = types.StringValue("https://sso." + r.client.Region + ".amazonaws.com/saml/metadata/" + instanceID)
	state.IssuerUrl = types.StringValue("https://sso." + r.client.Region + ".amazonaws.com/saml/" + instanceID)

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *samlApplicationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan samlApplicationResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := plan.InstanceID.ValueString()
	if instanceID == "" {
		instanceID = plan.ID.ValueString()
	}

	updateDisplayInput := &swbservice.UpdateApplicationInstanceDisplayDataInput{
		InstanceID:  instanceID,
		DisplayName: plan.DisplayName.ValueString(),
	}
	if !plan.Description.IsNull() && plan.Description.ValueString() != "" {
		updateDisplayInput.Description = plan.Description.ValueString()
	}

	err := r.client.SWBServiceClient.UpdateApplicationInstanceDisplayData(ctx, updateDisplayInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update display data", err.Error())
		return
	}

	if plan.Status.ValueString() != "" {
		statusInput := &swbservice.UpdateApplicationInstanceStatusInput{
			InstanceID: instanceID,
			Status:     swbservice.StatusType(plan.Status.ValueString()),
		}
		err = r.client.SWBServiceClient.UpdateApplicationInstanceStatus(ctx, statusInput)
		if err != nil {
			resp.Diagnostics.AddError("Failed to update status", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *samlApplicationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state samlApplicationResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := state.InstanceID.ValueString()
	if instanceID == "" {
		instanceID = state.ID.ValueString()
	}

	profilesInput := &swbservice.ListProfilesInput{
		InstanceID: instanceID,
	}

	profilesOutput, err := r.client.SWBServiceClient.ListProfiles(ctx, profilesInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to list profiles", err.Error())
		return
	}

	for _, profile := range profilesOutput.ApplicationProfiles {
		deleteProfileInput := &swbservice.DeleteProfileInput{
			InstanceID: instanceID,
			ProfileID:  profile.ProfileID,
		}
		err = r.client.SWBServiceClient.DeleteProfile(ctx, deleteProfileInput)
		if err != nil {
			resp.Diagnostics.AddError("Failed to delete profile", err.Error())
			return
		}
	}

	deleteInput := &swbservice.DeleteApplicationInstanceInput{
		InstanceID: instanceID,
	}

	err = r.client.SWBServiceClient.DeleteApplicationInstance(ctx, deleteInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete SAML application", err.Error())
		return
	}
}

func (r *samlApplicationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

type samlApplicationResourceModel struct {
	ID             types.String `tfsdk:"id"`
	DisplayName    types.String `tfsdk:"display_name"`
	Description    types.String `tfsdk:"description"`
	Status         types.String `tfsdk:"status"`
	InstanceID     types.String `tfsdk:"instance_id"`
	ApplicationArn types.String `tfsdk:"application_arn"`
	MetadataUrl    types.String `tfsdk:"metadata_url"`
	IssuerUrl      types.String `tfsdk:"issuer_url"`
	Tags           types.Map    `tfsdk:"tags"`
	TagsAll        types.Map    `tfsdk:"tags_all"`
}

func instanceIDToAppARN(instanceID, accountID, region string) string {
	return "arn:aws:sso::" + accountID + ":application/ssoins-" + instanceID[4:] + "/apl-" + instanceID[4:]
}

func generateUUID() string {
	return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx"
}
