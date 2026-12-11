// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuExternalKeyProvider}.
// Experimental.
type OpenTofuExternalKeyProviderConfig struct {
	// The key under which the key provider's metadata is stored, so that it survives renaming the key provider.
	//
	// Needs
	// OpenTofu 1.9 or later.
	// Default: - the key provider's type and name.
	//
	// Experimental.
	EncryptedMetadataAlias *string `field:"optional" json:"encryptedMetadataAlias" yaml:"encryptedMetadataAlias"`
	// The program to run and its arguments.
	//
	// It follows OpenTofu's external key provider protocol.
	// Experimental.
	Command *[]*string `field:"required" json:"command" yaml:"command"`
}

