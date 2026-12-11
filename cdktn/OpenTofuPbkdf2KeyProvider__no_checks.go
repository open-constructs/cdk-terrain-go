// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package cdktn

// Building without runtime type checking enabled, so all the below just return nil

func validateOpenTofuPbkdf2KeyProvider_CustomParameters(type_ *string, name *string) error {
	return nil
}

func validateOpenTofuPbkdf2KeyProvider_FromEnvironmentParameters(type_ *string, name *string) error {
	return nil
}

func validateNewOpenTofuPbkdf2KeyProviderParameters(name *string, config *OpenTofuPbkdf2KeyProviderConfig) error {
	return nil
}

