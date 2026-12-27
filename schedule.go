package main

import (
	"errors"
	"log"
	"math"
	"slices"
	"time"
)

// Timing says when a schedule runs: weekly at a time, weekly around sunrise or
// sunset, or once.
type Timing struct {
	Time   string `json:"time,omitempty" jsonschema:"HH:MM in controller timezone"`
	Event  string `json:"event,omitempty" jsonschema:"sunrise or sunset, in place of time. Needs a saved location."`
	Offset int    `json:"offset,omitempty" jsonschema:"Minutes after the event, negative for before, up to 180"`
	Days   []int  `json:"days,omitempty" jsonschema:"0 Sunday through 6 Saturday. Required with time or event."`
	At     int64  `json:"at,omitempty" jsonschema:"Run once at this Unix time in seconds, then remove the schedule"`
	In     int    `json:"in,omitempty" jsonschema:"Run once this many minutes from now, 1-1440"`
}

// A light that is offline when its schedule fires gets this long to return.
// Timers missed while the server was down get the same grace.
const retryWindow = 30 * time.Minute
const retryPause = 10 * time.Second

func (t Timing) valid() bool {
	if t.At != 0 || t.In != 0 {
		return t.Time == "" && t.Event == "" && t.Offset == 0 && len(t.Days) == 0 && t.At >= 0 && t.In >= 0 && t.In <= 1440 && (t.At == 0 || t.In == 0)
	}
	for _, d := range t.Days {
		if d < 0 || d > 6 {
			return false
		}
	}
	if len(t.Days) == 0 {
		return false
	}
	if t.Event != "" {
		return (t.Event == "sunrise" || t.Event == "sunset") && t.Time == "" && t.Offset >= -180 && t.Offset <= 180
	}
	_, err := time.Parse("15:04", t.Time)
	return err == nil && len(t.Time) == 5 && t.Offset == 0
}

// prepare resolves a countdown and checks what a schedule depends on. The
// caller holds Hub.mu.
func (h *Hub) prepare(i *Item, now time.Time) error {
	if i.In > 0 {
		i.At = now.Add(time.Duration(i.In) * time.Minute).Unix()
		i.In = 0
	}
	if i.At != 0 && (i.At <= now.Unix() || i.At > now.AddDate(1, 0, 1).Unix()) {
		return errors.New("choose a time within the next year")
	}
	if _, ok := h.items["location"]; i.Event != "" && !ok {
		return errors.New("save a location in Settings before using sunrise or sunset")
	}
	return nil
}

// Sun is today's sunrise and sunset at the saved location.
type Sun struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Sunrise   string  `json:"sunrise,omitempty"`
	Sunset    string  `json:"sunset,omitempty"`
}

func (h *Hub) sun(now time.Time) *Sun {
	p, ok := h.items["location"]
	if !ok {
		return nil
	}
	s := &Sun{Latitude: p.Latitude, Longitude: p.Longitude}
	if rise, set, ok := sunTimes(now, p.Latitude, p.Longitude); ok {
		s.Sunrise = rise.In(now.Location()).Format("15:04")
		s.Sunset = set.In(now.Location()).Format("15:04")
	}
	return s
}

// sunTimes uses the sunrise equation, good to a couple of minutes. It reports
// false when the sun stays up or down all day.
func sunTimes(day time.Time, lat, lon float64) (rise, set time.Time, ok bool) {
	sin := func(d float64) float64 { return math.Sin(d * math.Pi / 180) }
	cos := func(d float64) float64 { return math.Cos(d * math.Pi / 180) }
	const j2000 = 2451545.0
	y, m, d := day.Date()
	noon := time.Date(y, m, d, 12, 0, 0, 0, time.UTC)
	j := float64(noon.Unix())/86400 + 2440587.5 - j2000 - lon/360
	mean := math.Mod(357.5291+0.98560028*j, 360)
	center := 1.9148*sin(mean) + 0.02*sin(2*mean) + 0.0003*sin(3*mean)
	ecliptic := math.Mod(mean+center+180+102.9372, 360)
	transit := j2000 + j + 0.0053*sin(mean) - 0.0069*sin(2*ecliptic)
	sinDec := sin(ecliptic) * sin(23.4397)
	cosHour := (sin(-0.833) - sin(lat)*sinDec) / (cos(lat) * math.Sqrt(1-sinDec*sinDec))
	if math.IsNaN(cosHour) || math.Abs(cosHour) > 1 {
		return
	}
	half := math.Acos(cosHour) / (2 * math.Pi)
	at := func(julian float64) time.Time {
		return time.Unix(int64(math.Round((julian-2440587.5)*86400)), 0)
	}
	return at(transit - half), at(transit + half), true
}

