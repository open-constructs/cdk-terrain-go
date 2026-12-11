// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuExternalMethod}.
// Experimental.
type OpenTofuExternalMethodConfig struct {
	// The program that decrypts, and its arguments.
	// Experimental.
	DecryptCommand *[]*string `field:"required" json:"decryptCommand" yaml:"decryptCommand"`
	// The program that encrypts, and its arguments.
	//
	// It follows OpenTofu's external method protocol.
	// Experimental.
	EncryptCommand *[]*string `field:"required" json:"encryptCommand" yaml:"encryptCommand"`
	// A key provider whose key is passed to the programs.
	// Default: - no key.
	//
	// Experimental.
	Keys OpenTofuKeyProvider `field:"optional" json:"keys" yaml:"keys"`
}

