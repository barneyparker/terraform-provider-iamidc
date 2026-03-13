package swbservice

import (
	"context"
	"testing"

	awsv2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

func TestClientCreateApplicationInstance(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &CreateApplicationInstanceInput{
		TemplateID: "tpl-50e590700beb5208",
		Name:       "test-app",
	}

	output, err := client.CreateApplicationInstance(ctx, input)
	if err != nil {
		t.Fatalf("CreateApplicationInstance failed: %v", err)
	}

	if output.ApplicationInstance == nil {
		t.Fatal("Expected ApplicationInstance in response")
	}

	if output.ApplicationInstance.InstanceID == "" {
		t.Error("Expected InstanceID to be set")
	}

	if output.ApplicationInstance.Template == nil {
		t.Error("Expected Template to be set")
	}

	if output.ApplicationInstance.Template.TemplateID != input.TemplateID {
		t.Errorf("Expected TemplateID %s, got %s", input.TemplateID, output.ApplicationInstance.Template.TemplateID)
	}
}

func TestClientGetApplicationInstance(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &GetApplicationInstanceInput{
		InstanceID: "ins-1234567890abcdef",
	}

	_, err := client.GetApplicationInstance(ctx, input)
	if err != nil {
		t.Fatalf("GetApplicationInstance failed: %v", err)
	}
}

func TestClientListApplicationInstances(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &ListApplicationInstancesInput{}

	_, err := client.ListApplicationInstances(ctx, input)
	if err != nil {
		t.Fatalf("ListApplicationInstances failed: %v", err)
	}
}

func TestClientDeleteApplicationInstance(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &DeleteApplicationInstanceInput{
		InstanceID: "ins-1234567890abcdef",
	}

	err := client.DeleteApplicationInstance(ctx, input)
	if err != nil {
		t.Fatalf("DeleteApplicationInstance failed: %v", err)
	}
}

func TestClientListProfiles(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &ListProfilesInput{
		InstanceID: "ins-1234567890abcdef",
	}

	_, err := client.ListProfiles(ctx, input)
	if err != nil {
		t.Fatalf("ListProfiles failed: %v", err)
	}
}

func TestInstanceIDToAppARN(t *testing.T) {
	tests := []struct {
		instanceID string
		accountID  string
		region     string
		want       string
	}{
		{
			instanceID: "ins-1234567890abcdef",
			accountID:  "123456789012",
			region:     "us-east-1",
			want:       "arn:aws:sso::123456789012:application/ssoins-1234567890abcdef/apl-1234567890abcdef",
		},
		{
			instanceID: "ins-abcdef1234567890",
			accountID:  "999888777666",
			region:     "eu-west-1",
			want:       "arn:aws:sso::999888777666:application/ssoins-abcdef1234567890/apl-abcdef1234567890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.instanceID, func(t *testing.T) {
			got := instanceIDToAppARN(tt.instanceID, tt.accountID, tt.region)
			if got != tt.want {
				t.Errorf("instanceIDToAppARN() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClientUpdateStatus(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	tests := []struct {
		status  StatusType
		wantErr bool
	}{
		{StatusEnabled, false},
		{StatusDisabled, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			input := &UpdateApplicationInstanceStatusInput{
				InstanceID: "ins-1234567890abcdef",
				Status:     tt.status,
			}

			err := client.UpdateApplicationInstanceStatus(ctx, input)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateApplicationInstanceStatus() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestClientUpdateDisplayData(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &UpdateApplicationInstanceDisplayDataInput{
		InstanceID:  "ins-1234567890abcdef",
		DisplayName: "Updated Name",
		Description: "Updated Description",
	}

	err := client.UpdateApplicationInstanceDisplayData(ctx, input)
	if err != nil {
		t.Fatalf("UpdateApplicationInstanceDisplayData failed: %v", err)
	}
}

func TestClientUpdateServiceProviderConfig(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &UpdateApplicationInstanceServiceProviderConfigurationInput{
		InstanceID: "ins-1234567890abcdef",
		ServiceProviderConfig: &ServiceProviderConfig{
			Audience:                "https://example.com",
			RequireRequestSignature: false,
			Consumers: []Consumer{
				{
					Location: "https://example.com/acs",
					Binding:  "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST",
				},
			},
		},
	}

	err := client.UpdateApplicationInstanceServiceProviderConfiguration(ctx, input)
	if err != nil {
		t.Fatalf("UpdateApplicationInstanceServiceProviderConfiguration failed: %v", err)
	}
}

func TestClientUpdateResponseConfiguration(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &UpdateApplicationInstanceResponseConfigurationInput{
		InstanceID: "ins-1234567890abcdef",
		ResponseConfig: &ResponseConfig{
			TTL: "PT1H",
			Subject: &ResponseAttributeSource{
				Source: []string{"${user:email}"},
			},
			Properties: map[string]*ResponseAttributeSource{
				"email": {
					Source: []string{"${user:email}"},
				},
			},
		},
	}

	err := client.UpdateApplicationInstanceResponseConfiguration(ctx, input)
	if err != nil {
		t.Fatalf("UpdateApplicationInstanceResponseConfiguration failed: %v", err)
	}
}

func TestClientListApplicationTemplates(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &ListApplicationTemplatesInput{}

	output, err := client.ListApplicationTemplates(ctx, input)
	if err != nil {
		t.Fatalf("ListApplicationTemplates failed: %v", err)
	}

	if len(output.ApplicationTemplates) == 0 {
		t.Error("Expected at least one application template")
	}

	found := false
	for _, tpl := range output.ApplicationTemplates {
		if tpl.TemplateID == "tpl-50e590700beb5208" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find SAML 2.0 template")
	}
}

func TestClientDescribeRegisteredRegions(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &DescribeRegisteredRegionsInput{}

	_, err := client.DescribeRegisteredRegions(ctx, input)
	if err != nil {
		t.Fatalf("DescribeRegisteredRegions failed: %v", err)
	}
}

func TestClientListDirectoryAssociations(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &ListDirectoryAssociationsInput{}

	_, err := client.ListDirectoryAssociations(ctx, input)
	if err != nil {
		t.Fatalf("ListDirectoryAssociations failed: %v", err)
	}
}

func TestClientListApplicationInstanceCertificates(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &ListApplicationInstanceCertificatesInput{
		InstanceID: "ins-1234567890abcdef",
	}

	_, err := client.ListApplicationInstanceCertificates(ctx, input)
	if err != nil {
		t.Fatalf("ListApplicationInstanceCertificates failed: %v", err)
	}
}

func TestClientDeleteProfile(t *testing.T) {
	ctx := context.Background()

	awsConfig := awsv2.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", ""),
	}

	client := NewClient("us-east-1", &awsConfig)

	input := &DeleteProfileInput{
		InstanceID: "ins-1234567890abcdef",
		ProfileID:  "prf-1234567890abcdef",
	}

	err := client.DeleteProfile(ctx, input)
	if err != nil {
		t.Fatalf("DeleteProfile failed: %v", err)
	}
}