// scheduled reports whether a weekly schedule runs in this minute.
func scheduled(i Item, now time.Time, place *Item) bool {
	if i.Kind != "schedule" || !i.Enabled || i.At != 0 {
		return false
	}
	if i.Event == "" {
		return i.Time == now.Format("15:04") && slices.Contains(i.Days, int(now.Weekday()))
	}
	if place == nil {
		return false
	}
	// An offset can move the action past midnight, so the day comes from the
	// event and its neighbors are checked too.
	for shift := -1; shift <= 1; shift++ {
		day := now.AddDate(0, 0, shift)
		rise, set, ok := sunTimes(day, place.Latitude, place.Longitude)
		if !ok || !slices.Contains(i.Days, int(day.Weekday())) {
			continue
		}
		event := rise
		if i.Event == "sunset" {
			event = set
		}
		if event.Add(time.Duration(i.Offset)*time.Minute).Unix()/60 == now.Unix()/60 {
			return true
		}
	}
	return false
}

func (h *Hub) clock(done <-chan struct{}) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	prev := time.Now().Unix() / 60
	for {
		select {
		case <-done:
			return
		case now := <-tick.C:
			h.timers(now)
			h.retryDue(now)
			if now.Unix()/60 == prev {
				continue
			}
			prev = now.Unix() / 60
			h.weekly(now)
		}
	}
}
func (h *Hub) weekly(now time.Time) {
	h.mu.Lock()
	var place *Item
	if p, ok := h.items["location"]; ok {
		place = &p
	}
	var due []Item
	for _, i := range h.items {
		if scheduled(i, now, place) {
			due = append(due, i)
		}
	}
	h.mu.Unlock()
	for _, i := range due {
		h.runSchedule(i, now)
	}
}

// timers runs and removes one-off schedules.
func (h *Hub) timers(now time.Time) {
	h.mu.Lock()
	var due []Item
	for id, i := range h.items {
		if i.Kind != "schedule" || i.At == 0 || i.At > now.Unix() {
			continue
		}
		// Remove first, so that a failure here cannot repeat the action.
		if _, err := h.db.Exec("DELETE FROM library WHERE id=?", id); err != nil {
			log.Printf("timer %s: %v", i.Name, err)
			continue
		}
		delete(h.items, id)
		if !i.Enabled {
			continue
		}
		if now.Sub(time.Unix(i.At, 0)) > retryWindow {
			log.Printf("timer %s missed by more than %v, skipped", i.Name, retryWindow)
			continue
		}
		due = append(due, i)
	}
	h.mu.Unlock()
	for _, i := range due {
		h.runSchedule(i, now)
	}
}
func (h *Hub) runSchedule(i Item, now time.Time) {
	q := request{Command: i.Command, schedule: i.Name, until: now.Add(retryWindow)}
	go func() {
		if err := h.dispatch(q); err != nil {
			log.Printf("schedule %s: %v", i.Name, err)
		}
	}()
}

// retry is a scheduled action waiting for one light.
type retry struct {
	request
	next time.Time
}

func (h *Hub) retryLater(id string, q request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.waitForLight(id, q)
}

// waitForLight queues a failed scheduled action. Any later command that
// reaches the light replaces it. The caller holds Hub.mu.
func (h *Hub) waitForLight(id string, q request) {
	if h.closing {
		return
	}
	q.IDs = []string{id}
	q.retry, q.repeat = h.seq[id], true
	h.retries[id] = retry{q, time.Now().Add(retryPause)}
}
func (h *Hub) retryDue(now time.Time) {
	h.mu.Lock()
	var due []retry
	for id, r := range h.retries {
		if now.After(r.until) {
			log.Printf("schedule %s: gave up on %s", r.schedule, id)
			delete(h.retries, id)
			continue
		}
		b := h.devices[id]
		if b == nil || !b.Online || now.Before(r.next) {
			continue
		}
		r.next = now.Add(retryPause)
		h.retries[id] = r
		due = append(due, r)
	}
	h.mu.Unlock()
	for _, r := range due {
		go func() {
			if err := h.dispatch(r.request); err != nil {
				log.Printf("schedule %s, retrying: %v", r.schedule, err)
			} else {
				log.Printf("schedule %s ran after a retry", r.schedule)
			}
		}()
	}
}
