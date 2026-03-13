# NOTICE: SWBService API Usage

This Terraform provider uses the undocumented AWS internal API known as "SWBService" 
to manage SAML applications in AWS IAM Identity Center.

## API Details

- **Endpoint:** `https://sso.{region}.amazonaws.com/control/`
- **Signing Name:** `sso`
- **Target Prefix:** `SWBService`

This API is not part of the official AWS public documentation and is subject to 
change without notice. AWS may modify, deprecate, or remove endpoints and 
operations at any time.

## Usage Warning

1. **No SLA:** This API is not covered by AWS service level agreements.
2. **Breaking Changes:** AWS may introduce breaking changes without prior notice.
3. **Limited Support:** AWS Customer Support may not be able to assist with issues 
   related to this API.
4. **Production Use at Your Own Risk:** While the provider has been tested, the 
   underlying API behavior may change unexpectedly.

## Alternative

The official AWS provider (`terraform-provider-aws`) provides limited IAM Identity 
Center management through the `aws_ssoadmin_*` resources. For production workloads, 
consider using those resources where applicable.

## Credits

This provider was inspired by community reverse-engineering efforts and leverages 
the same API patterns used by the AWS Management Console and AWS CLI for SAML 
application management.

---

Copyright 2024 bparkeyparker. Licensed under MPL 2.0.
