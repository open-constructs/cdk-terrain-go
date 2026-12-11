// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuOpenBaoKeyProvider}.
//
// The address and token come from the BAO_ADDR and BAO_TOKEN
// environment variables unless they are set here; read the token from a sensitive `TerraformVariable`.
// Experimental.
type OpenTofuOpenBaoKeyProviderConfig struct {
	// The key under which the key provider's metadata is stored, so that it survives renaming the key provider.
	//
	// Needs
	// OpenTofu 1.9 or later.
	// Default: - the key provider's type and name.
	//
	// Experimental.
	EncryptedMetadataAlias *string `field:"optional" json:"encryptedMetadataAlias" yaml:"encryptedMetadataAlias"`
	// The name of the transit key.
	// Experimental.
	KeyName *string `field:"required" json:"keyName" yaml:"keyName"`
	// The OpenBao server's address.
	// Default: - the BAO_ADDR environment variable.
	//
	// Experimental.
	Address *string `field:"optional" json:"address" yaml:"address"`
	// Associated data for the transit engine's encryption, base64-encoded, which decrypting needs too.
	//
	// Needs OpenTofu
	// 1.13 or later.
	// Default: - none.
	//
	// Experimental.
	AssociatedData *string `field:"optional" json:"associatedData" yaml:"associatedData"`
	// The length of the generated key in bytes: 16, 32 or 64.
	// Default: 32.
	//
	// Experimental.
	KeyLength *float64 `field:"optional" json:"keyLength" yaml:"keyLength"`
	// The OpenBao token.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - the BAO_TOKEN environment variable.
	//
	// Experimental.
	Token *string `field:"optional" json:"token" yaml:"token"`
	// The path the transit secrets engine is mounted at.
	// Default: "/transit".
	//
	// Experimental.
	TransitEnginePath *string `field:"optional" json:"transitEnginePath" yaml:"transitEnginePath"`
}

