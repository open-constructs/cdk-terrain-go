// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/open-constructs/cdk-terrain-go/cdktn/jsii"
)

// Leaves the data unencrypted, as a `fallback` while migrating existing state, or as `method` while removing encryption.
// Experimental.
type OpenTofuUnencryptedMethod interface {
	OpenTofuEncryptionMethod
	// The method's name.
	// Experimental.
	Name() *string
	// The method type, e.g. `aes_gcm`.
	// Experimental.
	Type() *string
}

// The jsii proxy struct for OpenTofuUnencryptedMethod
type jsiiProxy_OpenTofuUnencryptedMethod struct {
	jsiiProxy_OpenTofuEncryptionMethod
}

func (j *jsiiProxy_OpenTofuUnencryptedMethod) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuUnencryptedMethod) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}


// Experimental.
func NewOpenTofuUnencryptedMethod(name *string) OpenTofuUnencryptedMethod {
	_init_.Initialize()

	if err := validateNewOpenTofuUnencryptedMethodParameters(name); err != nil {
		panic(err)
	}
	j := jsiiProxy_OpenTofuUnencryptedMethod{}

	_jsii_.Create(
		"cdktn.OpenTofuUnencryptedMethod",
		[]interface{}{name},
		&j,
	)

	return &j
}

// Experimental.
func NewOpenTofuUnencryptedMethod_Override(o OpenTofuUnencryptedMethod, name *string) {
	_init_.Initialize()

	_jsii_.Create(
		"cdktn.OpenTofuUnencryptedMethod",
		[]interface{}{name},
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
func OpenTofuUnencryptedMethod_Custom(type_ *string, name *string, config *map[string]interface{}) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateOpenTofuUnencryptedMethod_CustomParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryptionMethod

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuUnencryptedMethod",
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
func OpenTofuUnencryptedMethod_FromEnvironment(type_ *string, name *string) OpenTofuEncryptionMethod {
	_init_.Initialize()

	if err := validateOpenTofuUnencryptedMethod_FromEnvironmentParameters(type_, name); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryptionMethod

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuUnencryptedMethod",
		"fromEnvironment",
		[]interface{}{type_, name},
		&returns,
	)

	return returns
}

