package wdfab

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/CC-RMD-EpiBio/gofluttercat/backend-golang/pkg/irtcat"
)

type recordingFS struct {
	fs.FS
	opened []string
}

func (f *recordingFS) Open(name string) (fs.File, error) {
	f.opened = append(f.opened, name)
	return f.FS.Open(name)
}

func TestLoadItemsConfiguredScales(t *testing.T) {
	// Synthetic files only: the versioned banks are not loaded by these tests.
	files := fstest.MapFS{
		"test/items/pf/BM/mobility.json":   {Data: []byte(`{"item":"mobility","question":"Walk?","diff":{"excluded":{"nw":true}}}`)},
		"test/items/pf/BM/notes.txt":       {Data: []byte("not an item")},
		"test/items/pf/WC/wheelchair.json": {Data: []byte(`{"item":"wheelchair","question":"Move your wheelchair?","diff":{"required":{"wc":2}}}`)},
		"test/items/bh/CC/cognition.json":  {Data: []byte(`{"item":"cognition","question":"Think?","diff":{}}`)},
	}
	scales := map[string]map[string]irtcat.Scale{
		"pf": {"BM": {Name: "BM"}},
		"bh": {"CC": {Name: "CC"}},
	}
	data := &recordingFS{FS: files}
	items, err := loadItems(data, "test", scales)
	if err != nil {
		t.Fatal(err)
	}
	if len(items["pf"]) != 1 || len(items["pf"]["BM"]) != 1 || items["pf"]["BM"][0].Name != "mobility" {
		t.Fatalf("unexpected physical items: %v", items["pf"])
	}
	if len(items["bh"]) != 1 || len(items["bh"]["CC"]) != 1 || items["bh"]["CC"][0].Name != "cognition" {
		t.Fatalf("unexpected mental items: %v", items["bh"])
	}
	for _, name := range data.opened {
		if strings.Contains(name, "/WC") {
			t.Errorf("unconfigured WC directory was accessed: %s", name)
		}
	}
	// A version that explicitly configures WC can still load it.
	scales["pf"]["WC"] = irtcat.Scale{Name: "WC"}
	items, err = loadItems(files, "test", scales)
	if err != nil {
		t.Fatal(err)
	}
	if len(items["pf"]["WC"]) != 1 || items["pf"]["WC"][0].Name != "wheelchair" {
		t.Fatal("configured WC items were not loaded")
	}
}

func TestLoadItemsMissingConfiguredScale(t *testing.T) {
	_, err := loadItems(fstest.MapFS{}, "test", map[string]map[string]irtcat.Scale{
		"pf": {"BM": {Name: "BM"}},
	})
	if err == nil {
		t.Fatal("missing configured scale must return an error")
	}
}
