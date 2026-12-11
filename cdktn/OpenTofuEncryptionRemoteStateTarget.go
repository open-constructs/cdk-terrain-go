// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// How OpenTofu decrypts the state that `terraform_remote_state` data sources read.
// Experimental.
type OpenTofuEncryptionRemoteStateTarget struct {
	// The method to decrypt with.
	// Experimental.
	Method OpenTofuEncryptionMethod `field:"required" json:"method" yaml:"method"`
	// A method to try when `method` can't decrypt the data, e.g. an `unencrypted` method while migrating existing state.
	// Default: - no fallback.
	//
	// Experimental.
	Fallback OpenTofuEncryptionMethod `field:"optional" json:"fallback" yaml:"fallback"`
}

