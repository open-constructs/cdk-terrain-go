// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// The role {@link OpenTofuAwsKmsKeyProvider} assumes with a web identity token.
// Experimental.
type OpenTofuAwsKmsAssumeRoleWithWebIdentityConfig struct {
	// How long the role session lasts, e.g. `1h`.
	// Default: - set by AWS.
	//
	// Experimental.
	Duration *string `field:"optional" json:"duration" yaml:"duration"`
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
	// The ARN of the role to assume.
	// Default: - the AWS_ROLE_ARN environment variable.
	//
	// Experimental.
	RoleArn *string `field:"optional" json:"roleArn" yaml:"roleArn"`
	// The session name.
	// Default: - none.
	//
	// Experimental.
	SessionName *string `field:"optional" json:"sessionName" yaml:"sessionName"`
	// The web identity token.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - `webIdentityTokenFile`.
	//
	// Experimental.
	WebIdentityToken *string `field:"optional" json:"webIdentityToken" yaml:"webIdentityToken"`
	// A file containing the web identity token.
	// Default: - the AWS_WEB_IDENTITY_TOKEN_FILE environment variable.
	//
	// Experimental.
	WebIdentityTokenFile *string `field:"optional" json:"webIdentityTokenFile" yaml:"webIdentityTokenFile"`
}

