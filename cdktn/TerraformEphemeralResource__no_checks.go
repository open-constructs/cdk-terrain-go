// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package cdktn

// Building without runtime type checking enabled, so all the below just return nil

func (t *jsiiProxy_TerraformEphemeralResource) validateAddDependsOnParameters(dependency ITerraformDependable) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateAddOverrideParameters(path *string, value interface{}) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetStringAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateOverrideLogicalIdParameters(newLogicalId *string) error {
	return nil
}

func (t *jsiiProxy_TerraformEphemeralResource) validateRegisterProviderFeatureUsageParameters(feature ProviderFeature) error {
	return nil
}

func validateTerraformEphemeralResource_IsConstructParameters(x interface{}) error {
	return nil
}

func validateTerraformEphemeralResource_IsTerraformElementParameters(x interface{}) error {
	return nil
}

func validateTerraformEphemeralResource_IsTerraformEphemeralResourceParameters(x interface{}) error {
	return nil
}

func (j *jsiiProxy_TerraformEphemeralResource) validateSetCountParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_TerraformEphemeralResource) validateSetLifecycleParameters(val *TerraformEphemeralResourceLifecycle) error {
	return nil
}

func validateNewTerraformEphemeralResourceParameters(scope constructs.Construct, id *string, config *TerraformEphemeralResourceConfig) error {
	return nil
}

