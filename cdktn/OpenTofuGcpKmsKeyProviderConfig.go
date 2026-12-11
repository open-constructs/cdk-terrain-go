// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuGcpKmsKeyProvider}.
//
// Credentials come from the usual Google Cloud environment
// variables and files unless they are set here; read secrets from a sensitive `TerraformVariable`.
// Experimental.
type OpenTofuGcpKmsKeyProviderConfig struct {
	// The key under which the key provider's metadata is stored, so that it survives renaming the key provider.
	//
	// Needs
	// OpenTofu 1.9 or later.
	// Default: - the key provider's type and name.
	//
	// Experimental.
	EncryptedMetadataAlias *string `field:"optional" json:"encryptedMetadataAlias" yaml:"encryptedMetadataAlias"`
	// The length of the generated key in bytes, e.g. 32 for `aes_gcm`.
	// Experimental.
	KeyLength *float64 `field:"required" json:"keyLength" yaml:"keyLength"`
	// The key's resource name, e.g. `projects/<project>/locations/<location>/keyRings/<ring>/cryptoKeys/<key>`.
	// Experimental.
	KmsEncryptionKey *string `field:"required" json:"kmsEncryptionKey" yaml:"kmsEncryptionKey"`
	// An OAuth access token, in place of `credentials`.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - from the environment.
	//
	// Experimental.
	AccessToken *string `field:"optional" json:"accessToken" yaml:"accessToken"`
	// Additional authenticated data, in standard base64 and under 64 KiB, which decrypting needs too.
	//
	// Needs OpenTofu
	// 1.13 or later.
	// Default: - none.
	//
	// Experimental.
	AdditionalAuthenticatedData *string `field:"optional" json:"additionalAuthenticatedData" yaml:"additionalAuthenticatedData"`
	// A service account key file's path or contents.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - from the environment.
	//
	// Experimental.
	Credentials *string `field:"optional" json:"credentials" yaml:"credentials"`
	// A service account to impersonate.
	// Default: - none.
	//
	// Experimental.
	ImpersonateServiceAccount *string `field:"optional" json:"impersonateServiceAccount" yaml:"impersonateServiceAccount"`
	// The delegation chain for `impersonateServiceAccount`.
	// Default: - none.
	//
	// Experimental.
	ImpersonateServiceAccountDelegates *[]*string `field:"optional" json:"impersonateServiceAccountDelegates" yaml:"impersonateServiceAccountDelegates"`
}

