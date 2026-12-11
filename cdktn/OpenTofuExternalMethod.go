// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/open-constructs/cdk-terrain-go/cdktn/jsii"
)

// Encrypts with programs you provide.
//
// Needs OpenTofu 1.10 or later.
// Experimental.
type OpenTofuExternalMethod interface {
	OpenTofuEncryptionMethod
	// The method's name.
	// Experimental.
	Name() *string
	// The method type, e.g. `aes_gcm`.
	// Experimental.
	Type() *string
}

// The jsii proxy struct for OpenTofuExternalMethod
type jsiiProxy_OpenTofuExternalMethod struct {
	jsiiProxy_OpenTofuEncryptionMethod
}

func (j *jsiiProxy_OpenTofuExternalMethod) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuExternalMethod) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}


// Experimental.
func NewOpenTofuExternalMethod(name *string, config *OpenTofuExternalMethodConfig) OpenTofuExternalMethod {
	_init_.Initialize()

	if err := validateNewOpenTofuExternalMethodParameters(name, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_OpenTofuExternalMethod{}

	_jsii_.Create(
		"cdktn.OpenTofuExternalMethod",
		[]interface{}{name, config},
		&j,
	)

	return &j
}

// Experimental.
func NewOpenTofuExternalMethod_Override(o OpenTofuExternalMethod, name *string, config *OpenTofuExternalMethodConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"cdktn.OpenTofuExternalMethod",
		[]interface{}{name, config},
		o,
	)
}

// A method of any type, with its attributes written as given.
//
// Nested objects are written as object attributes, not
// blocks, and key providers as references to them.
//
// Returns: the method.
// Experimental.
func OpenTofuExternalMethod_Custom(type_ *string, name *string, config *map[string]interface{}) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateOpenTofuExternalMethod_CustomParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryptionMethod

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuExternalMethod",
		"custom",
		[]interface{}{type_, name, config},
		&returns,
	)

	return returns
}

// A method that is declared outside the stack, e.g. in the `TF_ENCRYPTION` environment variable, so it is referenced but not written.
//
// Returns: the method.
// Experimental.
func OpenTofuExternalMethod_FromEnvironment(type_ *string, name *string) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateOpenTofuExternalMethod_FromEnvironmentParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryptionMethod

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuExternalMethod",
		"fromEnvironment",
		[]interface{}{type_, name},
		&returns,
	)

	return returns
}

