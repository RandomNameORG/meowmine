// Package curve runs the real game engine against reproducible player
// policies. It contains no alternate economy formulas: every state transition
// is a game.Tick, game.MaybeFireEvent, or game.Command.
package curve

import (
	"fmt"
	"math"
	"sort"

	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/data"
	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/game"
)

const BaseUnix int64 = 1_700_000_000

type Policy string

const (
	PolicyUnattended Policy = "unattended"
	PolicyOffice     Policy = "office"
	PolicyEngaged    Policy = "engaged"
)

type Config struct {
	Policy        Policy
	DurationSec   int64
	TimeScale     int64
	CheckEverySec int64
	Checkpoints   []int64
	Seed          int64
	Difficulty    string
	Events        bool
}

type Downtime struct {
	NoOutputSec     int64 `json:"no_output_sec"`
	ShippingGPUSec  int64 `json:"shipping_gpu_sec"`
	BrokenGPUSec    int64 `json:"broken_gpu_sec"`
	HeatThrottleSec int64 `json:"heat_throttle_sec"`
	ZeroBalanceSec  int64 `json:"zero_balance_sec"`
}

type Point struct {
	ElapsedSec     int64    `json:"elapsed_sec"`
	BTC            float64  `json:"btc"`
	LifetimeEarned float64  `json:"lifetime_earned"`
	NetRate        float64  `json:"net_rate_per_sec"`
	MarketPrice    float64  `json:"market_price"`
	TechPoint      int      `json:"tech_point"`
	RoomsUnlocked  int      `json:"rooms_unlocked"`
	CurrentRoom    string   `json:"current_room"`
	GPUsOwned      int      `json:"gpus_owned"`
	GPUsRunning    int      `json:"gpus_running"`
	GPUsShipping   int      `json:"gpus_shipping"`
	GPUsBroken     int      `json:"gpus_broken"`
	Actions        int      `json:"actions"`
	Events         int      `json:"events"`
	Downtime       Downtime `json:"downtime"`
}

type Milestones struct {
	FirstPaidGPU    *int64           `json:"first_paid_gpu_sec,omitempty"`
	FirstFullRoom   *int64           `json:"first_full_room_sec,omitempty"`
	FirstAutomation *int64           `json:"first_automation_sec,omitempty"`
	RoomUnlocks     map[string]int64 `json:"room_unlocks_sec"`
	HardwareTiers   map[string]int64 `json:"hardware_tiers_sec"`
}

type Result struct {
	Policy        Policy         `json:"policy"`
	Seed          int64          `json:"seed"`
	DurationSec   int64          `json:"duration_sec"`
	CheckEverySec int64          `json:"check_every_sec"`
	TimeScale     int64          `json:"time_scale"`
	Steps         int64          `json:"steps"`
	Actions       int            `json:"actions"`
	ActionCounts  map[string]int `json:"action_counts"`
	Milestones    Milestones     `json:"milestones"`
	Points        []Point        `json:"points"`
}

// DefaultCheckEvery returns the intended attention cadence for a policy.
func DefaultCheckEvery(policy Policy) int64 {
	switch policy {
	case PolicyOffice:
		return 60 * 60
	case PolicyEngaged:
		return 5 * 60
	default:
		return 0
	}
}

