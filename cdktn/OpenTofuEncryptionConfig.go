// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Configuration for {@link OpenTofuEncryption}.
// Experimental.
type OpenTofuEncryptionConfig struct {
	// How the stack's plan files are encrypted.
	// Default: - plan files aren't encrypted.
	//
	// Experimental.
	Plan *OpenTofuEncryptionTarget `field:"optional" json:"plan" yaml:"plan"`
	// How the state that the stack's remote state data sources read is decrypted, including the ones cdktn adds for cross-stack references, unless `remoteStateSources` covers them.
	// Default: - remote state is read unencrypted.
	//
	// Experimental.
	RemoteState *OpenTofuEncryptionRemoteStateTarget `field:"optional" json:"remoteState" yaml:"remoteState"`
	// How the state of particular remote state data sources is decrypted, e.g. stacks with their own keys.
	// Default: - all remote state is decrypted as `remoteState` says.
	//
	// Experimental.
	RemoteStateSources *[]*OpenTofuEncryptionRemoteStateSource `field:"optional" json:"remoteStateSources" yaml:"remoteStateSources"`
	// How the stack's state is encrypted.
	// Default: - the state isn't encrypted.
	//
	// Experimental.
	State *OpenTofuEncryptionTarget `field:"optional" json:"state" yaml:"state"`
}

