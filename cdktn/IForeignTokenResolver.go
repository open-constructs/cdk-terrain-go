// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// Lets cdktn resolve tokens that were created by another token system, for example the tokens of aws-cdk-lib when both libraries share one construct tree.
//
// `claimsString`, `claimsNumber` and `claimsList` must be cheap, side effect
// free predicates that return true only for values holding a marker of the
// foreign system. `resolve` translates a claimed value into a value cdktn can
// resolve itself (a cdktn token, or a string mixing cdktn tokens and
// literals), which cdktn then resolves as usual. Literal text of a claimed
// string must be preserved. Returning the claimed value unchanged is allowed;
// it is then left as is. For a list, unchanged means the same array
// reference: an equal copy counts as a translation.
//
// `resolve` must be stable: for the same foreign token it must return the same
// cdktn token object on every call, across resolve passes (memoize it).
// Cross-stack references are recorded on the token instance during the
// preparing pass; a resolver returning a fresh token each time silently
// renders the local address instead of the remote state reference. A
// translation that is itself still claimed is translated again; each
// translation counts towards the resolve depth limit, so a cycle throws a
// circular reference error.
// Experimental.
type IForeignTokenResolver interface {
	// Whether the list (of strings or numbers) is, or contains, an encoded foreign list token.
	// Experimental.
	ClaimsList(value *[]interface{}) *bool
	// Whether the number is an encoded foreign token.
	// Experimental.
	ClaimsNumber(value *float64) *bool
	// Whether the string contains foreign token markers.
	// Experimental.
	ClaimsString(value *string) *bool
	// Translate a claimed string, number or list into a cdktn value.
	// Experimental.
	Resolve(value interface{}, context IResolveContext) interface{}
}

// The jsii proxy for IForeignTokenResolver
type jsiiProxy_IForeignTokenResolver struct {
	_ byte // padding
}

func (i *jsiiProxy_IForeignTokenResolver) ClaimsList(value *[]interface{}) *bool {
	if err := i.validateClaimsListParameters(value); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		i,
		"claimsList",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IForeignTokenResolver) ClaimsNumber(value *float64) *bool {
	if err := i.validateClaimsNumberParameters(value); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		i,
		"claimsNumber",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IForeignTokenResolver) ClaimsString(value *string) *bool {
	if err := i.validateClaimsStringParameters(value); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		i,
		"claimsString",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IForeignTokenResolver) Resolve(value interface{}, context IResolveContext) interface{} {
	if err := i.validateResolveParameters(value, context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		i,
		"resolve",
		[]interface{}{value, context},
		&returns,
	)

	return returns
}

