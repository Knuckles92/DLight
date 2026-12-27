package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const sceneBase = "https://openapi.api.govee.com/router/api/v1/device/"
const dynamicScene = "devices.capabilities.dynamic_scene"

type sceneValue struct {
	ID      int `json:"id"`
	ParamID int `json:"paramId"`
}
type sceneOption struct {
	Name  string     `json:"name"`
	Value sceneValue `json:"value"`
}
type sceneResponse struct {
	Code    int `json:"code"`
	Payload struct {
		SKU          string `json:"sku"`
		Device       string `json:"device"`
		Capabilities []struct {
			Type       string `json:"type"`
			Instance   string `json:"instance"`
			Parameters struct {
				Options []sceneOption `json:"options"`
			} `json:"parameters"`
		} `json:"capabilities"`
	} `json:"payload"`
}

// Govee's dynamic scene API uses the account's per-device IDs, distinct from
// the LAN scene codes. Pin the device and destination before any request.
type sceneBridge struct {
	device string
	key    string
	client *http.Client
	values map[string]sceneValue // empty until a lookup succeeds
}

// startup lists the scenes without letting an outage stop local control. If
// Govee cannot be reached, every known scene stays selectable and play tries
// the lookup again.
func (s *sceneBridge) startup() []naturalScene {
	scenes, err := s.lookup(naturalChoices())
	if err == nil {
		return scenes
	}
	log.Printf("scene bridge: %v. Local control continues, and scenes retry when selected.", err)
	scenes = naturalChoices()
	for i := range scenes {
		scenes[i].Cloud = true
	}
	return scenes
}

func newSceneBridge(device, path string) (*sceneBridge, error) {
	if strings.TrimSpace(device) == "" {
		return nil, errors.New("scene bridge requires -only with a single H1630 device ID")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("cannot read scene key file")
	}
	key := strings.TrimSpace(strings.TrimPrefix(string(data), "\ufeff"))
	if key == "" || strings.ContainsAny(key, " \t\r\n") {
		return nil, errors.New("expected one Govee API key")
	}
	return &sceneBridge{device: device, key: key, client: &http.Client{
		Timeout: 8 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}
func (s *sceneBridge) request(op string, value *sceneValue) (sceneResponse, error) {
	var res sceneResponse
	payload := obj{"sku": "H1630", "device": s.device}
	if value != nil {
		payload["capability"] = obj{"type": dynamicScene, "instance": "lightScene", "value": *value}
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return res, err
	}
	id[6] = id[6]&15 | 64
	id[8] = id[8]&63 | 128
	requestID := fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
	raw, err := json.Marshal(obj{"requestId": requestID, "payload": payload})
	if err != nil {
		return res, err
	}
	req, err := http.NewRequest(http.MethodPost, sceneBase+op, bytes.NewReader(raw))
	if err != nil {
		return res, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Govee-API-Key", s.key)
	resp, err := s.client.Do(req)
	if err != nil {
		return res, errors.New("Govee scene service unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return res, fmt.Errorf("Govee scene service HTTP %d", resp.StatusCode)
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&res) != nil {
		return res, errors.New("invalid Govee scene response")
	}
	if res.Code != 200 {
		return res, fmt.Errorf("Govee scene request rejected (%d)", res.Code)
	}
	if (res.Payload.Device != "" && res.Payload.Device != s.device) || (res.Payload.SKU != "" && res.Payload.SKU != "H1630") {
		return res, errors.New("unexpected lamp in Govee response")
	}
	return res, nil
}
func (s *sceneBridge) lookup(scenes []naturalScene) ([]naturalScene, error) {
	res, err := s.request("scenes", nil)
	if err != nil {
		return nil, err
	}
	if res.Payload.Device != s.device || res.Payload.SKU != "H1630" {
		return nil, errors.New("missing scene device confirmation")
	}
	values := map[string]sceneValue{}
	var available []naturalScene
	for _, scene := range scenes {
		var matches []sceneValue
		for _, cap := range res.Payload.Capabilities {
			if cap.Type != dynamicScene || cap.Instance != "lightScene" {
				continue
			}
			for _, opt := range cap.Parameters.Options {
				if strings.EqualFold(strings.TrimSpace(opt.Name), scene.Name) {
					matches = append(matches, opt.Value)
				}
			}
		}
		if len(matches) == 1 && matches[0].ID > 0 && matches[0].ParamID > 0 {
			values[scene.Mode] = matches[0]
			scene.Cloud = true
			available = append(available, scene)
		}
	}
	if len(available) == 0 {
		return nil, errors.New("no unambiguous Natural scenes available for this lamp")
	}
	s.values = values
	return available, nil
}
func (s *sceneBridge) play(light Light, mode string) error {
	if light.Model != "H1630" || light.ID != s.device {
		return errors.New("scene or lamp outside the bridge selection")
	}
	if len(s.values) == 0 {
		if _, err := s.lookup(naturalChoices()); err != nil {
			return err
		}
	}
	v, ok := s.values[mode]
	if !ok {
		return errors.New("scene or lamp outside the bridge selection")
	}
	_, err := s.request("control", &v)
	return err
}
