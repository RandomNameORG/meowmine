package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/RandomNameORG/kitten-crypto-mining-ventures/packages/core/curve"
)

type runGroup struct {
	Label         string
	Policy        curve.Policy
	CheckEverySec int64
}

func parseCadences(raw string) ([]int64, error) {
	seen := map[int64]bool{}
	cadences := []int64{}
	for _, value := range strings.Split(raw, ",") {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed < time.Second {
			return nil, fmt.Errorf("invalid cadence %q", value)
		}
		seconds := int64(parsed / time.Second)
		if !seen[seconds] {
			seen[seconds] = true
			cadences = append(cadences, seconds)
		}
	}
	if len(cadences) == 0 {
		return nil, fmt.Errorf("--cadences requires at least one duration")
	}
	sort.Slice(cadences, func(i, j int) bool { return cadences[i] < cadences[j] })
	return cadences, nil
}

func buildGroups(policyRaw, cadencesRaw string, checkEvery int64) ([]runGroup, error) {
	if cadencesRaw != "" {
		if checkEvery > 0 {
			return nil, fmt.Errorf("--cadences and --check-every cannot be used together")
		}
		cadences, err := parseCadences(cadencesRaw)
		if err != nil {
			return nil, err
		}
		groups := []runGroup{{Label: "unattended", Policy: curve.PolicyUnattended}}
		for _, cadence := range cadences {
			groups = append(groups, runGroup{
				Label:         formatDuration(cadence),
				Policy:        curve.PolicyOffice,
				CheckEverySec: cadence,
			})
		}
		return groups, nil
	}

	policies, err := parsePolicies(policyRaw)
	if err != nil {
		return nil, err
	}
	groups := make([]runGroup, 0, len(policies))
	for _, policy := range policies {
		groups = append(groups, runGroup{
			Label:         string(policy),
			Policy:        policy,
			CheckEverySec: checkEvery,
		})
	}
	return groups, nil
}
