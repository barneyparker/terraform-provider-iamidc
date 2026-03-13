# SAML Application with Cognito Example

This example demonstrates creating a SAML application in AWS IAM Identity Center 
that integrates with Amazon Cognito as the identity provider (IdP).

This requires using both the `iamidc` provider (for SAML application management) 
and the `aws` provider (for Cognito resources).

## Architecture

```
┌─────────────────┐      SAML      ┌─────────────────┐
│   Your App      │ ────────────── │   Cognito       │
│  (SP)           │ ◄───────────── │   User Pool     │
└─────────────────┘                └────────┬────────┘
                                             │
                                             │ OIDC
                                             ▼
                                    ┌─────────────────┐
                                    │  IAM Identity   │
                                    │    Center       │
                                    │ (SAML Service) │
                                    └─────────────────┘
```

## Usage

```bash
terraform init
terraform plan
terraform apply
```

## Requirements

- Terraform >= 1.0
- Both `iamidc` and `aws` providers
- AWS credentials with permissions for:
  - IAM Identity Center SAML management
  - Cognito User Pool management
  - SSO Admin permissions

## Provider Configuration

```terraform
terraform {
  required_providers {
    iamidc = {
      source  = "bparkeyparker/iamidc"
      version = "0.1.0"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

# Provider for IAM Identity Center (SAML management)
provider "iamidc" {
  region = "us-east-1"
}

# Provider for AWS (Cognito management)
provider "aws" {
  region = "us-east-1"
}
```

## Full Configuration

```terraform
# Create Cognito User Pool
resource "aws_cognito_user_pool" "example" {
  name = "my-user-pool"

  schema_attributes {
    name = "email"
    attribute_data_type      = "String"
    developer_only_attribute = false
    mutable                 = true
    required                = true
    string_attribute_constraints {
      min_length = 1
      max_length = 256
    }
  }
}

# Create Cognito User Pool Domain
resource "aws_cognito_user_pool_domain" "example" {
  domain       = "my-app-domain"
  user_pool_id = aws_cognito_user_pool.example.id
}

# Create SAML Application in IAM Identity Center
resource "iamidc_saml_application" "example" {
  display_name = "My Cognito App"
  description  = "SAML application integrated with Cognito"
}

# Configure Service Provider with Cognito details
resource "iamidc_saml_application_sp_config" "example" {
  instance_id = iamidc_saml_application.example.id
  
  # Cognito ACS URL format: https://<domain>.auth.<region>.amazoncognito.com/saml2/acs
  acs_url = "https://${aws_cognito_user_pool_domain.example.domain}.auth.us-east-1.amazoncognito.com/saml2/acs"
  
  # Cognito audience (service provider entity ID)
  audience = "urn:amazon:cognito:sp:${aws_cognito_user_pool.example.id}"
  
  name_id_format = "email"
  session_ttl    = "PT1H"
}

# Note: You need to configure the Cognito User Pool to use IAM Identity Center
# as the OIDC IdP. This requires additional configuration in the Cognito console
# or via API to set up the OIDC identity provider.

# Output the metadata URL to configure in Cognito
output "idc_metadata_url" {
  value = iamidc_saml_application.example.metadata_url
}

# Output the Cognito callback URLs
output "cognito_acs_url" {
  value = "https://${aws_cognito_user_pool_domain.example.domain}.auth.us-east-1.amazoncognito.com/saml2/acs"
}
```

## Integration Steps

1. **Create the infrastructure:**
   ```bash
   terraform apply
   ```

2. **Configure Cognito as OIDC IdP:**
   - Go to Amazon Cognito User Pools
   - Select your user pool
   - Go to "Sign in experience" > "Identity providers"
   - Select "OpenID Connect"
   - Configure:
     - **Provider name:** IAM Identity Center
     - **Client ID:** (leave empty)
     - **Client secret:** (leave empty)
     - **Authorize scope:** openid emailaws.cognito_signin_user_attributes
     - **Issuer:** Use the `issuer_url` from the iamidc_saml_application
     - **Attributes:** Map email to email

3. **Configure IAM Identity Center:**
   - The metadata URL from the `idc_metadata_url` output can be used to configure IAM Identity Center as a trusted SAML SP if needed

## Notes

- This example shows the infrastructure setup but requires manual configuration in the Cognito console to complete the OIDC IdP setup
- The SAML and Cognito integration allows users to authenticate via IAM Identity Center while your app uses Cognito for token management
- For production use, consider using AWS IAM Identity Center as the IdP directly instead of Cognito as an intermediary
