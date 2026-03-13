package swbservice

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	awsv2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	SigningName  = "sso"
	APIVersion   = "2020-07-20"
	TargetPrefix = "SWBService"
	ControlPath  = "/"
)

type Client struct {
	HTTPClient *http.Client
	awsConfig  *awsv2.Config
	Region     string
	Endpoint   string
}

func NewClient(region string, awsConfig *awsv2.Config) *Client {
	return &Client{
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
		awsConfig:  awsConfig,
		Region:     region,
		Endpoint:   fmt.Sprintf("https://sso.%s.amazonaws.com", region),
	}
}

func (c *Client) CreateApplicationInstance(ctx context.Context, input *CreateApplicationInstanceInput) (*CreateApplicationInstanceOutput, error) {
	var output CreateApplicationInstanceOutput
	err := c.invokeAPI(ctx, "CreateApplicationInstance", input, &output)
	return &output, err
}

func (c *Client) GetApplicationInstance(ctx context.Context, input *GetApplicationInstanceInput) (*GetApplicationInstanceOutput, error) {
	var output GetApplicationInstanceOutput
	err := c.invokeAPI(ctx, "GetApplicationInstance", input, &output)
	return &output, err
}

func (c *Client) UpdateApplicationInstanceDisplayData(ctx context.Context, input *UpdateApplicationInstanceDisplayDataInput) error {
	return c.invokeAPI(ctx, "UpdateApplicationInstanceDisplayData", input, nil)
}

func (c *Client) UpdateApplicationInstanceServiceProviderConfiguration(ctx context.Context, input *UpdateApplicationInstanceServiceProviderConfigurationInput) error {
	return c.invokeAPI(ctx, "UpdateApplicationInstanceServiceProviderConfiguration", input, nil)
}

func (c *Client) UpdateApplicationInstanceResponseConfiguration(ctx context.Context, input *UpdateApplicationInstanceResponseConfigurationInput) error {
	return c.invokeAPI(ctx, "UpdateApplicationInstanceResponseConfiguration", input, nil)
}

func (c *Client) UpdateApplicationInstanceResponseSchemaConfiguration(ctx context.Context, input *UpdateApplicationInstanceResponseSchemaConfigurationInput) error {
	return c.invokeAPI(ctx, "UpdateApplicationInstanceResponseSchemaConfiguration", input, nil)
}

func (c *Client) UpdateApplicationInstanceStatus(ctx context.Context, input *UpdateApplicationInstanceStatusInput) error {
	return c.invokeAPI(ctx, "UpdateApplicationInstanceStatus", input, nil)
}

func (c *Client) DeleteApplicationInstance(ctx context.Context, input *DeleteApplicationInstanceInput) error {
	return c.invokeAPI(ctx, "DeleteApplicationInstance", input, nil)
}

func (c *Client) ListApplicationInstances(ctx context.Context, input *ListApplicationInstancesInput) (*ListApplicationInstancesOutput, error) {
	var output ListApplicationInstancesOutput
	err := c.invokeAPI(ctx, "ListApplicationInstances", input, &output)
	return &output, err
}

func (c *Client) ListApplicationTemplates(ctx context.Context, input *ListApplicationTemplatesInput) (*ListApplicationTemplatesOutput, error) {
	var output ListApplicationTemplatesOutput
	err := c.invokeAPI(ctx, "ListApplicationTemplates", input, &output)
	return &output, err
}

func (c *Client) ListApplicationInstanceCertificates(ctx context.Context, input *ListApplicationInstanceCertificatesInput) (*ListApplicationInstanceCertificatesOutput, error) {
	var output ListApplicationInstanceCertificatesOutput
	err := c.invokeAPI(ctx, "ListApplicationInstanceCertificates", input, &output)
	return &output, err
}

func (c *Client) ListProfiles(ctx context.Context, input *ListProfilesInput) (*ListProfilesOutput, error) {
	var output ListProfilesOutput
	err := c.invokeAPI(ctx, "ListProfiles", input, &output)
	return &output, err
}

func (c *Client) DeleteProfile(ctx context.Context, input *DeleteProfileInput) error {
	return c.invokeAPI(ctx, "DeleteProfile", input, nil)
}

func (c *Client) DescribeRegisteredRegions(ctx context.Context, input *DescribeRegisteredRegionsInput) (*DescribeRegisteredRegionsOutput, error) {
	var output DescribeRegisteredRegionsOutput
	err := c.invokeAPI(ctx, "DescribeRegisteredRegions", input, &output)
	return &output, err
}

func (c *Client) ListDirectoryAssociations(ctx context.Context, input *ListDirectoryAssociationsInput) (*ListDirectoryAssociationsOutput, error) {
	var output ListDirectoryAssociationsOutput
	err := c.invokeAPI(ctx, "ListDirectoryAssociations", input, &output)
	return &output, err
}

func (c *Client) invokeAPI(ctx context.Context, operation string, input interface{}, output interface{}) error {
	body, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	url := c.Endpoint + ControlPath
	tflog.Debug(ctx, "Invoking SWBService API", map[string]interface{}{
		"operation": operation,
		"url":       url,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-amz-json-1.1")
	req.Header.Set("X-Amz-Target", TargetPrefix+"."+operation)
	req.Header.Set("X-Amz-Api-Version", APIVersion)

	credentials, err := c.awsConfig.Credentials.Retrieve(ctx)
	if err != nil {
		return fmt.Errorf("failed to get credentials: %w", err)
	}

	signer := v4.NewSigner()
	err = signer.SignHTTP(ctx, credentials, req, "", SigningName, c.Region, time.Now())
	if err != nil {
		return fmt.Errorf("failed to sign request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errorResp struct {
			Code    string `json:"__type"`
			Message string `json:"message"`
		}
		json.Unmarshal(respBody, &errorResp)

		if errorResp.Message != "" {
			return fmt.Errorf("API error (%s): %s", resp.Status, errorResp.Message)
		}
		return fmt.Errorf("API error (%s): %s", resp.Status, string(respBody))
	}

	if output != nil && len(respBody) > 0 {
		err = json.Unmarshal(respBody, output)
		if err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

func instanceIDToAppARN(instanceID, accountID, region string) string {
	return "arn:aws:sso::" + accountID + ":application/ssoins-" + instanceID[4:] + "/apl-" + instanceID[4:]
}
