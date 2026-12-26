package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
)

// Only load known H1630 effects from the model catalog. The HTTP API accepts
// their names, never arbitrary packet data. Loaded once before starting the hub.
type naturalScene struct {
	Mode   string `json:"mode"`
	Cloud  bool   `json:"cloud,omitempty"`
	Name   string `json:"name"`
	Code   uint16 `json:"-"`
	params []byte
}

var naturalScenes []naturalScene

func naturalChoices() []naturalScene {
	return []naturalScene{
		{Mode: "natural_wave", Name: "Wave", Code: 21926},
		{Mode: "natural_fire", Name: "Fire", Code: 21961},
		{Mode: "natural_cherry_blossoms", Name: "Cherry blossoms", Code: 21929},
		{Mode: "natural_forest", Name: "Forest", Code: 21963},
		{Mode: "natural_waterfall", Name: "Waterfall", Code: 21973},
		{Mode: "natural_rainforest", Name: "Rainforest", Code: 21974},
	}
}

func loadNatural(path string) ([]naturalScene, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var catalog struct {
		Data struct {
			Categories []struct {
				CategoryName string
				Scenes       []struct {
					SceneName    string
					LightEffects []struct {
						SceneCode   uint16
						ScenceParam string
					}
				}
			}
		}
	}
	if err = json.Unmarshal(data, &catalog); err != nil {
		return nil, err
	}
	wanted := naturalChoices()
	for i, s := range wanted {
		for _, cat := range catalog.Data.Categories {
			if cat.CategoryName != "Natural" {
				continue
			}
			for _, item := range cat.Scenes {
				if item.SceneName != s.Name {
					continue
				}
				if wanted[i].params != nil || len(item.LightEffects) != 1 || item.LightEffects[0].SceneCode != s.Code {
					return nil, fmt.Errorf("unexpected H1630 catalog entry for %s", s.Name)
				}
				b, e := base64.StdEncoding.DecodeString(item.LightEffects[0].ScenceParam)
				if e != nil || len(b) == 0 || len(b) > 128 {
					return nil, fmt.Errorf("invalid scene settings for %s", s.Name)
				}
				wanted[i].params = b
			}
		}
		if wanted[i].params == nil {
			return nil, fmt.Errorf("missing H1630 scene %s", s.Name)
		}
	}
	return wanted, nil
}

func findNatural(mode string) (naturalScene, bool) {
	for _, s := range naturalScenes {
		if s.Mode == mode {
			return s, true
		}
	}
	return naturalScene{}, false
}

// The first parameter frame has 14 data bytes, continuations have 17.
// The last index is 0xff. A final command selects the little-endian scene ID.
// Protocol reference: github.com/wez/govee2mqtt/blob/main/src/ble.rs
func sceneCommands(mode string) []string {
	scene, ok := findNatural(mode)
	if !ok {
		return []string{nativePacket(mode)}
	}
	return encodeScene(scene.Code, scene.params)
}
func encodeScene(code uint16, params []byte) []string {
	var commands []string
	count := 1 + (max(0, len(params)-14)+16)/17
	for i := 0; len(params) > 0; i++ {
		var b [19]byte
		b[0], b[1] = 0xa3, byte(i)
		off := 2
		if i == 0 {
			b[2], b[3], b[4] = 1, byte(count), 2
			off = 5
		}
		if i == count-1 {
			b[1] = 0xff
		}
		n := copy(b[off:], params)
		params = params[n:]
		commands = append(commands, encode(b[:]))
	}
	var selectScene [19]byte
	copy(selectScene[:], []byte{0x33, 5, 4, byte(code), byte(code >> 8)})
	return append(commands, encode(selectScene[:]))
}
