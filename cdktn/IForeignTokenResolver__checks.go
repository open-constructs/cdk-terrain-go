// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

//go:build !no_runtime_type_checking

package cdktn

import (
	"fmt"
)

func (i *jsiiProxy_IForeignTokenResolver) validateClaimsListParameters(value *[]interface{}) error {
	if value == nil {
		return fmt.Errorf("parameter value is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IForeignTokenResolver) validateClaimsNumberParameters(value *float64) error {
	if value == nil {
		return fmt.Errorf("parameter value is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IForeignTokenResolver) validateClaimsStringParameters(value *string) error {
	if value == nil {
		return fmt.Errorf("parameter value is required, but nil was provided")
	}

	return nil
}

func (i *jsiiProxy_IForeignTokenResolver) validateResolveParameters(value interface{}, context IResolveContext) error {
	if value == nil {
		return fmt.Errorf("parameter value is required, but nil was provided")
	}

	if context == nil {
		return fmt.Errorf("parameter context is required, but nil was provided")
	}

	return nil
}

