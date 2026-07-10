package curve

import (
	"reflect"
	"testing"
)

func TestOfficeRunUsesCommandsAtConfiguredCheckIns(t *testing.T) {
	result, err := Run(Config{
		Policy:        PolicyOffice,
		DurationSec:   10 * 60,
		CheckEverySec: 5 * 60,
		Checkpoints:   []int64{5 * 60, 10 * 60},
		Seed:          7,
		Difficulty:    "normal",
		Events:        false,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(result.Points) != 2 {
		t.Fatalf("points = %d, want 2", len(result.Points))
	}
	if result.Points[0].ElapsedSec != 5*60 || result.Points[1].ElapsedSec != 10*60 {
		t.Fatalf("checkpoint times = %v", []int64{result.Points[0].ElapsedSec, result.Points[1].ElapsedSec})
	}
	if result.Actions == 0 || result.ActionCounts["buy_gpu"] == 0 {
		t.Fatalf("office policy did not dispatch a purchase: %+v", result.ActionCounts)
	}
	if result.Milestones.FirstPaidGPU == nil || *result.Milestones.FirstPaidGPU != 0 {
		t.Fatalf("first paid GPU = %v, want t=0", result.Milestones.FirstPaidGPU)
	}
}

func TestUnattendedRunNeverDispatchesPlayerActions(t *testing.T) {
	result, err := Run(Config{
		Policy:      PolicyUnattended,
		DurationSec: 60,
		Checkpoints: []int64{60},
		Seed:        1,
		Difficulty:  "normal",
		Events:      false,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Actions != 0 {
		t.Fatalf("actions = %d, want 0", result.Actions)
	}
	if result.Points[0].GPUsOwned != 1 {
		t.Fatalf("GPUs = %d, want starter only", result.Points[0].GPUsOwned)
	}
}

func TestRunIsDeterministicForSeedAndVirtualClock(t *testing.T) {
	cfg := Config{
		Policy:        PolicyEngaged,
		DurationSec:   30 * 60,
		CheckEverySec: 5 * 60,
		Checkpoints:   []int64{5 * 60, 30 * 60},
		Seed:          42,
		Difficulty:    "normal",
		Events:        true,
	}
	a, err := Run(cfg)
	if err != nil {
		t.Fatalf("first Run: %v", err)
	}
	b, err := Run(cfg)
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed and config produced different curve results")
	}
}

func TestTimeScaleAdvancesByConfiguredChunks(t *testing.T) {
	result, err := Run(Config{
		Policy:        PolicyOffice,
		DurationSec:   10 * 60,
		TimeScale:     60,
		CheckEverySec: 5 * 60,
		Checkpoints:   []int64{5 * 60, 10 * 60},
		Seed:          7,
		Difficulty:    "normal",
		Events:        false,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Steps != 10 {
		t.Fatalf("steps = %d, want 10 one-minute chunks", result.Steps)
	}
	if result.Points[len(result.Points)-1].ElapsedSec != 10*60 {
		t.Fatalf("final checkpoint = %d", result.Points[len(result.Points)-1].ElapsedSec)
	}
}

func TestAggregateReportsMedianAndP90(t *testing.T) {
	runs := []Result{
		{Policy: PolicyOffice, Points: []Point{{ElapsedSec: 60, LifetimeEarned: 10}}},
		{Policy: PolicyOffice, Points: []Point{{ElapsedSec: 60, LifetimeEarned: 30}}},
		{Policy: PolicyOffice, Points: []Point{{ElapsedSec: 60, LifetimeEarned: 20}}},
	}
	series, err := Aggregate(runs)
	if err != nil {
		t.Fatalf("Aggregate: %v", err)
	}
	if got := series[0].LifetimeMedian; got != 20 {
		t.Fatalf("median = %.1f, want 20", got)
	}
	if got := series[0].LifetimeP90; got != 30 {
		t.Fatalf("p90 = %.1f, want 30", got)
	}
}

func BenchmarkRunEngagedEightHours(b *testing.B) {
	cfg := Config{
		Policy:        PolicyEngaged,
		DurationSec:   8 * 60 * 60,
		CheckEverySec: 5 * 60,
		Checkpoints:   []int64{8 * 60 * 60},
		Seed:          1,
		Difficulty:    "normal",
		Events:        true,
	}
	for i := 0; i < b.N; i++ {
		if _, err := Run(cfg); err != nil {
			b.Fatal(err)
		}
	}
}
