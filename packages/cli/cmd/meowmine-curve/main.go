// meowmine-curve accelerates the real game clock without sleeping and compares
// unattended, office, and engaged player policies across deterministic seeds.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/curve"
)

type ratioPoint struct {
	ElapsedSec int64   `json:"elapsed_sec"`
	Ratio      float64 `json:"engaged_office_lifetime_ratio"`
}

type cadenceEffect struct {
	Label          string  `json:"label"`
	CheckEverySec  int64   `json:"check_every_sec"`
	LifetimeMedian float64 `json:"lifetime_median"`
	ActionsMedian  float64 `json:"actions_median"`
	RatioToHourly  float64 `json:"ratio_to_hourly,omitempty"`
}

type report struct {
	DurationSec    int64                           `json:"duration_sec"`
	SeedStart      int64                           `json:"seed_start"`
	RunCount       int                             `json:"run_count"`
	TimeScale      int64                           `json:"time_scale"`
	Difficulty     string                          `json:"difficulty"`
	Events         bool                            `json:"events"`
	Exact          bool                            `json:"exact"`
	Order          []string                        `json:"order"`
	Series         map[string][]curve.SummaryPoint `json:"series"`
	Ratios         []ratioPoint                    `json:"engaged_office_ratios,omitempty"`
	CadenceEffects []cadenceEffect                 `json:"cadence_effects,omitempty"`
	Runs           map[string][]curve.Result       `json:"runs"`
}

func main() {
	policyFlag := flag.String("policy", "all", "unattended, office, engaged, or all")
	cadencesFlag := flag.String("cadences", "", "compare check-in frequencies, e.g. 5m,15m,1h,4h")
	durationFlag := flag.String("duration", "72h", "virtual duration to simulate")
	checkpointsFlag := flag.String("checkpoints", "5m,30m,1h,4h,8h,24h,72h", "comma-separated virtual checkpoints")
	checkEveryFlag := flag.String("check-every", "", "override policy check-in cadence")
	runsFlag := flag.Int("runs", 20, "number of deterministic seeds per policy")
	seedFlag := flag.Int64("seed", 1, "first RNG seed")
	difficultyFlag := flag.String("difficulty", "normal", "game difficulty")
	eventsFlag := flag.Bool("events", true, "run normal event rolls")
	timeScaleFlag := flag.Int64("time-scale", 60, "virtual seconds advanced per simulation step; 1 is exact")
	jsonFlag := flag.String("json", "", "optional JSON output path; '-' writes JSON to stdout")
	flag.Parse()

	duration, err := time.ParseDuration(*durationFlag)
	if err != nil || duration <= 0 {
		exitf("invalid --duration %q", *durationFlag)
	}
	checkpoints, err := parseCheckpoints(*checkpointsFlag, duration)
	if err != nil {
		exitf("%v", err)
	}
	if *runsFlag <= 0 {
		exitf("--runs must be positive")
	}
	if *timeScaleFlag <= 0 {
		exitf("--time-scale must be positive")
	}
	var checkEvery int64
	if *checkEveryFlag != "" {
		parsed, err := time.ParseDuration(*checkEveryFlag)
		if err != nil || parsed <= 0 {
			exitf("invalid --check-every %q", *checkEveryFlag)
		}
		checkEvery = int64(parsed / time.Second)
	}
	groups, err := buildGroups(*policyFlag, *cadencesFlag, checkEvery)
	if err != nil {
		exitf("%v", err)
	}
	report := report{
		DurationSec: int64(duration / time.Second),
		SeedStart:   *seedFlag,
		RunCount:    *runsFlag,
		TimeScale:   *timeScaleFlag,
		Difficulty:  *difficultyFlag,
		Events:      *eventsFlag,
		Exact:       *timeScaleFlag == 1,
		Series:      map[string][]curve.SummaryPoint{},
		Runs:        map[string][]curve.Result{},
	}
	for _, group := range groups {
		report.Order = append(report.Order, group.Label)
	}
	started := time.Now()
	for _, group := range groups {
		for index := 0; index < *runsFlag; index++ {
			result, err := curve.Run(curve.Config{
				Policy:        group.Policy,
				DurationSec:   report.DurationSec,
				TimeScale:     *timeScaleFlag,
				CheckEverySec: group.CheckEverySec,
				Checkpoints:   checkpoints,
				Seed:          *seedFlag + int64(index),
				Difficulty:    *difficultyFlag,
				Events:        *eventsFlag,
			})
			if err != nil {
				exitf("%s seed %d: %v", group.Label, *seedFlag+int64(index), err)
			}
			report.Runs[group.Label] = append(report.Runs[group.Label], result)
		}
		series, err := curve.Aggregate(report.Runs[group.Label])
		if err != nil {
			exitf("aggregate %s: %v", group.Label, err)
		}
		report.Series[group.Label] = series
	}
	report.Ratios = engagedOfficeRatios(report.Series)
	report.CadenceEffects = buildCadenceEffects(groups, report.Series)

	humanOut := io.Writer(os.Stdout)
	if *jsonFlag == "-" {
		humanOut = os.Stderr
	}
	printReport(humanOut, report, time.Since(started))
	if *jsonFlag != "" {
		if err := writeJSON(*jsonFlag, report); err != nil {
			exitf("write JSON: %v", err)
		}
	}
}