func Run(cfg Config) (Result, error) {
	if err := validateConfig(&cfg); err != nil {
		return Result{}, err
	}

	game.SeedRNG(cfg.Seed)
	s := game.NewFirstRunState("curve-kitten")
	pinClock(s, BaseUnix)
	s.SetDifficulty(cfg.Difficulty)

	result := Result{
		Policy:        cfg.Policy,
		Seed:          cfg.Seed,
		DurationSec:   cfg.DurationSec,
		CheckEverySec: cfg.CheckEverySec,
		TimeScale:     cfg.TimeScale,
		ActionCounts:  map[string]int{},
		Milestones: Milestones{
			RoomUnlocks:   map[string]int64{},
			HardwareTiers: map[string]int64{},
		},
	}
	for id := range s.Rooms {
		result.Milestones.RoomUnlocks[id] = 0
	}
	recordMilestones(s, 0, &result.Milestones)

	if cfg.Policy != PolicyUnattended {
		dispatchDecision(s, 0, &result)
		recordMilestones(s, 0, &result.Milestones)
	}

	checkpointSet := make(map[int64]struct{}, len(cfg.Checkpoints))
	for _, checkpoint := range cfg.Checkpoints {
		checkpointSet[checkpoint] = struct{}{}
	}
	var downtime Downtime
	checkpointIndex := 0
	for elapsed := int64(0); elapsed < cfg.DurationSec; {
		next := elapsed + cfg.TimeScale
		if next > cfg.DurationSec {
			next = cfg.DurationSec
		}
		if cfg.Policy != PolicyUnattended {
			nextDecision := (elapsed/cfg.CheckEverySec + 1) * cfg.CheckEverySec
			if nextDecision < next {
				next = nextDecision
			}
		}
		for checkpointIndex < len(cfg.Checkpoints) && cfg.Checkpoints[checkpointIndex] <= elapsed {
			checkpointIndex++
		}
		if checkpointIndex < len(cfg.Checkpoints) && cfg.Checkpoints[checkpointIndex] < next {
			next = cfg.Checkpoints[checkpointIndex]
		}

		delta := next - elapsed
		observeInterval(s, &downtime, delta)
		s.Tick(BaseUnix + next)
		if cfg.Events {
			if s.MaybeFireEventWindow(delta) != nil {
				recordMilestones(s, next, &result.Milestones)
			}
		}
		if cfg.Policy != PolicyUnattended && next%cfg.CheckEverySec == 0 {
			dispatchDecision(s, next, &result)
			recordMilestones(s, next, &result.Milestones)
		}
		if _, ok := checkpointSet[next]; ok {
			result.Points = append(result.Points, snapshot(s, next, result.Actions, downtime))
		}
		result.Steps++
		elapsed = next
	}
	return result, nil
}

func validateConfig(cfg *Config) error {
	switch cfg.Policy {
	case PolicyUnattended, PolicyOffice, PolicyEngaged:
	default:
		return fmt.Errorf("unknown policy %q", cfg.Policy)
	}
	if cfg.DurationSec <= 0 {
		return fmt.Errorf("duration must be positive")
	}
	if cfg.TimeScale <= 0 {
		cfg.TimeScale = 1
	}
	if cfg.Difficulty == "" {
		cfg.Difficulty = "normal"
	}
	if cfg.Policy != PolicyUnattended && cfg.CheckEverySec <= 0 {
		cfg.CheckEverySec = DefaultCheckEvery(cfg.Policy)
	}
	if cfg.Policy == PolicyUnattended {
		cfg.CheckEverySec = 0
	}
	if len(cfg.Checkpoints) == 0 {
		cfg.Checkpoints = []int64{cfg.DurationSec}
	}
	seen := map[int64]bool{}
	clean := make([]int64, 0, len(cfg.Checkpoints))
	for _, checkpoint := range cfg.Checkpoints {
		if checkpoint <= 0 || checkpoint > cfg.DurationSec {
			return fmt.Errorf("checkpoint %ds is outside duration %ds", checkpoint, cfg.DurationSec)
		}
		if !seen[checkpoint] {
			seen[checkpoint] = true
			clean = append(clean, checkpoint)
		}
	}
	sort.Slice(clean, func(i, j int) bool { return clean[i] < clean[j] })
	cfg.Checkpoints = clean
	return nil
}

func pinClock(s *game.State, now int64) {
	s.LastTickUnix = now
	s.LastBillUnix = now
	s.LastWagesUnix = now
	s.LastMarketTickUnix = now
	s.StartedUnix = now
	for _, room := range s.Rooms {
		room.LastHeatTickUnix = now
	}
}

func dispatchDecision(s *game.State, elapsed int64, result *Result) {
	for _, cmd := range decisionCandidates(s) {
		if err := s.ApplyCommand(cmd); err != nil {
			continue
		}
		result.Actions++
		result.ActionCounts[cmd.Action]++
		if cmd.Action == "buy_gpu" && result.Milestones.FirstPaidGPU == nil {
			result.Milestones.FirstPaidGPU = int64Ptr(elapsed)
		}
		return
	}
}

