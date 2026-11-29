package usage

import "time"

type Bucket struct {
	ID                 string     `json:"id"`
	Label              string     `json:"label"`
	UsedPercent        float64    `json:"usedPercent"`
	RemainingPercent   float64    `json:"remainingPercent"`
	WindowDurationMins *int       `json:"windowDurationMins,omitempty"`
	ResetsAt           *time.Time `json:"resetsAt,omitempty"`
}

type Status struct {
	Available bool       `json:"available"`
	Stale     bool       `json:"stale"`
	Buckets   []Bucket   `json:"buckets"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	Error     string     `json:"error,omitempty"`
}
