package handlers

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/CC-RMD-EpiBio/gofabulouscat/config"
	"github.com/CC-RMD-EpiBio/gofabulouscat/pkg/wdfab"
	"github.com/CC-RMD-EpiBio/gofluttercat/backend-golang/pkg/irtcat"
	"github.com/dgraph-io/badger/v4"
)

func TestSessionNeverWalks(t *testing.T) {
	// Use a synthetic bank so this test never loads the versioned JSON files.
	scale := irtcat.Scale{Name: "BM", Scale: 1}
	walkingItems := []string{"PD167", "PD459", "PDR070", "PD465"}
	var items []*irtcat.Item
	for _, name := range append(slices.Clone(walkingItems), "PD462") {
		item := &irtcat.Item{
			Name: name,
			ScaleLoadings: map[string]irtcat.Calibration{
				"BM": {Discrimination: 1, Difficulties: []float64{-1, 0, 1}},
			},
			ScoredValues: []int{1, 2, 3, 4},
		}
		if slices.Contains(walkingItems, name) {
			item.Diff.Excluded = map[string]any{"nw": true, "wd": 2}
		}
		items = append(items, item)
	}
	model := irtcat.NewGRM(items, scale)
	models := wdfab.WdFabIrtModels{
		Physical:  map[string]*irtcat.GradedResponseModel{"BM": &model},
		ScaleInfo: map[string]map[string]irtcat.Scale{"pf": {"BM": scale}},
	}
	cases := []struct {
		name          string
		body          string
		neverWalks    bool
		wheelchair    bool
		walkingDevice bool
	}{
		{"never walks, no walking aid", `{"physical":true,"wheelchair":true,"neverwalks":true,"walkingdevice":false}`, true, true, false},
		{"never walks, walking aid flag set", `{"physical":true,"wheelchair":true,"neverwalks":true,"walkingdevice":true}`, true, true, true},
		{"never walks without wheelchair flag", `{"physical":true,"neverwalks":true}`, true, false, false},
		{"occasional wheelchair use", `{"physical":true,"wheelchair":true,"neverwalks":false}`, false, true, false},
		{"wheelchair and walking aid use", `{"physical":true,"wheelchair":true,"walkingdevice":true}`, false, true, true},
		{"legacy request omits neverwalks", `{"physical":true,"wheelchair":true}`, false, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := badger.Open(badger.DefaultOptions("").WithInMemory(true).WithLogger(nil))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			ctx := context.Background()
			sh := NewSessionHandler(ctx, db, models, config.CatConfig{ExpirationHours: 24}, "")
			var input NewSessionInput
			if err := json.Unmarshal([]byte(tc.body), &input); err != nil {
				t.Fatal(err)
			}
			var created NewSessionOutput
			if err := sh.NewSessionHandlerIo(ctx, input, &created); err != nil {
				t.Fatal(err)
			}
			// Loading from Badger also exercises the gob serialization round trip.
			stored, err := wdfab.SessionStateFromId([]byte(created.Sid), db, &ctx)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Respondent.NeverWalks != tc.neverWalks || stored.Respondent.WheelChair != tc.wheelchair || stored.Respondent.WalkingDevice != tc.walkingDevice {
				t.Errorf("stored flags: %+v", stored.Respondent)
			}
			for _, item := range walkingItems {
				wantExcluded := tc.neverWalks || tc.walkingDevice
				if excluded := slices.Contains(stored.Excluded, item); excluded != wantExcluded {
					t.Errorf("%s excluded = %t, want %t", item, excluded, wantExcluded)
				}
			}
			respondentJSON, err := json.Marshal(stored.Respondent)
			if err != nil {
				t.Fatal(err)
			}
			assertNeverWalksJSON(t, respondentJSON, "neverwalks", tc.neverWalks)

			ch := NewCatHandlerHelper(db, models, &ctx, nil)
			if tc.neverWalks || tc.walkingDevice {
				var next nextScaleItemOutput
				if err := ch.NextScaleItemIo(ctx, nextScaleItemInput{Sid: created.Sid, Scale: "BM"}, &next); err != nil {
					t.Fatal(err)
				}
				if next.Name != "PD462" {
					t.Fatalf("selected %s, want the only applicable item PD462", next.Name)
				}
			}
			var posted postResponseOutput
			if err := ch.PostResponseIo(ctx, postResponseInput{Sid: created.Sid, ItemName: "PD462", Value: 2, Scale: "BM", Domain: "pf"}, &posted); err != nil {
				t.Fatal(err)
			}
			postedJSON, err := json.Marshal(posted)
			if err != nil {
				t.Fatal(err)
			}
			assertNeverWalksJSON(t, postedJSON, "session.neverwalks", tc.neverWalks)
			var summary getSessionOutput
			if err := sh.GetSessionSummaryIo(ctx, getSessionInput{Sid: created.Sid}, &summary); err != nil {
				t.Fatal(err)
			}
			summaryJSON, err := json.Marshal(summary)
			if err != nil {
				t.Fatal(err)
			}
			assertNeverWalksJSON(t, summaryJSON, "session.neverwalks", tc.neverWalks)
		})
	}
}

func assertNeverWalksJSON(t *testing.T, data []byte, path string, want bool) {
	t.Helper()
	var decoded struct {
		NeverWalks *bool `json:"neverwalks"`
		Session    struct {
			NeverWalks *bool `json:"neverwalks"`
		} `json:"session"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	got := decoded.NeverWalks
	if path == "session.neverwalks" {
		got = decoded.Session.NeverWalks
	}
	if got == nil || *got != want {
		t.Errorf("%s must be present and equal %t: %s", path, want, data)
	}
}
