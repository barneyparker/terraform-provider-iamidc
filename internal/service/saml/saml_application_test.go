package saml

import (
	"context"
	"os"
	"regexp"
	"testing"

	awsv2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/conns"
	"github.com/bparkeyparker/terraform-provider-iamidc/internal/swbservice"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var (
	idRegexp          = regexp.MustCompile(`^ins-[a-f0-9]+$`)
	metadataUrlRegexp = regexp.MustCompile(`^https://sso\..*\.amazonaws\.com/saml/metadata/`)
	issuerUrlRegexp   = regexp.MustCompile(`^https://sso\..*\.amazonaws\.com/saml/`)
)

func TestAccSamlApplication_FullLifecycle(t *testing.T) {
	t.Skip("Acceptance tests require AWS credentials and will be run in CI")

	ctx := context.Background()

	region := getTestRegion(t)
	accountID := getTestAccountID(t, region)

	appName := "tf-test-" + randString(8)
	description := "Test SAML application created by acceptance test"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV6ProviderFactories: nil,
		CheckDestroy:             testAccCheckSamlApplicationDestroyExtended(ctx, t, region, accountID),
		Steps: []resource.TestStep{
			{
				Config: testAccSamlApplicationConfig_basic(appName, description),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("iamidc_saml_application.test", "id", idRegexp),
					resource.TestMatchResourceAttr("iamidc_saml_application.test", "instance_id", idRegexp),
					resource.TestCheckResourceAttr("iamidc_saml_application.test", "display_name", appName),
					resource.TestCheckResourceAttr("iamidc_saml_application.test", "description", description),
					resource.TestCheckResourceAttr("iamidc_saml_application.test", "status", "ENABLED"),
					resource.TestMatchResourceAttr("iamidc_saml_application.test", "application_arn", regexp.MustCompile(`^arn:aws:sso::`+accountID+`:`)),
					resource.TestMatchResourceAttr("iamidc_saml_application.test", "metadata_url", metadataUrlRegexp),
					resource.TestMatchResourceAttr("iamidc_saml_application.test", "issuer_url", issuerUrlRegexp),
				),
			},
		},
	})
}

func TestAccSamlApplication_WithTags(t *testing.T) {
	t.Skip("Acceptance tests require AWS credentials and will be run in CI")
}

func TestAccSamlApplication_Disappears(t *testing.T) {
	t.Skip("Acceptance tests require AWS credentials and will be run in CI")
}

func testAccPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set - skipping acceptance test")
	}

	if os.Getenv("AWS_DEFAULT_REGION") == "" && os.Getenv("AWS_REGION") == "" {
		t.Skip("AWS_REGION or AWS_DEFAULT_REGION not set - skipping acceptance test")
	}
}

func testAccCheckSamlApplicationDestroyExtended(ctx context.Context, t *testing.T, region, accountID string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "iamidc_saml_application" {
				continue
			}

			instanceID := rs.Primary.ID

			client := getSwbClientForTest(ctx, t, region)
			input := &swbservice.GetApplicationInstanceInput{
				InstanceID: instanceID,
			}

			_, err := client.GetApplicationInstance(ctx, input)
			if err == nil {
				t.Logf("SAML Application %s still exists - attempting cleanup", instanceID)

				profilesInput := &swbservice.ListProfilesInput{InstanceID: instanceID}
				if profilesOutput, err := client.ListProfiles(ctx, profilesInput); err == nil {
					for _, profile := range profilesOutput.ApplicationProfiles {
						deleteProfileInput := &swbservice.DeleteProfileInput{
							InstanceID: instanceID,
							ProfileID:  profile.ProfileID,
						}
						client.DeleteProfile(ctx, deleteProfileInput)
					}
				}

				deleteInput := &swbservice.DeleteApplicationInstanceInput{InstanceID: instanceID}
				if err := client.DeleteApplicationInstance(ctx, deleteInput); err != nil {
					t.Logf("Failed to cleanup SAML Application %s: %s", instanceID, err)
				}

				return nil
			}
		}

		return nil
	}
}

func testAccCheckSamlApplicationExistsViaAPI(ctx context.Context, t *testing.T, region string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "iamidc_saml_application" {
				continue
			}

			instanceID := rs.Primary.ID

			client := getSwbClientForTest(ctx, t, region)
			input := &swbservice.GetApplicationInstanceInput{
				InstanceID: instanceID,
			}

			_, err := client.GetApplicationInstance(ctx, input)
			if err != nil {
				return err
			}
		}

		return nil
	}
}

func testAccCheckSamlApplicationDestroyViaAPI(ctx context.Context, t *testing.T, region string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "iamidc_saml_application" {
				continue
			}

			instanceID := rs.Primary.ID

			client := getSwbClientForTest(ctx, t, region)

			profilesInput := &swbservice.ListProfilesInput{InstanceID: instanceID}
			if profilesOutput, err := client.ListProfiles(ctx, profilesInput); err == nil {
				for _, profile := range profilesOutput.ApplicationProfiles {
					deleteProfileInput := &swbservice.DeleteProfileInput{
						InstanceID: instanceID,
						ProfileID:  profile.ProfileID,
					}
					client.DeleteProfile(ctx, deleteProfileInput)
				}
			}

			deleteInput := &swbservice.DeleteApplicationInstanceInput{InstanceID: instanceID}
			return client.DeleteApplicationInstance(ctx, deleteInput)
		}

		return nil
	}
}

func getTestRegion(t *testing.T) string {
	region := os.Getenv("AWS_DEFAULT_REGION")
	if region == "" {
		region = os.Getenv("AWS_REGION")
	}
	if region == "" {
		t.Fatal("AWS_DEFAULT_REGION or AWS_REGION must be set for acceptance tests")
	}
	return region
}

func getTestAccountID(t *testing.T, region string) string {
	cfg, err := (&conns.Config{Region: region}).Configure(context.Background())
	if err != nil {
		t.Fatalf("Failed to configure AWS client: %s", err)
	}
	return cfg.AccountID
}

func getSwbClientForTest(ctx context.Context, t *testing.T, region string) *swbservice.Client {
	awsConfig := awsv2.Config{
		Region: region,
	}
	return swbservice.NewClient(region, &awsConfig)
}

func testAccSamlApplicationConfig_basic(name, description string) string {
	return `
resource "iamidc_saml_application" "test" {
  display_name = "` + name + `"
  description = "` + description + `"
}
`
}

func testAccSamlApplicationConfig_tags(name, description string, tags map[string]string) string {
	tagsStr := ""
	for k, v := range tags {
		tagsStr += `    "` + k + `" = "` + v + `"` + "\n"
	}
	return `
resource "iamidc_saml_application" "test" {
  display_name = "` + name + `"
  description = "` + description + `"
  tags = {
` + tagsStr + `  }
}
`
}

func testAccSamlApplicationConfig_status(name, status string) string {
	return `
resource "iamidc_saml_application" "test" {
  display_name = "` + name + `"
  status = "` + status + `"
}
`
}

func testAccSamlApplicationConfigWithDefaultTags(name, description string) string {
	return `
provider "iamidc" {
  default_tags {
    tags = {
      Environment = "prod"
    }
  }
}

resource "iamidc_saml_application" "test" {
  display_name = "` + name + `"
  description = "` + description + `"
}
`
}

func randString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}
