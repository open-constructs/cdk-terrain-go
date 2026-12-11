// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuAzureVaultKeyProvider}.
//
// Credentials come from the usual Azure environment
// variables unless they are set here; read secrets from a sensitive `TerraformVariable`.
// Experimental.
type OpenTofuAzureVaultKeyProviderConfig struct {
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
	// The name of the key in the vault.
	// Experimental.
	VaultKeyName *string `field:"required" json:"vaultKeyName" yaml:"vaultKeyName"`
	// The Key Vault's URI, e.g. `https://<vault>.vault.azure.net`.
	// Experimental.
	VaultUri *string `field:"required" json:"vaultUri" yaml:"vaultUri"`
	// A client certificate, base64-encoded.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - none.
	//
	// Experimental.
	ClientCertificate *string `field:"optional" json:"clientCertificate" yaml:"clientCertificate"`
	// The password of the client certificate.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - none.
	//
	// Experimental.
	ClientCertificatePassword *string `field:"optional" json:"clientCertificatePassword" yaml:"clientCertificatePassword"`
	// A file containing the client certificate.
	// Default: - none.
	//
	// Experimental.
	ClientCertificatePath *string `field:"optional" json:"clientCertificatePath" yaml:"clientCertificatePath"`
	// The client ID of a service principal.
	// Default: - from the environment.
	//
	// Experimental.
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// A file containing the client ID.
	// Default: - none.
	//
	// Experimental.
	ClientIdFilePath *string `field:"optional" json:"clientIdFilePath" yaml:"clientIdFilePath"`
	// The client secret of a service principal.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - from the environment.
	//
	// Experimental.
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
	// A file containing the client secret.
	// Default: - none.
	//
	// Experimental.
	ClientSecretFilePath *string `field:"optional" json:"clientSecretFilePath" yaml:"clientSecretFilePath"`
	// The cloud environment, e.g. `public` or `usgovernment`.
	// Default: "public".
	//
	// Experimental.
	Environment *string `field:"optional" json:"environment" yaml:"environment"`
	// The host to read the cloud environment's metadata from.
	// Default: - none.
	//
	// Experimental.
	MetadataHost *string `field:"optional" json:"metadataHost" yaml:"metadataHost"`
	// The managed identity endpoint.
	// Default: - the default endpoint.
	//
	// Experimental.
	MsiEndpoint *string `field:"optional" json:"msiEndpoint" yaml:"msiEndpoint"`
	// The bearer token for `oidcRequestUrl`.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - from the environment.
	//
	// Experimental.
	OidcRequestToken *string `field:"optional" json:"oidcRequestToken" yaml:"oidcRequestToken"`
	// The URL to request an OpenID Connect token from.
	// Default: - from the environment.
	//
	// Experimental.
	OidcRequestUrl *string `field:"optional" json:"oidcRequestUrl" yaml:"oidcRequestUrl"`
	// The OpenID Connect token.
	//
	// Read it from a sensitive `TerraformVariable`: a literal is written in plain text to the settings file.
	// Default: - from the environment.
	//
	// Experimental.
	OidcToken *string `field:"optional" json:"oidcToken" yaml:"oidcToken"`
	// A file containing the OpenID Connect token.
	// Default: - none.
	//
	// Experimental.
	OidcTokenFilePath *string `field:"optional" json:"oidcTokenFilePath" yaml:"oidcTokenFilePath"`
	// The subscription ID.
	// Default: - from the environment.
	//
	// Experimental.
	SubscriptionId *string `field:"optional" json:"subscriptionId" yaml:"subscriptionId"`
	// Whether the vault key is a symmetric key, which needs a Managed HSM.
	// Default: false.
	//
	// Experimental.
	Symmetric *bool `field:"optional" json:"symmetric" yaml:"symmetric"`
	// The size of a symmetric vault key in bits: 128, 192 or 256.
	//
	// Required when `symmetric` is true, and ignored
	// otherwise.
	// Default: - none.
	//
	// Experimental.
	SymmetricKeySize *float64 `field:"optional" json:"symmetricKeySize" yaml:"symmetricKeySize"`
	// The tenant ID.
	// Default: - from the environment.
	//
	// Experimental.
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
	// Whether to authenticate with AKS workload identity.
	// Default: false.
	//
	// Experimental.
	UseAksWorkloadIdentity *bool `field:"optional" json:"useAksWorkloadIdentity" yaml:"useAksWorkloadIdentity"`
	// Whether to authenticate with the Azure CLI.
	// Default: true.
	//
	// Experimental.
	UseCli *bool `field:"optional" json:"useCli" yaml:"useCli"`
	// Whether to authenticate with a managed identity.
	// Default: false.
	//
	// Experimental.
	UseMsi *bool `field:"optional" json:"useMsi" yaml:"useMsi"`
	// Whether to authenticate with OpenID Connect.
	// Default: false.
	//
	// Experimental.
	UseOidc *bool `field:"optional" json:"useOidc" yaml:"useOidc"`
}

