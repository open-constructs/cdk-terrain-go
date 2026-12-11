// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

//go:build !no_runtime_type_checking

package cdktn

import (
	"fmt"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/constructs-go/constructs/v10"
)

func (o *jsiiProxy_OpenTofuEncryption) validateAddRemoteStateSourceParameters(source *OpenTofuEncryptionRemoteStateSource) error {
	if source == nil {
		return fmt.Errorf("parameter source is required, but nil was provided")
	}
	if err := _jsii_.ValidateStruct(source, func() string { return "parameter source" }); err != nil {
		return err
	}

	return nil
}

func validateOpenTofuEncryption_IsConstructParameters(x interface{}) error {
	if x == nil {
		return fmt.Errorf("parameter x is required, but nil was provided")
	}

	return nil
}

func validateOpenTofuEncryption_IsOpenTofuEncryptionParameters(x interface{}) error {
	if x == nil {
		return fmt.Errorf("parameter x is required, but nil was provided")
	}

	return nil
}

func validateOpenTofuEncryption_WithKeysParameters(scope constructs.Construct, id *string, options *OpenTofuEncryptionWithKeysOptions) error {
	if scope == nil {
		return fmt.Errorf("parameter scope is required, but nil was provided")
	}

	if id == nil {
		return fmt.Errorf("parameter id is required, but nil was provided")
	}

	if options == nil {
		return fmt.Errorf("parameter options is required, but nil was provided")
	}
	if err := _jsii_.ValidateStruct(options, func() string { return "parameter options" }); err != nil {
		return err
	}

	return nil
}

func (j *jsiiProxy_OpenTofuEncryption) validateSetPlanParameters(val *OpenTofuEncryptionTarget) error {
	if err := _jsii_.ValidateStruct(val, func() string { return "parameter val" }); err != nil {
		return err
	}

	return nil
}

func (j *jsiiProxy_OpenTofuEncryption) validateSetRemoteStateParameters(val *OpenTofuEncryptionRemoteStateTarget) error {
	if err := _jsii_.ValidateStruct(val, func() string { return "parameter val" }); err != nil {
		return err
	}

	return nil
}

func (j *jsiiProxy_OpenTofuEncryption) validateSetStateParameters(val *OpenTofuEncryptionTarget) error {
	if err := _jsii_.ValidateStruct(val, func() string { return "parameter val" }); err != nil {
		return err
	}

	return nil
}

func validateNewOpenTofuEncryptionParameters(scope constructs.Construct, id *string, config *OpenTofuEncryptionConfig) error {
	if scope == nil {
		return fmt.Errorf("parameter scope is required, but nil was provided")
	}

	if id == nil {
		return fmt.Errorf("parameter id is required, but nil was provided")
	}

	if err := _jsii_.ValidateStruct(config, func() string { return "parameter config" }); err != nil {
		return err
	}

	return nil
}

