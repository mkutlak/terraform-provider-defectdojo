package provider

import (
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

// uniqueId returns a unique identifier for use in acceptance tests.
func uniqueId() string {
	return acctest.RandString(16)
}
