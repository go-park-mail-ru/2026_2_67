package domain

import (
	"testing"
)

func TestValidateIdentifier(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"simple", "feature-1", true},
		{"dots and underscore", "frontend.config_1", true},
		{"empty", "", false},
		{"uppercase", "Feature", false},
		{"leading separator", ".feature", false},
		{"trailing separator", "feature-", false},
		{"consecutive dots", "feature..name", false},
		{"too long", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidateIdentifier(tt.value); got != tt.valid {
				t.Fatalf("ValidateIdentifier(%q) = %v, want %v", tt.value, got, tt.valid)
			}
		})
	}
}

func TestComputeRolloutBucketIsDeterministicAndBounded(t *testing.T) {
	first := ComputeRolloutBucket("frontend", "new-checkout", 42)
	if first != ComputeRolloutBucket("frontend", "new-checkout", 42) {
		t.Fatal("same input produced different rollout buckets")
	}
	if first < 0 || first > 99 {
		t.Fatalf("bucket = %d, want value in [0, 99]", first)
	}
	if first == ComputeRolloutBucket("frontend", "new-checkout", 43) {
		t.Log("a hash collision is possible; deterministic bounds are the contract")
	}
}

func TestEvaluateFeatureFlagPriorityAndRollout(t *testing.T) {
	tests := []struct {
		name    string
		flag    FeatureFlag
		userID  int64
		enabled bool
		reason  string
	}{
		{"blacklist wins", FeatureFlag{ID: 1, Key: "x", Scope: "s", Enabled: true, RolloutPercent: 100, Blacklist: []int64{7}, Whitelist: []int64{7}}, 7, false, ReasonBlacklist},
		{"whitelist wins over disabled", FeatureFlag{ID: 1, Key: "x", Scope: "s", Whitelist: []int64{7}}, 7, true, ReasonWhitelist},
		{"disabled", FeatureFlag{ID: 1, Key: "x", Scope: "s", Enabled: false, RolloutPercent: 100}, 7, false, ReasonDisabled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluateFeatureFlag(tt.flag, tt.userID)
			if got.Enabled != tt.enabled || got.Reason != tt.reason || got.FlagID != tt.flag.ID || got.UserID != tt.userID {
				t.Fatalf("evaluation = %+v, want enabled=%v reason=%q", got, tt.enabled, tt.reason)
			}
		})
	}

	flag := FeatureFlag{Key: "rollout", Scope: "frontend", Enabled: true, RolloutPercent: 37}
	userID := int64(99)
	got := EvaluateFeatureFlag(flag, userID)
	wantEnabled := got.Bucket < flag.RolloutPercent
	if got.Enabled != wantEnabled || got.Reason != ReasonRollout {
		t.Fatalf("rollout evaluation = %+v, want enabled=%v and reason %q", got, wantEnabled, ReasonRollout)
	}
}
