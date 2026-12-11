// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Custom endpoints for the AWS services {@link OpenTofuAwsKmsKeyProvider} calls besides KMS.
// Experimental.
type OpenTofuAwsKmsEndpointsConfig struct {
	// The IAM endpoint.
	// Default: - the default endpoint.
	//
	// Experimental.
	Iam *string `field:"optional" json:"iam" yaml:"iam"`
	// The STS endpoint.
	// Default: - the default endpoint.
	//
	// Experimental.
	Sts *string `field:"optional" json:"sts" yaml:"sts"`
}

