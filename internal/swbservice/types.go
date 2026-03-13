package swbservice

import "time"

const ServiceID = "SWBService"

const Endpoint = "https://sso.%s.amazonaws.com/control/"

type SWBServiceClient struct {
	Region string
}

type ApplicationInstance struct {
	InstanceID string `json:"instanceId"`
	Display    *DisplayData
	Status     string
	Template   *TemplateInfo
}

type DisplayData struct {
	DisplayName string `json:"displayName,omitempty"`
	Description string `json:"description,omitempty"`
}

type TemplateInfo struct {
	SSOProtocol string `json:"sSOProtocol"`
	TemplateID  string `json:"templateId"`
}

type ServiceProviderConfig struct {
	Audience                string     `json:"audience"`
	Consumers               []Consumer `json:"consumers"`
	RequireRequestSignature bool       `json:"requireRequestSignature"`
}

type Consumer struct {
	Location     string `json:"location"`
	Binding      string `json:"binding"`
	DefaultValue *bool  `json:"defaultValue,omitempty"`
}

type ResponseConfig struct {
	Subject    *ResponseAttributeSource            `json:"subject,omitempty"`
	Properties map[string]*ResponseAttributeSource `json:"properties,omitempty"`
	TTL        string                              `json:"ttl,omitempty"`
}

type ResponseAttributeSource struct {
	Source []string `json:"source,omitempty"`
}

type ResponseSchemaConfig struct {
	Subject    *ResponseSchemaSubject             `json:"subject,omitempty"`
	Properties map[string]*ResponseSchemaProperty `json:"properties,omitempty"`
}

type ResponseSchemaSubject struct {
	Include      string `json:"include,omitempty"`
	NameIDFormat string `json:"nameIdFormat,omitempty"`
}

type ResponseSchemaProperty struct {
	AttrNameFormat string `json:"attrNameFormat,omitempty"`
	Include        string `json:"include,omitempty"`
}

type Profile struct {
	ProfileID string `json:"profileId"`
	Name      string `json:"name"`
	Status    string `json:"status"`
}

type Certificate struct {
	CertificateID string    `json:"certificateId"`
	Status        string    `json:"status"`
	ExpiryDate    time.Time `json:"expiryDate"`
	Thumbprint    string    `json:"thumbprint"`
	Type          string    `json:"type"`
}

type ApplicationTemplate struct {
	TemplateID  string `json:"templateId"`
	Name        string `json:"name"`
	SSOProtocol string `json:"sSOProtocol"`
}

type DirectoryAssociation struct {
	DirectoryID   string `json:"directoryId"`
	DirectoryType string `json:"directoryType"`
	Status        string `json:"status"`
}

type Region struct {
	RegionName        string `json:"regionName"`
	RegionDisplayName string `json:"regionDisplayName"`
}

type IdentityProviderConfig struct {
	MetadataURL     string `json:"metadataUrl"`
	IssuerURL       string `json:"issuerUrl"`
	RemoteLoginURL  string `json:"remoteLoginUrl"`
	RemoteLogoutURL string `json:"remoteLogoutUrl"`
}

type StatusType string

const (
	StatusEnabled  StatusType = "ENABLED"
	StatusDisabled StatusType = "DISABLED"
)

type CreateApplicationInstanceInput struct {
	TemplateID string `json:"templateId"`
	Name       string `json:"name"`
}

type CreateApplicationInstanceOutput struct {
	ApplicationInstance *ApplicationInstance `json:"applicationInstance"`
}

type GetApplicationInstanceInput struct {
	InstanceID string `json:"instanceId"`
}

type GetApplicationInstanceOutput struct {
	ApplicationInstance *ApplicationInstance `json:"applicationInstance"`
}

type UpdateApplicationInstanceDisplayDataInput struct {
	InstanceID  string `json:"instanceId"`
	DisplayName string `json:"displayName,omitempty"`
	Description string `json:"description,omitempty"`
}

type UpdateApplicationInstanceServiceProviderConfigurationInput struct {
	InstanceID            string                 `json:"instanceId"`
	ServiceProviderConfig *ServiceProviderConfig `json:"serviceProviderConfig,omitempty"`
}

type UpdateApplicationInstanceResponseConfigurationInput struct {
	InstanceID     string          `json:"instanceId"`
	ResponseConfig *ResponseConfig `json:"responseConfig,omitempty"`
}

type UpdateApplicationInstanceResponseSchemaConfigurationInput struct {
	InstanceID           string                `json:"instanceId"`
	ResponseSchemaConfig *ResponseSchemaConfig `json:"responseSchemaConfig,omitempty"`
}

type UpdateApplicationInstanceStatusInput struct {
	InstanceID string     `json:"instanceId"`
	Status     StatusType `json:"status"`
}

type DeleteApplicationInstanceInput struct {
	InstanceID string `json:"instanceId"`
}

type ListApplicationInstancesInput struct{}

type ListApplicationInstancesOutput struct {
	ApplicationInstances []ApplicationInstance `json:"applicationInstances"`
}

type ListApplicationTemplatesInput struct{}

type ListApplicationTemplatesOutput struct {
	ApplicationTemplates []ApplicationTemplate `json:"applicationTemplates"`
}

type ListApplicationInstanceCertificatesInput struct {
	InstanceID string `json:"instanceId"`
}

type ListApplicationInstanceCertificatesOutput struct {
	Certificates []Certificate `json:"certificates"`
}

type ListProfilesInput struct {
	InstanceID string `json:"instanceId"`
}

type ListProfilesOutput struct {
	ApplicationProfiles []Profile `json:"applicationProfiles"`
}

type DeleteProfileInput struct {
	InstanceID string `json:"instanceId"`
	ProfileID  string `json:"profileId"`
}

type DescribeRegisteredRegionsInput struct{}

type DescribeRegisteredRegionsOutput struct {
	Regions []Region `json:"regions"`
}

type ListDirectoryAssociationsInput struct{}

type ListDirectoryAssociationsOutput struct {
	DirectoryAssociations []DirectoryAssociation `json:"directoryAssociations"`
}
