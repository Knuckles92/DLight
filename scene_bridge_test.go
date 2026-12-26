package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSceneBridge(t *testing.T) {
	keyFile := filepath.Join(t.TempDir(), "test.key")
	if err := os.WriteFile(keyFile, []byte("dummy-test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := newSceneBridge("", keyFile); err == nil {
		t.Fatal("needs explicit lamp")
	}
	api, err := newSceneBridge("office", keyFile)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	api.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("Govee-API-Key") != "dummy-test" || r.Method != "POST" {
			t.Fatal("headers")
		}
		var req struct {
			RequestID string
			Payload   struct {
				Device, SKU string
				Capability  *struct {
					Type, Instance string
					Value          sceneValue
				}
			}
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.RequestID) != 36 || req.Payload.Device != "office" || req.Payload.SKU != "H1630" {
			t.Fatal("bad request")
		}
		data := `{"code":200}`
		if calls == 1 {
			if req.Payload.Capability != nil || r.URL.String() != sceneBase+"scenes" {
				t.Fatal("scene query")
			}
			data = `{"code":200,"payload":{"device":"office","sku":"H1630","capabilities":[{"type":"devices.capabilities.dynamic_scene","instance":"lightScene","parameters":{"options":[{"name":"Wave","value":{"id":95,"paramId":42}},{"name":"Extra","value":{"id":99,"paramId":123}},{"name":"Fire","value":{"id":13,"paramId":10}},{"name":"Fire","value":{"id":9,"paramId":13}}]}}]}}`
		} else {
			c := req.Payload.Capability
			if r.URL.String() != sceneBase+"control" || c == nil || c.Instance != "lightScene" || c.Type != dynamicScene || c.Value != (sceneValue{95, 42}) {
				t.Fatal("wrong scene command")
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})
	available, err := api.lookup(naturalChoices())
	if err != nil || len(available) != 1 || !available[0].Cloud || available[0].Mode != "natural_wave" {
		t.Fatal("scene filtering", err)
	}
	light := Light{ID: "office", Model: "H1630"}
	other := Light{ID: "other", Model: "H1630"}
	if api.play(other, "natural_wave") == nil || api.play(light, "natural_fire") == nil || calls != 1 {
		t.Fatal("target guard")
	}
	if err := api.play(light, "natural_wave"); err != nil || calls != 2 {
		t.Fatal(err)
	}
	api.client.Transport = roundTrip(func(*http.Request) (*http.Response, error) { return nil, fmt.Errorf("test dummy-test") })
	if err := api.play(light, "natural_wave"); err == nil || strings.Contains(err.Error(), "dummy-test") {
		t.Fatal("error exposed credentials")
	}
}
