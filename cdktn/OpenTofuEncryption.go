// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/open-constructs/cdk-terrain-go/cdktn/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/open-constructs/cdk-terrain-go/cdktn/internal"
)

// OpenTofu's state and plan encryption (`terraform { encryption { ... } }`) for the stack it is added to.
//
// The block is written to the stack's `settings.tofu.json` (`settings.tofu` with HCL output), which Terraform never
// reads, and needs `targetVersions.opentofu` to be `>=1.8.0` or narrower. Losing the key loses the state. Existing
// unencrypted state needs an `unencrypted` method as `fallback` to migrate.
// See: https://opentofu.org/docs/language/state/encryption/
//
// Experimental.
type OpenTofuEncryption interface {
	constructs.Construct
	// The tree node.
	// Experimental.
	Node() constructs.Node
	// How the stack's plan files are encrypted.
	// Experimental.
	Plan() *OpenTofuEncryptionTarget
	// Experimental.
	SetPlan(val *OpenTofuEncryptionTarget)
	// How the state that the stack's remote state data sources read is decrypted, unless a remote state source covers them.
	// Experimental.
	RemoteState() *OpenTofuEncryptionRemoteStateTarget
	// Experimental.
	SetRemoteState(val *OpenTofuEncryptionRemoteStateTarget)
	// How the stack's state is encrypted.
	// Experimental.
	State() *OpenTofuEncryptionTarget
	// Experimental.
	SetState(val *OpenTofuEncryptionTarget)
	// Decrypts the state of one remote state data source differently from `remoteState`.
	// Experimental.
	AddRemoteStateSource(source *OpenTofuEncryptionRemoteStateSource)
	// Returns a string representation of this construct.
	// Experimental.
	ToString() *string
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	// Experimental.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for OpenTofuEncryption
type jsiiProxy_OpenTofuEncryption struct {
	internal.Type__constructsConstruct
}

func (j *jsiiProxy_OpenTofuEncryption) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuEncryption) Plan() *OpenTofuEncryptionTarget {
	var returns *OpenTofuEncryptionTarget
	_jsii_.Get(
		j,
		"plan",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuEncryption) RemoteState() *OpenTofuEncryptionRemoteStateTarget {
	var returns *OpenTofuEncryptionRemoteStateTarget
	_jsii_.Get(
		j,
		"remoteState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_OpenTofuEncryption) State() *OpenTofuEncryptionTarget {
	var returns *OpenTofuEncryptionTarget
	_jsii_.Get(
		j,
		"state",
		&returns,
	)
	return returns
}


// Experimental.
func NewOpenTofuEncryption(scope constructs.Construct, id *string, config *OpenTofuEncryptionConfig) OpenTofuEncryption {
	_init_.Initialize()

	if err := validateNewOpenTofuEncryptionParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_OpenTofuEncryption{}

	_jsii_.Create(
		"cdktn.OpenTofuEncryption",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Experimental.
func NewOpenTofuEncryption_Override(o OpenTofuEncryption, scope constructs.Construct, id *string, config *OpenTofuEncryptionConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"cdktn.OpenTofuEncryption",
		[]interface{}{scope, id, config},
		o,
	)
}

func (j *jsiiProxy_OpenTofuEncryption)SetPlan(val *OpenTofuEncryptionTarget) {
	if err := j.validateSetPlanParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"plan",
		val,
	)
}

func (j *jsiiProxy_OpenTofuEncryption)SetRemoteState(val *OpenTofuEncryptionRemoteStateTarget) {
	if err := j.validateSetRemoteStateParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"remoteState",
		val,
	)
}

func (j *jsiiProxy_OpenTofuEncryption)SetState(val *OpenTofuEncryptionTarget) {
	if err := j.validateSetStateParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"state",
		val,
	)
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
// Experimental.
func OpenTofuEncryption_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateOpenTofuEncryption_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuEncryption",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given value is an OpenTofuEncryption.
//
// Returns: true if `x` is an OpenTofuEncryption.
// Experimental.
func OpenTofuEncryption_IsOpenTofuEncryption(x interface{}) *bool {
	_init_.Initialize()

	if err := validateOpenTofuEncryption_IsOpenTofuEncryptionParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuEncryption",
		"isOpenTofuEncryption",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Encrypts the stack's state and plan files with AES-GCM, and decrypts remote state the same way, e.g. for stacks that share a passphrase.
//
// Unless `migrateFromUnencrypted` is set, remote state has no unencrypted fallback, so OpenTofu fails to read any
// unencrypted remote state the stack uses, including data sources for state that cdktn doesn't manage. Decrypt
// those differently with {@link addRemoteStateSource}.
//
// Returns: the encryption.
// Experimental.
func OpenTofuEncryption_WithKeys(scope constructs.Construct, id *string, options *OpenTofuEncryptionWithKeysOptions) OpenTofuEncryption {
	_init_.Initialize()

	if err := validateOpenTofuEncryption_WithKeysParameters(scope, id, options); err != nil {
		panic(err)
	}
	var returns OpenTofuEncryption

	_jsii_.StaticInvoke(
		"cdktn.OpenTofuEncryption",
		"withKeys",
		[]interface{}{scope, id, options},
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OpenTofuEncryption) AddRemoteStateSource(source *OpenTofuEncryptionRemoteStateSource) {
	if err := o.validateAddRemoteStateSourceParameters(source); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		o,
		"addRemoteStateSource",
		[]interface{}{source},
	)
}

func (o *jsiiProxy_OpenTofuEncryption) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		o,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (o *jsiiProxy_OpenTofuEncryption) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		o,
		"with",
		args,
		&returns,
	)

	return returns
}

