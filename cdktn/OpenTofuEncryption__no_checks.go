// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package cdktn

// Building without runtime type checking enabled, so all the below just return nil

func (o *jsiiProxy_OpenTofuEncryption) validateAddRemoteStateSourceParameters(source *OpenTofuEncryptionRemoteStateSource) error {
	return nil
}

func validateOpenTofuEncryption_IsConstructParameters(x interface{}) error {
	return nil
}

func validateOpenTofuEncryption_IsOpenTofuEncryptionParameters(x interface{}) error {
	return nil
}

func validateOpenTofuEncryption_WithKeysParameters(scope constructs.Construct, id *string, options *OpenTofuEncryptionWithKeysOptions) error {
	return nil
}

func (j *jsiiProxy_OpenTofuEncryption) validateSetPlanParameters(val *OpenTofuEncryptionTarget) error {
	return nil
}

func (j *jsiiProxy_OpenTofuEncryption) validateSetRemoteStateParameters(val *OpenTofuEncryptionRemoteStateTarget) error {
	return nil
}

func (j *jsiiProxy_OpenTofuEncryption) validateSetStateParameters(val *OpenTofuEncryptionTarget) error {
	return nil
}

func validateNewOpenTofuEncryptionParameters(scope constructs.Construct, id *string, config *OpenTofuEncryptionConfig) error {
	return nil
}

