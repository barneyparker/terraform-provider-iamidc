package provider

import (
	"context"

	"github.com/bparkeyparker/terraform-provider-iamidc/internal/conns"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/service/saml"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/tags"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &iamidcProvider{}

func New() provider.Provider {
	return &iamidcProvider{}
}

type iamidcProvider struct{}

func (p *iamidcProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "iamidc"
	resp.Version = "0.1.0"
}

func (p *iamidcProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"region": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"access_key": schema.StringAttribute{
				Optional: true,
			},
			"secret_key": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			},
			"token": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			},
			"profile": schema.StringAttribute{
				Optional: true,
			},
			"shared_credentials_files": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
			},
			"shared_config_files": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
			},
			"sts_region": schema.StringAttribute{
				Optional: true,
			},
			"skip_credentials_validation": schema.BoolAttribute{
				Optional: true,
			},
			"skip_metadata_api_check": schema.BoolAttribute{
				Optional: true,
			},
			"skip_region_validation": schema.BoolAttribute{
				Optional: true,
			},
			"skip_requesting_account_id": schema.BoolAttribute{
				Optional: true,
			},
			"custom_ca_bundle": schema.StringAttribute{
				Optional: true,
			},
			"insecure": schema.BoolAttribute{
				Optional: true,
			},
			"max_retries": schema.Int64Attribute{
				Optional: true,
			},
			"retry_mode": schema.StringAttribute{
				Optional: true,
			},
			"use_dualstack_endpoint": schema.BoolAttribute{
				Optional: true,
			},
			"use_fips_endpoint": schema.BoolAttribute{
				Optional: true,
			},
		},
		Blocks: map[string]schema.Block{
			"assume_role": schema.ListNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"role_arn": schema.StringAttribute{
							Required: true,
						},
						"external_id": schema.StringAttribute{
							Optional: true,
						},
						"session_name": schema.StringAttribute{
							Optional: true,
						},
						"duration_seconds": schema.Int64Attribute{
							Optional: true,
						},
						"policy": schema.StringAttribute{
							Optional: true,
						},
					},
				},
			},
			"assume_role_with_web_identity": schema.ListNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"role_arn": schema.StringAttribute{
							Required: true,
						},
						"session_name": schema.StringAttribute{
							Optional: true,
						},
						"web_identity_token_file": schema.StringAttribute{
							Required: true,
						},
					},
				},
			},
			"default_tags": schema.ListNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"tags": schema.MapAttribute{
							ElementType: types.StringType,
							Optional:    true,
						},
					},
				},
			},
			"ignore_tags": schema.ListNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"keys": schema.ListAttribute{
							ElementType: types.StringType,
							Optional:    true,
						},
						"key_prefixes": schema.ListAttribute{
							ElementType: types.StringType,
							Optional:    true,
						},
					},
				},
			},
			"endpoints": schema.ListNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"sts": schema.StringAttribute{Optional: true},
						"sso": schema.StringAttribute{Optional: true},
					},
				},
			},
		},
	}
}

func (p *iamidcProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerConfigModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	connConfig := conns.Config{
		AccessKey:  config.AccessKey.ValueString(),
		SecretKey:  config.SecretKey.ValueString(),
		Token:      config.Token.ValueString(),
		Profile:    config.Profile.ValueString(),
		Region:     config.Region.ValueString(),
		MaxRetries: int(config.MaxRetries.ValueInt64()),
	}

	client, err := connConfig.Configure(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Failed to configure AWS client", err.Error())
		return
	}

	if !config.DefaultTags.IsNull() {
		client.DefaultTagsConfig = &conns.DefaultTagsConfig{
			Tags: tags.FromFramework(ctx, config.DefaultTags),
		}
		ctx = tags.WithDefaultTags(ctx, client.DefaultTagsConfig.Tags)
	}

	if !config.IgnoreTags.IsNull() {
		var ignoreTags conns.IgnoreTagsConfig
		resp.Diagnostics.Append(config.IgnoreTags.ElementsAs(ctx, &ignoreTags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		client.IgnoreTagsConfig = &ignoreTags
	}

	resp.DataSourceData = client
	resp.ResourceData = client

	resp.Diagnostics.AddWarning(
		"SWBService API Warning",
		"This provider uses undocumented AWS internal APIs (SWBService) for SAML application management. "+
			"These APIs are not guaranteed to remain stable. Use with caution.",
	)
}

type providerConfigModel struct {
	AccessKey   types.String `tfsdk:"access_key"`
	SecretKey   types.String `tfsdk:"secret_key"`
	Token       types.String `tfsdk:"token"`
	Profile     types.String `tfsdk:"profile"`
	Region      types.String `tfsdk:"region"`
	MaxRetries  types.Int64  `tfsdk:"max_retries"`
	DefaultTags types.Map    `tfsdk:"default_tags"`
	IgnoreTags  types.List   `tfsdk:"ignore_tags"`
}

func (p *iamidcProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		func() datasource.DataSource { return saml.NewSamlApplicationDataSource() },
	}
}

func (p *iamidcProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		func() resource.Resource { return saml.NewSamlApplicationResource() },
		func() resource.Resource { return saml.NewSamlApplicationSpConfigResource() },
	}
}
