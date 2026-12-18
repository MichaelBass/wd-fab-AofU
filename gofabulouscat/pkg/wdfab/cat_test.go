package wdfab

import (
	"bytes"
	"encoding/gob"
	"testing"
)

func TestSessionStateLegacyRespondent(t *testing.T) {
	// Older saved sessions have no NeverWalks field. Their other flags must
	// survive decoding, and the new flag must default to false.
	type legacyRespondent struct {
		WheelChair    bool
		WalkingDevice bool
		Physical      bool
	}
	legacy := struct {
		SessionId  string
		Respondent legacyRespondent
		Excluded   []string
	}{
		SessionId:  "legacy-session",
		Respondent: legacyRespondent{WheelChair: true, Physical: true},
		Excluded:   []string{"already-excluded"},
	}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(legacy); err != nil {
		t.Fatal(err)
	}
	state, err := SessionStateByteUnmarshal(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if state.Respondent.NeverWalks || !state.Respondent.WheelChair || state.Respondent.WalkingDevice || !state.Respondent.Physical {
		t.Errorf("incorrect respondent after decoding legacy session: %+v", state.Respondent)
	}
	if state.SessionId != legacy.SessionId || len(state.Excluded) != 1 || state.Excluded[0] != "already-excluded" {
		t.Errorf("legacy session changed: %+v", state)
	}
}
