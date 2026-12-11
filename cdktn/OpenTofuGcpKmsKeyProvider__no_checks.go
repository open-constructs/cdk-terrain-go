// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package cdktn

// Building without runtime type checking enabled, so all the below just return nil

func validateOpenTofuGcpKmsKeyProvider_CustomParameters(type_ *string, name *string) error {
	return nil
}

func validateOpenTofuGcpKmsKeyProvider_FromEnvironmentParameters(type_ *string, name *string) error {
	return nil
}

func validateNewOpenTofuGcpKmsKeyProviderParameters(name *string, config *OpenTofuGcpKmsKeyProviderConfig) error {
	return nil
}

