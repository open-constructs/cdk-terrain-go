// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// The role {@link OpenTofuAwsKmsKeyProvider} assumes.
// Experimental.
type OpenTofuAwsKmsAssumeRoleConfig struct {
	// The ARN of the role to assume.
	// Experimental.
	RoleArn *string `field:"required" json:"roleArn" yaml:"roleArn"`
	// How long the role session lasts, between `15m` and `12h`.
	// Default: - set by AWS.
	//
	// Experimental.
	Duration *string `field:"optional" json:"duration" yaml:"duration"`
	// The external ID to pass when assuming the role.
	// Default: - none.
	//
	// Experimental.
	ExternalId *string `field:"optional" json:"externalId" yaml:"externalId"`
	// An IAM policy JSON document that narrows the role's permissions.
	// Default: - none.
	//
	// Experimental.
	Policy *string `field:"optional" json:"policy" yaml:"policy"`
	// ARNs of IAM policies that narrow the role's permissions.
	// Default: - none.
	//
	// Experimental.
	PolicyArns *[]*string `field:"optional" json:"policyArns" yaml:"policyArns"`
	// The session name.
	// Default: - none.
	//
	// Experimental.
	SessionName *string `field:"optional" json:"sessionName" yaml:"sessionName"`
	// Session tags.
	// Default: - none.
	//
	// Experimental.
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// Keys of the session tags to pass on to roles assumed later in a chain.
	// Default: - none.
	//
	// Experimental.
	TransitiveTagKeys *[]*string `field:"optional" json:"transitiveTagKeys" yaml:"transitiveTagKeys"`
}

