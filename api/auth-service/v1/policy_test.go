package v1

import (
	"encoding/json"
	"testing"
)

func TestPolicy(t *testing.T) {
	p := &Policy{
		Subject:      Subject{Type: SubjectUser, ID: "USER_ID"},
		Object:       Object{Type: ObjectIndicator, ID: "INDICATOR_ID"},
		Action:       ActionRead,
		PolicyEffect: PolicyAllow,
	}

	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		t.Log(err)
		return
	}
	t.Logf("policy: %s", b)
}