func parsePolicies(raw string) ([]curve.Policy, error) {
	switch curve.Policy(raw) {
	case curve.PolicyUnattended, curve.PolicyOffice, curve.PolicyEngaged:
		return []curve.Policy{curve.Policy(raw)}, nil
	}
	if raw == "all" {
		return []curve.Policy{curve.PolicyUnattended, curve.PolicyOffice, curve.PolicyEngaged}, nil
	}
	return nil, fmt.Errorf("invalid --policy %q", raw)
}

func parseCheckpoints(raw string, duration time.Duration) ([]int64, error) {
	seen := map[int64]bool{}
	checkpoints := []int64{}
	for _, value := range strings.Split(raw, ",") {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("invalid checkpoint %q", value)
		}
		seconds := int64(parsed / time.Second)
		if parsed <= duration && !seen[seconds] {
			seen[seconds] = true
			checkpoints = append(checkpoints, seconds)
		}
	}
	durationSec := int64(duration / time.Second)
	if !seen[durationSec] {
		checkpoints = append(checkpoints, durationSec)
	}
	sort.Slice(checkpoints, func(i, j int) bool { return checkpoints[i] < checkpoints[j] })
	return checkpoints, nil
}

func engagedOfficeRatios(series map[string][]curve.SummaryPoint) []ratioPoint {
	office := series[string(curve.PolicyOffice)]
	engaged := series[string(curve.PolicyEngaged)]
	if len(office) == 0 || len(office) != len(engaged) {
		return nil
	}
	ratios := make([]ratioPoint, 0, len(office))
	for index := range office {
		if office[index].ElapsedSec != engaged[index].ElapsedSec || office[index].LifetimeMedian <= 0 {
			continue
		}
		ratios = append(ratios, ratioPoint{
			ElapsedSec: office[index].ElapsedSec,
			Ratio:      engaged[index].LifetimeMedian / office[index].LifetimeMedian,
		})
	}
	return ratios
}

func buildCadenceEffects(groups []runGroup, series map[string][]curve.SummaryPoint) []cadenceEffect {
	hourlyLifetime := 0.0
	for _, group := range groups {
		points := series[group.Label]
		if group.CheckEverySec == 3600 && len(points) > 0 {
			hourlyLifetime = points[len(points)-1].LifetimeMedian
			break
		}
	}
	if hourlyLifetime <= 0 {
		return nil
	}
	effects := []cadenceEffect{}
	for _, group := range groups {
		if group.CheckEverySec <= 0 {
			continue
		}
		points := series[group.Label]
		if len(points) == 0 {
			continue
		}
		final := points[len(points)-1]
		effects = append(effects, cadenceEffect{
			Label:          group.Label,
			CheckEverySec:  group.CheckEverySec,
			LifetimeMedian: final.LifetimeMedian,
			ActionsMedian:  final.ActionsMedian,
			RatioToHourly:  final.LifetimeMedian / hourlyLifetime,
		})
	}
	return effects
}

func printReport(w io.Writer, report report, elapsed time.Duration) {
	mode := "batched preview"
	if report.Exact {
		mode = "exact"
	}
	fmt.Fprintf(w, "Meowmine curve lab: %d seed(s)/group, %s virtual, %s, time-scale=%dx, events=%t, computed in %s\n",
		report.RunCount, formatDuration(report.DurationSec), mode, report.TimeScale, report.Events, elapsed.Round(time.Millisecond))
	fmt.Fprintln(w, "GROUP       TIME       LE MED     LE P90    BTC MED  ACT MED  GPU MED  NO-OUT%  HEAT%")
	for _, label := range report.Order {
		for _, point := range report.Series[label] {
			fmt.Fprintf(w, "%-11s %-8s %10.1f %10.1f %10.1f %8.1f %8.1f %8.1f %6.1f\n",
				label, formatDuration(point.ElapsedSec), point.LifetimeMedian, point.LifetimeP90,
				point.BTCMedian, point.ActionsMedian, point.RunningGPUsMedian,
				point.NoOutputPctMedian, point.HeatThrottleMedian)
		}
	}
	if len(report.CadenceEffects) > 0 {
		fmt.Fprintln(w, "\nCHECK-IN FREQUENCY / 1H LIFETIME")
		for _, effect := range report.CadenceEffects {
			fmt.Fprintf(w, "  %-8s %7.2fx  lifetime=%10.1f  actions=%5.1f\n",
				effect.Label, effect.RatioToHourly, effect.LifetimeMedian, effect.ActionsMedian)
		}
	}
	if len(report.Ratios) > 0 {
		fmt.Fprintln(w, "\nENGAGED / OFFICE LIFETIME")
		for _, ratio := range report.Ratios {
			fmt.Fprintf(w, "  %-8s %.2fx\n", formatDuration(ratio.ElapsedSec), ratio.Ratio)
		}
	}
}

func formatDuration(seconds int64) string {
	formatted := (time.Duration(seconds) * time.Second).String()
	if seconds%3600 == 0 {
		return strings.TrimSuffix(formatted, "0m0s")
	}
	if seconds%60 == 0 {
		return strings.TrimSuffix(formatted, "0s")
	}
	return formatted
}

func writeJSON(destination string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if destination == "-" {
		_, err = os.Stdout.Write(data)
		return err
	}
	if directory := filepath.Dir(destination); directory != "." {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(destination, data, 0o644)
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}
