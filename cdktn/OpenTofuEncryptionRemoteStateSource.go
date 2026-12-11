// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// How OpenTofu decrypts the state of one remote state data source.
//
// Set exactly one of `fromStack` and `dataSource`.
// Experimental.
type OpenTofuEncryptionRemoteStateSource struct {
	// The method to decrypt with.
	// Experimental.
	Method OpenTofuEncryptionMethod `field:"required" json:"method" yaml:"method"`
	// A method to try when `method` can't decrypt the data, e.g. an `unencrypted` method while migrating existing state.
	// Default: - no fallback.
	//
	// Experimental.
	Fallback OpenTofuEncryptionMethod `field:"optional" json:"fallback" yaml:"fallback"`
	// A remote state data source in this stack.
	// Default: - the source is `fromStack`.
	//
	// Experimental.
	DataSource TerraformRemoteState `field:"optional" json:"dataSource" yaml:"dataSource"`
	// The stack whose outputs this stack references, for the data source cdktn adds for those references.
	//
	// Nothing is
	// written if the stack doesn't reference it.
	// Default: - the source is `dataSource`.
	//
	// Experimental.
	FromStack TerraformStack `field:"optional" json:"fromStack" yaml:"fromStack"`
}

