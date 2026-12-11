// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuAwsKmsKeyProvider}.
//
// Credentials come from the usual AWS environment variables
// and files unless they are set here; read secrets from a sensitive `TerraformVariable`.
// Experimental.
type OpenTofuAwsKmsKeyProviderConfig struct {
	// The key under which the key provider's metadata is stored, so that it survives renaming the key provider.
	//
	// Needs
	// OpenTofu 1.9 or later.
	// Default: - the key provider's type and name.
	//
	// Experimental.
	EncryptedMetadataAlias *string `field:"optional" json:"encryptedMetadataAlias" yaml:"encryptedMetadataAlias"`
	// The data key spec, `AES_256` or `AES_128`.
	// Experimental.
	KeySpec *string `field:"required" json:"keySpec" yaml:"keySpec"`
	// The ID, ARN or alias of the KMS key.
	// Experimental.
	KmsKeyId *string `field:"required" json:"kmsKeyId" yaml:"kmsKeyId"`
	// The AWS access key.
	// Default: - from the environment.
	//
	// Experimental.
	AccessKey *string `field:"optional" json:"accessKey" yaml:"accessKey"`
	// The account IDs that are allowed, to guard against the wrong credentials.
	// Default: - any account.
	//
	// Experimental.
	AllowedAccountIds *[]*string `field:"optional" json:"allowedAccountIds" yaml:"allowedAccountIds"`
	// The role to assume.
	// Default: - no role.
	//
	// Experimental.
	AssumeRole *OpenTofuAwsKmsAssumeRoleConfig `field:"optional" json:"assumeRole" yaml:"assumeRole"`
	// The role to assume with a web identity token.
	// Default: - no role.
	//
	// Experimental.
	AssumeRoleWithWebIdentity *OpenTofuAwsKmsAssumeRoleWithWebIdentityConfig `field:"optional" json:"assumeRoleWithWebIdentity" yaml:"assumeRoleWithWebIdentity"`
	// A file of CA certificates to trust.
	// Default: - the system's.
	//
	// Experimental.
	CustomCaBundle *string `field:"optional" json:"customCaBundle" yaml:"customCaBundle"`
	// The EC2 metadata service endpoint.
	// Default: - the default endpoint.
	//
	// Experimental.
	Ec2MetadataServiceEndpoint *string `field:"optional" json:"ec2MetadataServiceEndpoint" yaml:"ec2MetadataServiceEndpoint"`
	// The EC2 metadata service endpoint mode, `IPv4` or `IPv6`.
	// Default: - the AWS_EC2_METADATA_SERVICE_ENDPOINT_MODE environment variable.
	//
	// Experimental.
	Ec2MetadataServiceEndpointMode *string `field:"optional" json:"ec2MetadataServiceEndpointMode" yaml:"ec2MetadataServiceEndpointMode"`
	// Key-value pairs that KMS binds to the data key;
	//
	// decrypting needs the same pairs. Needs OpenTofu 1.13 or later.
	// Default: - none.
	//
	// Experimental.
	EncryptionContext *map[string]*string `field:"optional" json:"encryptionContext" yaml:"encryptionContext"`
	// Custom endpoints for IAM and STS.
	// Default: - the default endpoints.
	//
	// Experimental.
	Endpoints *OpenTofuAwsKmsEndpointsConfig `field:"optional" json:"endpoints" yaml:"endpoints"`
	// The account IDs that are refused.
	// Default: - none.
	//
	// Experimental.
	ForbiddenAccountIds *[]*string `field:"optional" json:"forbiddenAccountIds" yaml:"forbiddenAccountIds"`
	// The HTTP proxy.
	// Default: - the HTTP_PROXY environment variable.
	//
	// Experimental.
	HttpProxy *string `field:"optional" json:"httpProxy" yaml:"httpProxy"`
	// The HTTPS proxy.
	// Default: - the HTTPS_PROXY environment variable.
	//
	// Experimental.
	HttpsProxy *string `field:"optional" json:"httpsProxy" yaml:"httpsProxy"`
	// Whether to skip verifying TLS certificates.
	// Default: false.
	//
	// Experimental.
	Insecure *bool `field:"optional" json:"insecure" yaml:"insecure"`
	// The maximum number of retries for an AWS API call.
	// Default: 5.
	//
	// Experimental.
	MaxRetries *float64 `field:"optional" json:"maxRetries" yaml:"maxRetries"`
	// Hosts that bypass the proxy.
	// Default: - the NO_PROXY environment variable.
	//
	// Experimental.
	NoProxy *string `field:"optional" json:"noProxy" yaml:"noProxy"`
	// The profile in the shared configuration and credentials files.
	// Default: - from the environment.
	//
	// Experimental.
	Profile *string `field:"optional" json:"profile" yaml:"profile"`
	// The AWS region.
	// Default: - from the environment.
	//
	// Experimental.
	Region *string `field:"optional" json:"region" yaml:"region"`
	// How retries are made, `standard` or `adaptive`.
	// Default: - set by the AWS SDK.
	//
	// Experimental.
	RetryMode *string `field:"optional" json:"retryMode" yaml:"retryMode"`
	// The AWS secret key.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - from the environment.
	//
	// Experimental.
	SecretKey *string `field:"optional" json:"secretKey" yaml:"secretKey"`
	// Paths to shared configuration files.
	// Default: - ~/.aws/config
	//
	// Experimental.
	SharedConfigFiles *[]*string `field:"optional" json:"sharedConfigFiles" yaml:"sharedConfigFiles"`
	// Paths to shared credentials files.
	// Default: - ~/.aws/credentials
	//
	// Experimental.
	SharedCredentialsFiles *[]*string `field:"optional" json:"sharedCredentialsFiles" yaml:"sharedCredentialsFiles"`
	// Whether to skip validating the credentials through STS.
	// Default: false.
	//
	// Experimental.
	SkipCredentialsValidation *bool `field:"optional" json:"skipCredentialsValidation" yaml:"skipCredentialsValidation"`
	// Whether to skip the EC2 metadata API check.
	// Default: - the AWS_EC2_METADATA_DISABLED environment variable.
	//
	// Experimental.
	SkipMetadataApiCheck *bool `field:"optional" json:"skipMetadataApiCheck" yaml:"skipMetadataApiCheck"`
	// Whether to skip looking up the account ID.
	// Default: false.
	//
	// Experimental.
	SkipRequestingAccountId *bool `field:"optional" json:"skipRequestingAccountId" yaml:"skipRequestingAccountId"`
	// The region for STS calls.
	// Default: - `region`.
	//
	// Experimental.
	StsRegion *string `field:"optional" json:"stsRegion" yaml:"stsRegion"`
	// The AWS session token.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - from the environment.
	//
	// Experimental.
	Token *string `field:"optional" json:"token" yaml:"token"`
	// Whether to use dual-stack endpoints.
	// Default: false.
	//
	// Experimental.
	UseDualstackEndpoint *bool `field:"optional" json:"useDualstackEndpoint" yaml:"useDualstackEndpoint"`
	// Whether to use FIPS endpoints.
	// Default: false.
	//
	// Experimental.
	UseFipsEndpoint *bool `field:"optional" json:"useFipsEndpoint" yaml:"useFipsEndpoint"`
}

