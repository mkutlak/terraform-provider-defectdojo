package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccToolTypeResource(t *testing.T) {
	t.Parallel()
	name := fmt.Sprintf("test-%s", uniqueId())
	updatedName := fmt.Sprintf("updated-%s", uniqueId())
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroyed,
		Steps: []resource.TestStep{
			{
				Config: testAccToolTypeResourceConfig(name, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("defectdojo_tool_type.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
				},
			},
			{
				ResourceName:      "defectdojo_tool_type.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccToolTypeResourceConfig(updatedName, `description = "Tool type for acceptance tests"`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("defectdojo_tool_type.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("defectdojo_tool_type.test", tfjsonpath.New("description"), knownvalue.StringExact("Tool type for acceptance tests")),
				},
			},
			// Removing an attribute from the configuration clears it in DefectDojo.
			{
				Config: testAccToolTypeResourceConfig(updatedName, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("defectdojo_tool_type.test", tfjsonpath.New("description"), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccToolTypeResourceConfig(name, extra string) string {
	return fmt.Sprintf(`
provider "defectdojo" {}
resource "defectdojo_tool_type" "test" {
  name = %[1]q
  %[2]s
}
`, name, extra)
}
