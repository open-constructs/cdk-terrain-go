// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/open-constructs/cdk-terrain-go/cdktn/jsii"
)

// Gets keys from a program you provide.
//
// Needs OpenTofu 1.10 or later.
// Experimental.
type OpenTofuExternalKeyProvider interface {
	OpenTofuKeyProvider
	// The key provider's name.
	// Experimental.
	Name() *string
	// The key provider type, e.g. `pbkdf2`.
	// Experimental.
	Type() *string
}

// The jsii proxy struct for OpenTofuExternalKeyProvider
type jsiiProxy_OpenTofuExternalKeyProvider struct {
	jsiiProxy_OpenTofuKeyProvider
}

func (j *jsiiProxy_OpenTofuExternalKeyProvider) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuExternalKeyProvider) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}


// Experimental.
func NewOpenTofuExternalKeyProvider(name *string, config *OpenTofuExternalKeyProviderConfig) OpenTofuExternalKeyProvider {
	_init_.Initialize()

	if err := validateNewOpenTofuExternalKeyProviderParameters(name, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_OpenTofuExternalKeyProvider{}

	_jsii_.Create(
		"cdktn.OpenTofuExternalKeyProvider",
		[]interface{}{name, config},
		&j,
	)

	return &j
}

// Experimental.
func NewOpenTofuExternalKeyProvider_Override(o OpenTofuExternalKeyProvider, name *string, config *OpenTofuExternalKeyProviderConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"cdktn.OpenTofuExternalKeyProvider",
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
func OpenTofuExternalKeyProvider_Custom(type_ *string, name *string, config *map[string]interface{}) OpenTofuKeyProvider {
	_init_.Initialize()

	if err := validateOpenTofuExternalKeyProvider_CustomParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuKeyProvider

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuExternalKeyProvider",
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
func OpenTofuExternalKeyProvider_FromEnvironment(type_ *string, name *string) OpenTofuKeyProvider {
	_init_.Initialize()

	if err := validateOpenTofuExternalKeyProvider_FromEnvironmentParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuKeyProvider

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuExternalKeyProvider",
		"fromEnvironment",
		[]interface{}{type_, name},
		&returns,
	)

	return returns
}

