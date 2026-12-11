// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// How OpenTofu encrypts the stack's state or plan files.
// Experimental.
type OpenTofuEncryptionTarget struct {
	// The method to decrypt with.
	// Experimental.
	Method OpenTofuEncryptionMethod `field:"required" json:"method" yaml:"method"`
	// A method to try when `method` can't decrypt the data, e.g. an `unencrypted` method while migrating existing state.
	// Default: - no fallback.
	//
	// Experimental.
	Fallback OpenTofuEncryptionMethod `field:"optional" json:"fallback" yaml:"fallback"`
	// Whether OpenTofu refuses to write unencrypted data.
	//
	// OpenTofu rejects an `unencrypted` method in an enforced
	// target, so leave this off while migrating.
	// Default: false.
	//
	// Experimental.
	Enforced *bool `field:"optional" json:"enforced" yaml:"enforced"`
}

