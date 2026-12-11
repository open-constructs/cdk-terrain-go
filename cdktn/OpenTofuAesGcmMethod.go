// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/open-constructs/cdk-terrain-go/cdktn/jsii"
)

// Encrypts with AES-GCM.
// Experimental.
type OpenTofuAesGcmMethod interface {
	OpenTofuEncryptionMethod
	// The method's name.
	// Experimental.
	Name() *string
	// The method type, e.g. `aes_gcm`.
	// Experimental.
	Type() *string
}

// The jsii proxy struct for OpenTofuAesGcmMethod
type jsiiProxy_OpenTofuAesGcmMethod struct {
	jsiiProxy_OpenTofuEncryptionMethod
}

func (j *jsiiProxy_OpenTofuAesGcmMethod) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuAesGcmMethod) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}


// Experimental.
func NewOpenTofuAesGcmMethod(name *string, config *OpenTofuAesGcmMethodConfig) OpenTofuAesGcmMethod {
	_init_.Initialize()

	if err := validateNewOpenTofuAesGcmMethodParameters(name, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_OpenTofuAesGcmMethod{}

	_jsii_.Create(
		"cdktn.OpenTofuAesGcmMethod",
		[]interface{}{name, config},
		&j,
	)

	return &j
}

// Experimental.
func NewOpenTofuAesGcmMethod_Override(o OpenTofuAesGcmMethod, name *string, config *OpenTofuAesGcmMethodConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"cdktn.OpenTofuAesGcmMethod",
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
func OpenTofuAesGcmMethod_Custom(type_ *string, name *string, config *map[string]interface{}) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateOpenTofuAesGcmMethod_CustomParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryptionMethod

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuAesGcmMethod",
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
func OpenTofuAesGcmMethod_FromEnvironment(type_ *string, name *string) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateOpenTofuAesGcmMethod_FromEnvironmentParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryptionMethod

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuAesGcmMethod",
		"fromEnvironment",
		[]interface{}{type_, name},
		&returns,
	)

	return returns
}

