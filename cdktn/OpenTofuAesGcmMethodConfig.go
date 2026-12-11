// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuAesGcmMethod}.
// Experimental.
type OpenTofuAesGcmMethodConfig struct {
	// The key provider the method encrypts with.
	//
	// Its key must be 16, 24 or 32 bytes long.
	// Experimental.
	Keys OpenTofuKeyProvider `field:"required" json:"keys" yaml:"keys"`
	// Additional authenticated data, as bytes.
	//
	// Decryption fails unless it matches the value used for encryption.
	// Default: - none.
	//
	// Experimental.
	Aad *[]*float64 `field:"optional" json:"aad" yaml:"aad"`
}

