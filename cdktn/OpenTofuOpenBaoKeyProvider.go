// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/open-constructs/cdk-terrain-go/cdktn/jsii"
)

// Generates keys with the transit secrets engine of OpenBao.
// Experimental.
type OpenTofuOpenBaoKeyProvider interface {
	OpenTofuKeyProvider
	// The key provider's name.
	// Experimental.
	Name() *string
	// The key provider type, e.g. `pbkdf2`.
	// Experimental.
	Type() *string
}

// The jsii proxy struct for OpenTofuOpenBaoKeyProvider
type jsiiProxy_OpenTofuOpenBaoKeyProvider struct {
	jsiiProxy_OpenTofuKeyProvider
}

func (j *jsiiProxy_OpenTofuOpenBaoKeyProvider) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuOpenBaoKeyProvider) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}


// Experimental.
func NewOpenTofuOpenBaoKeyProvider(name *string, config *OpenTofuOpenBaoKeyProviderConfig) OpenTofuOpenBaoKeyProvider {
	_init_.Initialize()

	if err := validateNewOpenTofuOpenBaoKeyProviderParameters(name, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_OpenTofuOpenBaoKeyProvider{}

	_jsii_.Create(
		"cdktn.OpenTofuOpenBaoKeyProvider",
		[]interface{}{name, config},
		&j,
	)

	return &j
}

// Experimental.
func NewOpenTofuOpenBaoKeyProvider_Override(o OpenTofuOpenBaoKeyProvider, name *string, config *OpenTofuOpenBaoKeyProviderConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"cdktn.OpenTofuOpenBaoKeyProvider",
		[]interface{}{name, config},
		o,
	)
}

// A key provider of any type, with its attributes written as given.
//
// Nested objects are written as object
// attributes, not blocks, and key providers as references to them.
//
// Nothing is checked: not the attributes, and not which OpenTofu version the type and attributes need. Secrets,
// such as an openbao `token` or an aws_kms `secret_key`, are written verbatim, so read them from a sensitive
// `TerraformVariable`, or declare the key provider in `TF_ENCRYPTION` and use {@link fromEnvironment}.
//
// Returns: the key provider.
// Experimental.
func OpenTofuOpenBaoKeyProvider_Custom(type_ *string, name *string, config *map[string]interface{}) OpenTofuKeyProvider {
	_init_.Initialize()

	if err := validateOpenTofuOpenBaoKeyProvider_CustomParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuKeyProvider

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuOpenBaoKeyProvider",
		"custom",
		[]interface{}{type_, name, config},
		&returns,
	)

	return returns
}

// A key provider that is declared outside the stack, e.g. in the `TF_ENCRYPTION` environment variable, so it is referenced but not written.
//
// Returns: the key provider.
// Experimental.
func OpenTofuOpenBaoKeyProvider_FromEnvironment(type_ *string, name *string) OpenTofuKeyProvider {
	_init_.Initialize()

	if err := validateOpenTofuOpenBaoKeyProvider_FromEnvironmentParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuKeyProvider

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuOpenBaoKeyProvider",
		"fromEnvironment",
		[]interface{}{type_, name},
		&returns,
	)

	return returns
}

