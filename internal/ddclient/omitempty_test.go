package ddclient

import (
	"encoding/json"
	"strings"
	"testing"
)

// DefectDojo clears a value when the request holds an explicit null.
// The regen-client target sets x-omitempty to keep unset fields out of the request.
// This test fails if a regenerated client writes an unset field as null.
func TestUnsetRequestFieldsAreOmitted(t *testing.T) {
	for _, body := range []any{ProductRequest{}, PatchedProductRequest{}, EngagementRequest{}} {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "null") {
			t.Errorf("%T writes an unset field as null: %s", body, b)
		}
	}
}
