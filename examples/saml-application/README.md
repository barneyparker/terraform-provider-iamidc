# Basic SAML Application Example

This example creates a basic SAML 2.0 application in AWS IAM Identity Center.

## Usage

```bash
terraform init
terraform plan
terraform apply
```

## Requirements

- Terraform >= 1.0
- AWS credentials with IAM Identity Center permissions

## Provider Configuration

```terraform
terraform {
  required_providers {
    iamidc = {
      source  = "bparkeyparker/iamidc"
      version = "0.1.0"
    }
  }
}

provider "iamidc" {
  region = "us-east-1"
  # Optionally configure AWS credentials:
  # access_key = "..."
  # secret_key = "..."
  # profile    = "..."
}
```

## Create SAML Application

```terraform
# Create a basic SAML application
resource "iamidc_saml_application" "example" {
  display_name = "My SAML Application"
  description  = "Example SAML application created with Terraform"
}

# Output the application details
output "saml_application" {
  value = iamidc_saml_application.example
}

output "metadata_url" {
  description = "Use this URL in your IdP configuration"
  value       = iamidc_saml_application.example.metadata_url
}
```

## Add Service Provider Configuration

```terraform
resource "iamidc_saml_application" "example" {
  display_name = "My SAML Application"
  description  = "Example SAML application created with Terraform"
}

# Configure service provider settings
resource "iamidc_saml_application_sp_config" "example" {
  instance_id               = iamidc_saml_application.example.id
  acs_url                  = "https://your-app.example.com/saml/acs"
  audience                 = "https://your-app.example.com"
  name_id_format           = "email"
  session_ttl              = "PT1H"
}
```

## Notes

- The `metadata_url` output can be used to configure your Identity Provider (IdP)
- After creating the SAML application, you'll need to configure your IdP with the metadata URL
- The `issuer_url` is the entity ID that your IdP will use
