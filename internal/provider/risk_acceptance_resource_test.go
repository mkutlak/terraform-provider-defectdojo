package provider

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccRiskAcceptanceResource(t *testing.T) {
	t.Parallel()
	findingId := testAccSeedRiskAcceptanceFinding(t)
	name := fmt.Sprintf("test-%s", uniqueId())
	updatedName := fmt.Sprintf("updated-%s", uniqueId())
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroyed,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccRiskAcceptanceResourceConfig(name, findingId, "security-team"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("defectdojo_risk_acceptance.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("defectdojo_risk_acceptance.test", tfjsonpath.New("accepted_by"), knownvalue.StringExact("security-team")),
					statecheck.ExpectKnownValue("defectdojo_risk_acceptance.test", tfjsonpath.New("accepted_findings"),
						knownvalue.SetExact([]knownvalue.Check{knownvalue.Int64Exact(int64(findingId))})),
				},
				Check: resource.TestCheckResourceAttrPair("defectdojo_risk_acceptance.test", "owner", "data.defectdojo_user_profile.me", "id"),
			},
			// ImportState testing
			{
				ResourceName:      "defectdojo_risk_acceptance.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccRiskAcceptanceResourceConfig(updatedName, findingId, "risk-board"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("defectdojo_risk_acceptance.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("defectdojo_risk_acceptance.test", tfjsonpath.New("accepted_by"), knownvalue.StringExact("risk-board")),
				},
			},
		},
	})
}

// testAccSeedRiskAcceptanceFinding seeds a finding through the live API. A risk acceptance needs at least one finding.
func testAccSeedRiskAcceptanceFinding(t *testing.T) int {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance test skipped unless TF_ACC is set (test seeds data via the live API)")
	}
	testAccPreCheck(t)

	ctx := context.Background()
	client, err := testAccClient(ctx)
	if err != nil {
		t.Fatalf("could not build API client for test seeding: %v", err)
	}
	return seedFinding(t, ctx, client, "tf-acc-risk-acceptance")
}

func testAccRiskAcceptanceResourceConfig(name string, findingId int, acceptedBy string) string {
	return fmt.Sprintf(`
provider "defectdojo" {}
data "defectdojo_user_profile" "me" {}
resource "defectdojo_risk_acceptance" "test" {
  name              = %[1]q
  owner             = data.defectdojo_user_profile.me.id
  accepted_findings = [%[2]d]
  accepted_by       = %[3]q
  decision          = "A"
}
`, name, findingId, acceptedBy)
}