func decisionCandidates(s *game.State) []game.Command {
	commands := make([]game.Command, 0, 8)
	for _, g := range s.GPUs {
		if g.Status == "broken" {
			commands = append(commands, game.Command{Action: "repair_gpu", InstanceID: g.InstanceID})
		}
	}

	// The office policy values unattended recovery before optional yield.
	for _, id := range []string{"undervolt_i", "overclock_i", "pcb_surgery", "auto_repair"} {
		def, ok := data.SkillByID(id)
		if !ok || s.UnlockedSkills[id] || s.TechPoint < def.Cost {
			continue
		}
		if def.Prereq == "" || s.UnlockedSkills[def.Prereq] {
			commands = append(commands, game.Command{Action: "unlock_skill", ID: id})
		}
	}

	if !s.RoomHasFreeSlot(s.CurrentRoom) {
		for _, room := range data.Rooms() {
			if _, unlocked := s.Rooms[room.ID]; unlocked && s.RoomHasFreeSlot(room.ID) {
				commands = append(commands, game.Command{Action: "switch_room", ID: room.ID})
			}
		}
		locked := append([]data.RoomDef(nil), data.Rooms()...)
		sort.SliceStable(locked, func(i, j int) bool { return locked[i].UnlockCost < locked[j].UnlockCost })
		for _, room := range locked {
			if _, unlocked := s.Rooms[room.ID]; !unlocked && s.BTC >= float64(room.UnlockCost) {
				commands = append(commands, game.Command{Action: "unlock_room", ID: room.ID})
				break
			}
		}
		return commands
	}

	available := append([]data.GPUDef(nil), data.GPUs()...)
	sort.SliceStable(available, func(i, j int) bool { return available[i].Price > available[j].Price })
	for _, gpu := range available {
		if s.BTC >= float64(gpu.Price) {
			commands = append(commands, game.Command{Action: "buy_gpu", ID: gpu.ID})
			break
		}
	}
	return commands
}

func observeInterval(s *game.State, downtime *Downtime, seconds int64) {
	if s.BTC <= 0 {
		downtime.ZeroBalanceSec += seconds
	}
	hasOutput := false
	heatThrottled := false
	for _, g := range s.GPUs {
		switch g.Status {
		case "shipping":
			downtime.ShippingGPUSec += seconds
		case "broken", "offline":
			downtime.BrokenGPUSec += seconds
		}
		room := s.Rooms[g.Room]
		if g.Status == "running" && room != nil && room.MaxHeat > 0 && room.Heat > 0.8*room.MaxHeat {
			heatThrottled = true
		}
		if !hasOutput && s.GPUEarnRatePerSec(g) > 0 {
			hasOutput = true
		}
	}
	if !hasOutput {
		downtime.NoOutputSec += seconds
	}
	if heatThrottled {
		downtime.HeatThrottleSec += seconds
	}
}

func recordMilestones(s *game.State, elapsed int64, milestones *Milestones) {
	for roomID := range s.Rooms {
		if _, seen := milestones.RoomUnlocks[roomID]; !seen {
			milestones.RoomUnlocks[roomID] = elapsed
		}
	}
	for _, g := range s.GPUs {
		if def, ok := data.GPUByID(g.DefID); ok {
			if _, seen := milestones.HardwareTiers[def.Tier]; !seen {
				milestones.HardwareTiers[def.Tier] = elapsed
			}
		}
	}
	if milestones.FirstFullRoom == nil {
		for roomID := range s.Rooms {
			def, ok := data.RoomByID(roomID)
			if ok && len(s.GPUsInRoom(roomID)) >= def.Slots {
				milestones.FirstFullRoom = int64Ptr(elapsed)
				break
			}
		}
	}
	if milestones.FirstAutomation == nil && s.HasSkill("auto_repair") {
		milestones.FirstAutomation = int64Ptr(elapsed)
	}
}

