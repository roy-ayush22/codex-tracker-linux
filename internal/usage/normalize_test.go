package usage

import (
	"encoding/json"
	"testing"
	"time"
)

// Synthetic fixture shaped from the official App Server documentation example.
func TestNormalizeMultiBucketSynthetic(t *testing.T) {
	raw := json.RawMessage(`{"rateLimits":{"limitId":"codex","primary":{"usedPercent":25,"windowDurationMins":15,"resetsAt":1730947200}},"rateLimitsByLimitId":{"codex":{"limitId":"codex","primary":{"usedPercent":25,"windowDurationMins":15,"resetsAt":1730947200},"secondary":null},"codex_other":{"limitId":"codex_other","limitName":"Other Codex","primary":{"usedPercent":120,"windowDurationMins":60}}}}`)
	buckets, err := Normalize(raw, time.Unix(1730940000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(buckets) != 2 {
		t.Fatalf("got %d buckets, want 2", len(buckets))
	}
	if buckets[0].ID != "codex.primary" || buckets[0].UsedPercent != 25 || buckets[0].RemainingPercent != 75 {
		t.Fatalf("unexpected first bucket: %#v", buckets[0])
	}
	if buckets[0].ResetsAt == nil || buckets[0].ResetsAt.Unix() != 1730947200 {
		t.Fatalf("unexpected reset: %#v", buckets[0].ResetsAt)
	}
	if buckets[1].UsedPercent != 100 || buckets[1].RemainingPercent != 0 || buckets[1].ResetsAt != nil {
		t.Fatalf("expected clamped value and optional reset: %#v", buckets[1])
	}
}

func TestNormalizeBackwardCompatibleAndUnknownFields(t *testing.T) {
	raw := json.RawMessage(`{"rateLimits":{"limitId":"codex","primary":{"usedPercent":-4,"extra":"ignored"}},"futureField":true}`)
	buckets, err := Normalize(raw, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(buckets) != 1 || buckets[0].UsedPercent != 0 || buckets[0].RemainingPercent != 100 {
		t.Fatalf("unexpected normalized result: %#v", buckets)
	}
}

func TestNormalizeEmptyBuckets(t *testing.T) {
	buckets, err := Normalize(json.RawMessage(`{"rateLimits":null,"rateLimitsByLimitId":{}}`), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(buckets) != 0 {
		t.Fatalf("got %d buckets, want none", len(buckets))
	}
}
