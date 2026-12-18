package wdfab

import (
	"fmt"
	"slices"
	"testing"

	"github.com/CC-RMD-EpiBio/gofluttercat/backend-golang/pkg/irtcat"
)

// These fixtures exercise display rules without loading the versioned banks.
func TestGetExclusionsForRespondentNeverWalks(t *testing.T) {
	items := []*irtcat.Item{
		{Name: "PD167", Diff: irtcat.Diff{Excluded: map[string]any{"nw": true, "wd": 2}}},
		{Name: "PD459", Diff: irtcat.Diff{Excluded: map[string]any{"nw": true, "wd": 2}}},
		{Name: "PDR070", Diff: irtcat.Diff{Excluded: map[string]any{"nw": true, "wd": 2}}},
		{Name: "PD465", Diff: irtcat.Diff{Excluded: map[string]any{"nw": true, "wd": 2}}},
		{Name: "neverwalks-only", Diff: irtcat.Diff{Excluded: map[string]any{"nw": true}}},
		{Name: "PD462"},
		{Name: "PDR016"},
		{Name: "PD456", Diff: irtcat.Diff{Excluded: map[string]any{"wd": 2}}},
		{Name: "PD436"},
		{Name: "PD437"},
		{Name: "excludes-wheelchair", Diff: irtcat.Diff{Excluded: map[string]any{"wc": 2}}},
		{Name: "requires-wc", Diff: irtcat.Diff{Required: map[string]any{"wc": 2}}},
		{Name: "requires-wheelchair", Diff: irtcat.Diff{Required: map[string]any{"wheelchair": 2}}},
		{Name: "PD158B", Diff: irtcat.Diff{Required: map[string]any{"wd": 2}, Excluded: map[string]any{"nw": true}}},
		{Name: "PD159B", Diff: irtcat.Diff{Required: map[string]any{"wd": 2}, Excluded: map[string]any{"nw": true}}},
		{Name: "walking-aid-item", Diff: irtcat.Diff{Required: map[string]any{"wd": 2}}},
		{Name: "car-item", Diff: irtcat.Diff{Required: map[string]any{"car": 0}}},
	}
	models := WdFabIrtModels{Physical: map[string]*irtcat.GradedResponseModel{
		"BM": {Items: items},
	}}
	for _, neverWalks := range []bool{false, true} {
		for _, wheelchair := range []bool{false, true} {
			for _, walkingDevice := range []bool{false, true} {
				name := fmt.Sprintf("neverwalks=%t/wheelchair=%t/walkingdevice=%t", neverWalks, wheelchair, walkingDevice)
				t.Run(name, func(t *testing.T) {
					r := Respondent{Physical: true, Car: true, NeverWalks: neverWalks, WheelChair: wheelchair, WalkingDevice: walkingDevice}
					got := models.GetExclusionsForRespondent(r)
					want := map[string]bool{
						"PD167":               neverWalks || walkingDevice,
						"PD459":               neverWalks || walkingDevice,
						"PDR070":              neverWalks || walkingDevice,
						"PD465":               neverWalks || walkingDevice,
						"neverwalks-only":     neverWalks,
						"PD462":               false,
						"PDR016":              false,
						"PD456":               walkingDevice,
						"PD436":               false,
						"PD437":               false,
						"excludes-wheelchair": wheelchair,
						"requires-wc":         !wheelchair,
						"requires-wheelchair": !wheelchair,
						"PD158B":              neverWalks || !walkingDevice,
						"PD159B":              neverWalks || !walkingDevice,
						"walking-aid-item":    !walkingDevice,
						"car-item":            false,
					}
					for item, excluded := range want {
						if actual := slices.Contains(got, item); actual != excluded {
							t.Errorf("%s excluded = %t, want %t; exclusions: %v", item, actual, excluded, got)
						}
					}
					// Multiple matching rules must not duplicate an item.
					unique := make(map[string]bool)
					for _, item := range got {
						if unique[item] {
							t.Errorf("duplicate exclusion: %s", item)
						}
						unique[item] = true
					}
					r.Physical = false
					if got := models.GetExclusionsForRespondent(r); len(got) != 0 {
						t.Errorf("physical domain disabled: exclusions = %v", got)
					}
				})
			}
		}
	}
}

func TestGetExclusionsForRespondentCar(t *testing.T) {
	models := WdFabIrtModels{Physical: map[string]*irtcat.GradedResponseModel{
		"CM": {Items: []*irtcat.Item{
			{Name: "driving", Diff: irtcat.Diff{Required: map[string]any{"car": 0}}},
			{Name: "fare-card", Diff: irtcat.Diff{Required: map[string]any{"pt": 0}}},
			{Name: "grocery-cart"},
			{Name: "carrying"},
		}},
	}}
	for _, car := range []bool{false, true} {
		got := models.GetExclusionsForRespondent(Respondent{Physical: true, Car: car, Transit: true})
		if slices.Contains(got, "driving") == car {
			t.Errorf("car=%t: driving exclusion incorrect: %v", car, got)
		}
		for _, name := range []string{"fare-card", "grocery-cart", "carrying"} {
			if slices.Contains(got, name) {
				t.Errorf("car=%t: unrelated task %s excluded", car, name)
			}
		}
	}
}