func snapshot(s *game.State, elapsed int64, actions int, downtime Downtime) Point {
	point := Point{
		ElapsedSec:     elapsed,
		BTC:            s.BTC,
		LifetimeEarned: s.LifetimeEarned,
		MarketPrice:    s.MarketPrice,
		TechPoint:      s.TechPoint,
		RoomsUnlocked:  len(s.Rooms),
		CurrentRoom:    s.CurrentRoom,
		GPUsOwned:      len(s.GPUs),
		Actions:        actions,
		Events:         eventCount(s),
		Downtime:       downtime,
	}
	for roomID := range s.Rooms {
		point.NetRate += s.RoomNetRatePerSec(roomID)
	}
	for _, g := range s.GPUs {
		switch g.Status {
		case "running":
			point.GPUsRunning++
		case "shipping":
			point.GPUsShipping++
		case "broken", "offline":
			point.GPUsBroken++
		}
	}
	return point
}

func eventCount(s *game.State) int {
	total := 0
	for _, count := range s.EventsByCategory {
		total += count
	}
	return total
}

func int64Ptr(v int64) *int64 { return &v }

type SummaryPoint struct {
	Policy             Policy  `json:"policy"`
	ElapsedSec         int64   `json:"elapsed_sec"`
	Runs               int     `json:"runs"`
	LifetimeMedian     float64 `json:"lifetime_median"`
	LifetimeP90        float64 `json:"lifetime_p90"`
	BTCMedian          float64 `json:"btc_median"`
	BTCP90             float64 `json:"btc_p90"`
	ActionsMedian      float64 `json:"actions_median"`
	RunningGPUsMedian  float64 `json:"running_gpus_median"`
	NoOutputPctMedian  float64 `json:"no_output_pct_median"`
	HeatThrottleMedian float64 `json:"heat_throttle_pct_median"`
}

func Aggregate(runs []Result) ([]SummaryPoint, error) {
	if len(runs) == 0 {
		return nil, fmt.Errorf("no runs to aggregate")
	}
	pointCount := len(runs[0].Points)
	for _, run := range runs {
		if run.Policy != runs[0].Policy || len(run.Points) != pointCount {
			return nil, fmt.Errorf("runs have incompatible policy or checkpoints")
		}
	}
	series := make([]SummaryPoint, 0, pointCount)
	for index := 0; index < pointCount; index++ {
		elapsed := runs[0].Points[index].ElapsedSec
		lifetime := make([]float64, 0, len(runs))
		btc := make([]float64, 0, len(runs))
		actions := make([]float64, 0, len(runs))
		running := make([]float64, 0, len(runs))
		noOutput := make([]float64, 0, len(runs))
		heat := make([]float64, 0, len(runs))
		for _, run := range runs {
			point := run.Points[index]
			if point.ElapsedSec != elapsed {
				return nil, fmt.Errorf("runs have incompatible checkpoint times")
			}
			lifetime = append(lifetime, point.LifetimeEarned)
			btc = append(btc, point.BTC)
			actions = append(actions, float64(point.Actions))
			running = append(running, float64(point.GPUsRunning))
			noOutput = append(noOutput, percent(point.Downtime.NoOutputSec, elapsed))
			heat = append(heat, percent(point.Downtime.HeatThrottleSec, elapsed))
		}
		series = append(series, SummaryPoint{
			Policy:             runs[0].Policy,
			ElapsedSec:         elapsed,
			Runs:               len(runs),
			LifetimeMedian:     quantile(lifetime, 0.5),
			LifetimeP90:        quantile(lifetime, 0.9),
			BTCMedian:          quantile(btc, 0.5),
			BTCP90:             quantile(btc, 0.9),
			ActionsMedian:      quantile(actions, 0.5),
			RunningGPUsMedian:  quantile(running, 0.5),
			NoOutputPctMedian:  quantile(noOutput, 0.5),
			HeatThrottleMedian: quantile(heat, 0.5),
		})
	}
	return series, nil
}

func percent(value, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return float64(value) * 100 / float64(total)
}

func quantile(values []float64, q float64) float64 {
	copyValues := append([]float64(nil), values...)
	sort.Float64s(copyValues)
	if q == 0.5 && len(copyValues)%2 == 0 {
		middle := len(copyValues) / 2
		return (copyValues[middle-1] + copyValues[middle]) / 2
	}
	index := int(math.Ceil(q*float64(len(copyValues)))) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(copyValues) {
		index = len(copyValues) - 1
	}
	return copyValues[index]
}
