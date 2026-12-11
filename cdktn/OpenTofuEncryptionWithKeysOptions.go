// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Options for {@link OpenTofuEncryption.withKeys}.
// Experimental.
type OpenTofuEncryptionWithKeysOptions struct {
	// The key provider to encrypt with.
	// Experimental.
	Keys OpenTofuKeyProvider `field:"required" json:"keys" yaml:"keys"`
	// Whether the stack has existing unencrypted state.
	//
	// If so, unencrypted state and remote state are still read, and
	// the state isn't enforced. Remove this once the state has been applied encrypted.
	// Default: false.
	//
	// Experimental.
	MigrateFromUnencrypted *bool `field:"optional" json:"migrateFromUnencrypted" yaml:"migrateFromUnencrypted"`
}

