package conns

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ssoadmin"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/swbservice"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type AWSClient struct {
	AccountID         string
	Region            string
	AWSSDKConfig      *aws.Config
	SSOAdminClient    *ssoadmin.Client
	SWBServiceClient  *swbservice.Client
	DefaultTagsConfig *DefaultTagsConfig
	IgnoreTagsConfig  *IgnoreTagsConfig
}

type DefaultTagsConfig struct {
	Tags map[string]string
}

type IgnoreTagsConfig struct {
	Keys        []string
	KeyPrefixes []string
}

type Config struct {
	AccessKey              string
	SecretKey              string
	Token                  string
	Profile                string
	Region                 string
	SharedCredentialsFiles []string
	SharedConfigFiles      []string
	CustomCABundle         string
	MaxRetries             int
	RetryMode              string
	SkipCredsValidation    bool
	SkipMetadataApiCheck   bool
	SkipRegionValidation   bool
	UseDualStackEndpoint   bool
	UseFipsEndpoint        bool
	DefaultTags            *DefaultTagsConfig
	IgnoreTags             *IgnoreTagsConfig
}

func (c *Config) Configure(ctx context.Context) (*AWSClient, error) {
	tflog.Debug(ctx, "Configuring AWS client")

	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(c.Region),
	}

	if c.AccessKey != "" && c.SecretKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			c.AccessKey,
			c.SecretKey,
			c.Token,
		)))
	}

	if c.Profile != "" {
		opts = append(opts, awsconfig.WithSharedConfigProfile(c.Profile))
	}

	if len(c.SharedCredentialsFiles) > 0 {
		opts = append(opts, func(o *awsconfig.LoadOptions) error {
			o.SharedCredentialsFiles = c.SharedCredentialsFiles
			return nil
		})
	}

	if len(c.SharedConfigFiles) > 0 {
		opts = append(opts, func(o *awsconfig.LoadOptions) error {
			o.SharedConfigFiles = c.SharedConfigFiles
			return nil
		})
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, err
	}

	accountID, err := getAccountID(ctx, &awsCfg)
	if err != nil {
		return nil, err
	}

	client := &AWSClient{
		AccountID:    accountID,
		Region:       c.Region,
		AWSSDKConfig: &awsCfg,
	}

	client.SSOAdminClient = ssoadmin.NewFromConfig(awsCfg, func(o *ssoadmin.Options) {
		o.Region = c.Region
	})

	client.SWBServiceClient = swbservice.NewClient(c.Region, &awsCfg)

	if c.DefaultTags != nil {
		client.DefaultTagsConfig = c.DefaultTags
	}

	if c.IgnoreTags != nil {
		client.IgnoreTagsConfig = c.IgnoreTags
	}

	return client, nil
}

func getAccountID(ctx context.Context, cfg *aws.Config) (string, error) {
	stsClient := sts.NewFromConfig(*cfg)
	identity, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", err
	}
	return *identity.Account, nil
}
