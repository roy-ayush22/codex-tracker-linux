package usage

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"
)

type window struct {
	Used     *float64 `json:"usedPercent"`
	Duration *int     `json:"windowDurationMins"`
	Reset    *int64   `json:"resetsAt"`
}
type limit struct {
	ID        string  `json:"limitId"`
	Name      *string `json:"limitName"`
	Primary   *window `json:"primary"`
	Secondary *window `json:"secondary"`
}
type response struct {
	RateLimits *limit           `json:"rateLimits"`
	ByID       map[string]limit `json:"rateLimitsByLimitId"`
}

// Normalize parses the documented account/rateLimits/read result. The plural map
// is preferred when present; primary and secondary windows remain separate.
func Normalize(raw json.RawMessage, now time.Time) ([]Bucket, error) {
	var r response
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("decode rate limits: %w", err)
	}
	limits := r.ByID
	if len(limits) == 0 && r.RateLimits != nil {
		id := r.RateLimits.ID
		if id == "" {
			id = "codex"
		}
		limits = map[string]limit{id: *r.RateLimits}
	}
	ids := make([]string, 0, len(limits))
	for id := range limits {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	buckets := make([]Bucket, 0)
	for _, key := range ids {
		l := limits[key]
		id := l.ID
		if id == "" {
			id = key
		}
		base := id
		if l.Name != nil && *l.Name != "" {
			base = *l.Name
		}
		for _, item := range []struct {
			name string
			w    *window
		}{{"primary", l.Primary}, {"secondary", l.Secondary}} {
			w := item.w
			if w == nil || w.Used == nil || math.IsNaN(*w.Used) || math.IsInf(*w.Used, 0) {
				continue
			}
			u := math.Max(0, math.Min(100, *w.Used))
			b := Bucket{ID: id + "." + item.name, Label: base, UsedPercent: u, RemainingPercent: 100 - u, WindowDurationMins: w.Duration}
			if w.Reset != nil && *w.Reset > 0 && *w.Reset < 32503680000 {
				t := time.Unix(*w.Reset, 0)
				b.ResetsAt = &t
			}
			buckets = append(buckets, b)
		}
	}
	return buckets, nil
}
