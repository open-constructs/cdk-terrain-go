// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cdktn


// Experimental.
type TerraformResourceLifecycle struct {
	// Experimental.
	CreateBeforeDestroy *bool `field:"optional" json:"createBeforeDestroy" yaml:"createBeforeDestroy"`
	// When false, destroying or replacing the resource removes it from state and leaves the real object in place ("forget").
	//
	// Unlike `preventDestroy`,
	// which refuses to plan the destroy, the plan goes ahead. Removing the
	// resource from the configuration deletes it on Terraform and forgets it
	// on OpenTofu; use a `removed` block for that case.
	//
	// On OpenTofu, `cdktn destroy` reports a failure for a stack with such a
	// resource: `tofu destroy` exits 1 after forgetting an object.
	//
	// `false` requires Terraform 1.16.3 or OpenTofu 1.12.4, checked against
	// `targetVersions` at synth. Managed resources only: data sources reject
	// it at synth.
	// Default: true.
	//
	// Experimental.
	Destroy *bool `field:"optional" json:"destroy" yaml:"destroy"`
	// Experimental.
	IgnoreChanges interface{} `field:"optional" json:"ignoreChanges" yaml:"ignoreChanges"`
	// Experimental.
	Postcondition *[]*Postcondition `field:"optional" json:"postcondition" yaml:"postcondition"`
	// Experimental.
	Precondition *[]*Precondition `field:"optional" json:"precondition" yaml:"precondition"`
	// Experimental.
	PreventDestroy *bool `field:"optional" json:"preventDestroy" yaml:"preventDestroy"`
	// Experimental.
	ReplaceTriggeredBy *[]interface{} `field:"optional" json:"replaceTriggeredBy" yaml:"replaceTriggeredBy"`
}

