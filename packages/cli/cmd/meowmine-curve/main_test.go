package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/curve"
)

func TestParseCheckpointsFiltersBeyondDurationAndAddsEnd(t *testing.T) {
	got, err := parseCheckpoints("5m,1h,24h", 8*time.Hour)
	if err != nil {
		t.Fatalf("parseCheckpoints: %v", err)
	}
	want := []int64{300, 3600, 8 * 3600}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("checkpoints = %v, want %v", got, want)
	}
}

func TestParseCadencesSortsAndDeduplicates(t *testing.T) {
	got, err := parseCadences("1h,5m,15m,5m")
	if err != nil {
		t.Fatalf("parseCadences: %v", err)
	}
	want := []int64{5 * 60, 15 * 60, 60 * 60}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cadences = %v, want %v", got, want)
	}
}

func TestBuildGroupsCreatesUnattendedFrequencyBaseline(t *testing.T) {
	groups, err := buildGroups("all", "5m,1h", 0)
	if err != nil {
		t.Fatalf("buildGroups: %v", err)
	}
	want := []runGroup{
		{Label: "unattended", Policy: curve.PolicyUnattended},
		{Label: "5m", Policy: curve.PolicyOffice, CheckEverySec: 5 * 60},
		{Label: "1h", Policy: curve.PolicyOffice, CheckEverySec: 60 * 60},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %+v, want %+v", groups, want)
	}
}

func TestBuildCadenceEffectsComparesFinalLifetimeToHourly(t *testing.T) {
	groups := []runGroup{
		{Label: "5m", Policy: curve.PolicyOffice, CheckEverySec: 300},
		{Label: "1h", Policy: curve.PolicyOffice, CheckEverySec: 3600},
	}
	series := map[string][]curve.SummaryPoint{
		"5m": {{ElapsedSec: 8 * 3600, LifetimeMedian: 250, ActionsMedian: 10}},
		"1h": {{ElapsedSec: 8 * 3600, LifetimeMedian: 100, ActionsMedian: 2}},
	}
	effects := buildCadenceEffects(groups, series)
	if len(effects) != 2 {
		t.Fatalf("effects = %d, want 2", len(effects))
	}
	if effects[0].RatioToHourly != 2.5 || effects[1].RatioToHourly != 1 {
		t.Fatalf("ratios = %.2f, %.2f", effects[0].RatioToHourly, effects[1].RatioToHourly)
	}
}
