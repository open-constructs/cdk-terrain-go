// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package cdktn

// Building without runtime type checking enabled, so all the below just return nil

func (i *jsiiProxy_IForeignTokenResolver) validateClaimsListParameters(value *[]interface{}) error {
	return nil
}

func (i *jsiiProxy_IForeignTokenResolver) validateClaimsNumberParameters(value *float64) error {
	return nil
}

func (i *jsiiProxy_IForeignTokenResolver) validateClaimsStringParameters(value *string) error {
	return nil
}

func (i *jsiiProxy_IForeignTokenResolver) validateResolveParameters(value interface{}, context IResolveContext) error {
	return nil
}

