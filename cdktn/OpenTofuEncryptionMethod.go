// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/open-constructs/cdk-terrain-go/cdktn/jsii"
)

// An encryption method for {@link OpenTofuEncryption }.
//
// The methods that the encryption's targets use are written to
// the `encryption` block, so they don't need to be added anywhere. Each method OpenTofu ships has its own class, such
// as {@link OpenTofuAesGcmMethod }.
// Experimental.
type OpenTofuEncryptionMethod interface {
	// The method's name.
	// Experimental.
	Name() *string
	// The method type, e.g. `aes_gcm`.
	// Experimental.
	Type() *string
}

// The jsii proxy struct for OpenTofuEncryptionMethod
type jsiiProxy_OpenTofuEncryptionMethod struct {
	_ byte // padding
}

func (j *jsiiProxy_OpenTofuEncryptionMethod) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuEncryptionMethod) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}


// Experimental.
func NewOpenTofuEncryptionMethod(type_ *string, name *string, config *map[string]interface{}) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateNewOpenTofuEncryptionMethodParameters(type_, name); err != nil {
		panic(err)
	}
	j := jsiiProxy_OpenTofuEncryptionMethod{}

	_jsii_.Create(
		"cdktn.OpenTofuEncryptionMethod",
		[]interface{}{type_, name, config},
		&j,
	)

	return &j
}

// Experimental.
func NewOpenTofuEncryptionMethod_Override(o OpenTofuEncryptionMethod, type_ *string, name *string, config *map[string]interface{}) {
	_init_.Initialize()

	_jsii_.Create(
		"cdktn.OpenTofuEncryptionMethod",
		[]interface{}{type_, name, config},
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
func OpenTofuEncryptionMethod_Custom(type_ *string, name *string, config *map[string]interface{}) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateOpenTofuEncryptionMethod_CustomParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryptionMethod

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuEncryptionMethod",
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
func OpenTofuEncryptionMethod_FromEnvironment(type_ *string, name *string) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateOpenTofuEncryptionMethod_FromEnvironmentParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryptionMethod

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuEncryptionMethod",
		"fromEnvironment",
		[]interface{}{type_, name},
		&returns,
	)

	return returns
}

