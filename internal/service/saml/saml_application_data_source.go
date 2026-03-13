package saml

import (
	"context"

	"github.com/bparkeyparker/terraform-provider-iamidc/internal/conns"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/swbservice"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewSamlApplicationDataSource() datasource.DataSource {
	return &samlApplicationDataSource{}
}

type samlApplicationDataSource struct {
	client *conns.AWSClient
}

func (d *samlApplicationDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "iamidc_saml_application"
}

func (d *samlApplicationDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Data source for reading IAM Identity Center SAML Applications",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The instance ID of the SAML application (use this or display_name)",
				Optional:            true,
				Computed:            true,
			},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "Display name to search for (use this or id)",
				Optional:            true,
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
			"status": schema.StringAttribute{
				MarkdownDescription: "Status of the SAML application",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the SAML application",
				Computed:            true,
			},
			"tags": schema.MapAttribute{
				MarkdownDescription: "Tags associated with the SAML application",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (d *samlApplicationDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*conns.AWSClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Configure Type", "Expected *conns.AWSClient")
		return
	}

	d.client = client
}

func (d *samlApplicationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data samlApplicationDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instanceID := data.ID.ValueString()

	if instanceID == "" && !data.DisplayName.IsNull() {
		listInput := &swbservice.ListApplicationInstancesInput{}
		listOutput, err := d.client.SWBServiceClient.ListApplicationInstances(ctx, listInput)
		if err != nil {
			resp.Diagnostics.AddError("Failed to list SAML applications", err.Error())
			return
		}

		found := false
		for _, app := range listOutput.ApplicationInstances {
			if app.Display != nil && app.Display.DisplayName == data.DisplayName.ValueString() {
				instanceID = app.InstanceID
				found = true
				break
			}
		}

		if !found {
			resp.Diagnostics.AddError("SAML application not found", "No application with display name: "+data.DisplayName.ValueString())
			return
		}
	}

	if instanceID == "" {
		resp.Diagnostics.AddError("Missing required argument", "Either id or display_name must be specified")
		return
	}

	getInput := &swbservice.GetApplicationInstanceInput{
		InstanceID: instanceID,
	}

	getOutput, err := d.client.SWBServiceClient.GetApplicationInstance(ctx, getInput)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read SAML application", err.Error())
		return
	}

	app := getOutput.ApplicationInstance

	data.ID = types.StringValue(app.InstanceID)
	data.InstanceID = types.StringValue(app.InstanceID)
	data.Status = types.StringValue(app.Status)
	data.ApplicationArn = types.StringValue(instanceIDToAppARN(app.InstanceID, d.client.AccountID, d.client.Region))
	data.MetadataUrl = types.StringValue("https://sso." + d.client.Region + ".amazonaws.com/saml/metadata/" + app.InstanceID)
	data.IssuerUrl = types.StringValue("https://sso." + d.client.Region + ".amazonaws.com/saml/" + app.InstanceID)

	if app.Display != nil {
		data.DisplayName = types.StringValue(app.Display.DisplayName)
		if app.Display.Description != "" {
			data.Description = types.StringValue(app.Display.Description)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

type samlApplicationDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	DisplayName    types.String `tfsdk:"display_name"`
	InstanceID     types.String `tfsdk:"instance_id"`
	ApplicationArn types.String `tfsdk:"application_arn"`
	MetadataUrl    types.String `tfsdk:"metadata_url"`
	IssuerUrl      types.String `tfsdk:"issuer_url"`
	Status         types.String `tfsdk:"status"`
	Description    types.String `tfsdk:"description"`
	Tags           types.Map    `tfsdk:"tags"`
}
