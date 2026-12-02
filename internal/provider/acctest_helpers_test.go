package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

// uniqueId returns a unique identifier for use in acceptance tests.
func uniqueId() string {
	return acctest.RandString(16)
}

// failOnDiagErrors returns empty diagnostics. The test fails at cleanup if they then hold an error.
func failOnDiagErrors(t *testing.T) *diag.Diagnostics {
	t.Helper()
	diags := &diag.Diagnostics{}
	t.Cleanup(func() {
		if diags.HasError() {
			t.Errorf("unexpected diagnostics: %v", *diags)
		}
	})
	return diags
}
