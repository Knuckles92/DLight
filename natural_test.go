package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestSceneFrames(t *testing.T) {
	for _, tc := range []struct{ size, frames int }{{0, 0}, {1, 1}, {14, 1}, {15, 2}, {31, 2}, {32, 3}, {100, 7}, {128, 8}} {
		t.Run(fmt.Sprint(tc.size), func(t *testing.T) {
			raw := make([]byte, tc.size)
			for i := range raw {
				raw[i] = byte(i + 1)
			}
			packets := encodeScene(0x55a6, raw)
			if len(packets) != tc.frames+1 {
				t.Fatalf("frame count %d", len(packets))
			}
			var recovered []byte
			for i, p := range packets {
				b, err := base64.StdEncoding.DecodeString(p)
				if err != nil || len(b) != 20 {
					t.Fatalf("bad frame %d", i)
				}
				var sum byte
				for _, v := range b {
					sum ^= v
				}
				if sum != 0 {
					t.Fatalf("checksum %d", i)
				}
				if i == tc.frames {
					if !bytes.Equal(b[:5], []byte{0x33, 5, 4, 0xa6, 0x55}) || !bytes.Equal(b[5:19], make([]byte, 14)) {
						t.Fatalf("selector %x", b)
					}
					break
				}
				index := byte(i)
				if i == tc.frames-1 {
					index = 0xff
				}
				if b[0] != 0xa3 || b[1] != index {
					t.Fatalf("index %x", b[:2])
				}
				offset := 2
				if i == 0 {
					if !bytes.Equal(b[2:5], []byte{1, byte(tc.frames), 2}) {
						t.Fatal("header")
					}
					offset = 5
				}
				recovered = append(recovered, b[offset:19]...)
			}
			if !bytes.Equal(recovered[:tc.size], raw) || !bytes.Equal(recovered[tc.size:], make([]byte, len(recovered)-tc.size)) {
				t.Fatal("data or padding")
			}
		})
	}
	if got := sceneCommands("rainbow"); len(got) != 1 || got[0] != nativePacket("rainbow") {
		t.Fatal("legacy rainbow")
	}
}

func TestNaturalCatalog(t *testing.T) {
	prev := naturalScenes
	defer func() { naturalScenes = prev }()
	naturalScenes = nil
	l := Look{Mode: "natural_wave"}
	if l.valid() == nil || l.native() {
		t.Fatal("unloaded scene accepted")
	}
	f := filepath.Join(t.TempDir(), "catalog.json")
	var rows []obj
	for i, name := range []string{"Wave", "Fire", "Cherry blossoms", "Forest", "Waterfall", "Rainforest"} {
		rows = append(rows, obj{"sceneName": name, "lightEffects": []obj{{"sceneCode": []int{21926, 21961, 21929, 21963, 21973, 21974}[i], "scenceParam": "AQIDBA=="}}})
	}
	write := func() {
		data, err := json.Marshal(obj{"data": obj{"categories": []obj{{"categoryName": "Natural", "scenes": rows}}}})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(f, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write()
	var err error
	naturalScenes, err = loadNatural(f)
	if err != nil || len(naturalScenes) != 6 {
		t.Fatalf("catalog %v", err)
	}
	if l.valid() != nil || !l.native() || len(sceneCommands(l.Mode)) != 2 {
		t.Fatal("wave disabled")
	}
	if (Look{Mode: "natural_arbitrary"}).valid() == nil {
		t.Fatal("unknown scene accepted")
	}
	rows[0]["lightEffects"] = []obj{{"sceneCode": 21961, "scenceParam": "AQIDBA=="}}
	write()
	if _, err := loadNatural(f); err == nil {
		t.Fatal("mismatched code accepted")
	}
	rows[0]["lightEffects"] = []obj{{"sceneCode": 21926, "scenceParam": "!!"}}
	write()
	if _, err := loadNatural(f); err == nil {
		t.Fatal("bad parameter accepted")
	}
}

func TestNaturePack(t *testing.T) {
	data, err := os.ReadFile("examples/natural-scenes.json")
	if err != nil {
		t.Fatal(err)
	}
	var entries []Item
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&entries); err != nil || len(entries) != 6 {
		t.Fatal("invalid Nature scene pack", err)
	}
	ids := map[string]bool{}
	for _, entry := range entries {
		if ids[entry.ID] || entry.Kind != "scene" || entry.Mode != "animation" || entry.Brightness != 0 || len(entry.IDs) > 0 || !entry.valid() {
			t.Fatal(entry.Name)
		}
		ids[entry.ID] = true
		changed := false
		first := entry.frame(0)
		for n := 1; n <= 600; n++ {
			if entry.frame(float64(n)/10) != first {
				changed = true
			}
		}
		if !changed {
			t.Errorf("%s never changes", entry.Name)
		}
	}
}
