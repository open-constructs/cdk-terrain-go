// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuPbkdf2KeyProvider}.
//
// Set exactly one of `passphrase` and `chain`.
// Experimental.
type OpenTofuPbkdf2KeyProviderConfig struct {
	// The key under which the key provider's metadata is stored, so that it survives renaming the key provider.
	//
	// Needs
	// OpenTofu 1.9 or later.
	// Default: - the key provider's type and name.
	//
	// Experimental.
	EncryptedMetadataAlias *string `field:"optional" json:"encryptedMetadataAlias" yaml:"encryptedMetadataAlias"`
	// A key provider whose output is used as the passphrase.
	//
	// Needs OpenTofu 1.10 or later.
	// Default: - the key comes from `passphrase`.
	//
	// Experimental.
	Chain OpenTofuKeyProvider `field:"optional" json:"chain" yaml:"chain"`
	// The hash function, `sha256` or `sha512`.
	// Default: "sha512".
	//
	// Experimental.
	HashFunction *string `field:"optional" json:"hashFunction" yaml:"hashFunction"`
	// The number of iterations, at least 200000.
	// Default: 600000.
	//
	// Experimental.
	Iterations *float64 `field:"optional" json:"iterations" yaml:"iterations"`
	// The length of the generated key in bytes.
	// Default: 32.
	//
	// Experimental.
	KeyLength *float64 `field:"optional" json:"keyLength" yaml:"keyLength"`
	// The passphrase, at least 16 characters long.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written
	// in plain text to the settings file, and synth warns about it.
	// Default: - the key comes from `chain`.
	//
	// Experimental.
	Passphrase *string `field:"optional" json:"passphrase" yaml:"passphrase"`
	// The length of the salt in bytes.
	// Default: 32.
	//
	// Experimental.
	SaltLength *float64 `field:"optional" json:"saltLength" yaml:"saltLength"`
}

