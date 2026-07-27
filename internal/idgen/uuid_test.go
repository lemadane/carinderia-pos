package idgen

import (
	"regexp"
	"testing"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestGenerateUUID(t *testing.T) {
	for i := 0; i < 100; i++ {
		id, err := GenerateUUID()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !uuidRegex.MatchString(id) {
			t.Errorf("UUID %q does not match RFC 4122 v4 pattern", id)
		}
	}
}
