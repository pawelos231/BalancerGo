package storage

import (
	"math"
	"sort"
	"strconv"
)

func comparisonStatistic(values []float64) ComparisonStatistic {
	result := ComparisonStatistic{Count: len(values)}
	if len(values) == 0 {
		return result
	}
	mean := 0.0
	for _, value := range values {
		mean += value / float64(len(values))
	}
	result.Mean = &mean
	if len(values) < 2 {
		return result
	}
	variance := 0.0
	for _, value := range values {
		variance += (value - mean) * (value - mean)
	}
	deviation := math.Sqrt(variance / float64(len(values)-1))
	margin := 1.96 * deviation / math.Sqrt(float64(len(values)))
	low, high := mean-margin, mean+margin
	result.Stddev, result.CI95Low, result.CI95High = &deviation, &low, &high
	return result
}

func seedMeans(attempts []ComparisonAttempt, value func(ComparisonAttempt) *float64) map[string]float64 {
	totals, counts := make(map[string]float64), make(map[string]int)
	for _, attempt := range attempts {
		if !attempt.Available {
			continue
		}
		if point := value(attempt); point != nil {
			totals[attempt.Seed] += *point
			counts[attempt.Seed]++
		}
	}
	for seed := range totals {
		totals[seed] /= float64(counts[seed])
	}
	return totals
}

func orderedValues(values map[string]float64) []float64 {
	seeds := make([]string, 0, len(values))
	for seed := range values {
		seeds = append(seeds, seed)
	}
	sort.Strings(seeds)
	result := make([]float64, 0, len(seeds))
	for _, seed := range seeds {
		result = append(result, values[seed])
	}
	return result
}

func buildVariantStats(attempts []ComparisonAttempt) ([]VariantStats, []PairedStats) {
	groups := make(map[string][]ComparisonAttempt)
	var order []string
	for _, attempt := range attempts {
		if _, exists := groups[attempt.VariantID]; !exists {
			order = append(order, attempt.VariantID)
		}
		groups[attempt.VariantID] = append(groups[attempt.VariantID], attempt)
	}
	variants, paired := make([]VariantStats, 0), make([]PairedStats, 0)
	goodputs := make(map[string]map[string]float64)
	baseline := make(map[string]string)
	for _, id := range order {
		group := groups[id]
		first := group[0]
		goodput := seedMeans(group, func(a ComparisonAttempt) *float64 { return a.GoodputBytesPerSecond })
		success := seedMeans(group, func(a ComparisonAttempt) *float64 {
			total := a.Succeeded + a.Failed + a.InProgress
			if total == 0 {
				return nil
			}
			value := 100 * float64(a.Succeeded) / float64(total)
			return &value
		})
		p99 := seedMeans(group, func(a ComparisonAttempt) *float64 {
			if a.P99Nanoseconds == nil {
				return nil
			}
			value, err := strconv.ParseFloat(*a.P99Nanoseconds, 64)
			if err != nil {
				return nil
			}
			return &value
		})
		uniqueSeeds := make(map[string]bool)
		for _, attempt := range group {
			if attempt.Available {
				uniqueSeeds[attempt.Seed] = true
			}
		}
		variants = append(variants, VariantStats{
			VariantID:        id,
			Scenario:         first.Scenario,
			Algorithm:        first.Algorithm,
			WeightPolicy:     first.WeightPolicy,
			Runs:             len(group),
			IndependentSeeds: len(uniqueSeeds),
			Goodput:          comparisonStatistic(orderedValues(goodput)),
			SuccessRate:      comparisonStatistic(orderedValues(success)),
			P99Nanoseconds:   comparisonStatistic(orderedValues(p99)),
		})
		goodputs[id] = goodput
		// Only variants with a common base scenario are paired. The matrix
		// includes workload identity in Scenario, keeping different loads apart.
		base, exists := baseline[first.Scenario]
		if !exists {
			baseline[first.Scenario] = id
			continue
		}
		var differences []float64
		for seed, value := range goodput {
			if reference, exists := goodputs[base][seed]; exists {
				differences = append(differences, value-reference)
			}
		}
		sort.Float64s(differences)
		paired = append(paired, PairedStats{
			BaselineVariantID:    base,
			VariantID:            id,
			IndependentSeedPairs: len(differences),
			GoodputDifference:    comparisonStatistic(differences),
		})
	}
	return variants, paired
}
