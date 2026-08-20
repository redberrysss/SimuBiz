package simulation

import (
	"math"
	"math/rand"
	"sort"
)

type SensitivityPoint struct {
	ParameterChange float64
	Revenue         float64
	Profit          float64
	Customers       float64
}

type SensitivityResult struct {
	ParameterName string
	Points        []SensitivityPoint
	BaseRevenue   float64
	BaseProfit    float64
	BaseCustomers float64
}

func RunSensitivityAnalysis(
	state BusinessState,
	parameterName string,
	changes []float64,
	applyParam func(state *BusinessState, change float64),
) SensitivityResult {
	result := SensitivityResult{
		ParameterName: parameterName,
		BaseRevenue:   state.Revenue,
		BaseProfit:    state.NetProfit,
		BaseCustomers: float64(state.Customers),
	}

	for _, change := range changes {
		modified := state
		applyParam(&modified, change)
		CalculateFinancials(&modified)

		result.Points = append(result.Points, SensitivityPoint{
			ParameterChange: change,
			Revenue:         modified.Revenue,
			Profit:          modified.NetProfit,
			Customers:       float64(modified.Customers),
		})
	}

	return result
}

func RunFullSensitivity(state BusinessState) []SensitivityResult {
	var results []SensitivityResult

	priceChanges := []float64{-15, -10, -5, 0, 5, 10, 15}
	results = append(results, RunSensitivityAnalysis(state, "Price Change (%)", priceChanges,
		func(s *BusinessState, change float64) {
			elasticity := -1.5
			priceMultiplier := 1.0 + (change / 100)
			demandMultiplier := 1.0 + (change * elasticity / 100)
			newCustomers := int(float64(s.Customers) * demandMultiplier)
			if s.Customers > 0 {
				avgRev := s.Revenue / float64(s.Customers)
				s.Revenue = avgRev * float64(newCustomers) * priceMultiplier
			}
			s.Customers = newCustomers
		},
	))

	salesChanges := []float64{-20, -10, -5, 0, 5, 10, 20}
	results = append(results, RunSensitivityAnalysis(state, "Sales Volume Change (%)", salesChanges,
		func(s *BusinessState, change float64) {
			multiplier := 1.0 + (change / 100)
			s.Revenue = state.Revenue * multiplier
			s.COGS = state.COGS * multiplier
			s.Customers = int(float64(state.Customers) * multiplier)
		},
	))

	costChanges := []float64{-15, -10, -5, 0, 5, 10, 15}
	results = append(results, RunSensitivityAnalysis(state, "Supplier Cost Change (%)", costChanges,
		func(s *BusinessState, change float64) {
			multiplier := 1.0 + (change / 100)
			s.COGS = state.COGS * multiplier
		},
	))

	rentChanges := []float64{-3000, -2000, -1000, 0, 1000, 2000, 3000}
	results = append(results, RunSensitivityAnalysis(state, "Rent Change (RM)", rentChanges,
		func(s *BusinessState, change float64) {
			s.OperatingExpenses = state.OperatingExpenses + change
		},
	))

	return results
}

type MonteCarloParams struct {
	Iterations        int
	PriceChangeRange  [2]float64 // min, max
	DemandRange       [2]float64 // min, max
	CostRange         [2]float64 // min, max
	SalesVolumeRange  [2]float64 // min, max
}

type MonteCarloResult struct {
	Iterations          int
	ProfitDistribution  []float64
	RevenueDistribution []float64
	MeanProfit          float64
	MedianProfit        float64
	StdDevProfit        float64
	MinProfit           float64
	MaxProfit           float64
	ProbPositiveProfit  float64
	ProbNegativeCashFlow float64
	ProfitPercentiles   map[string]float64
	RevenuePercentiles  map[string]float64
}

func RunMonteCarlo(state BusinessState, params MonteCarloParams) MonteCarloResult {
	if params.Iterations <= 0 {
		params.Iterations = 1000
	}

	profitDist := make([]float64, params.Iterations)
	revenueDist := make([]float64, params.Iterations)

	positiveCount := 0
	negativeCashCount := 0

	for i := 0; i < params.Iterations; i++ {
		simState := state

		priceChange := randomRange(params.PriceChangeRange[0], params.PriceChangeRange[1])
		demandChange := randomRange(params.DemandRange[0], params.DemandRange[1])
		costChange := randomRange(params.CostRange[0], params.CostRange[1])
		volumeChange := randomRange(params.SalesVolumeRange[0], params.SalesVolumeRange[1])

		priceMultiplier := 1.0 + (priceChange / 100)
		demandMultiplier := 1.0 + (demandChange / 100)
		costMultiplier := 1.0 + (costChange / 100)
		volumeMultiplier := 1.0 + (volumeChange / 100)

		if state.Customers > 0 {
			newCustomers := int(float64(state.Customers) * demandMultiplier * volumeMultiplier)
			avgRev := state.Revenue / float64(state.Customers)
			simState.Revenue = avgRev * float64(newCustomers) * priceMultiplier
			simState.Customers = newCustomers
		} else {
			simState.Revenue = state.Revenue * priceMultiplier * volumeMultiplier
		}

		simState.COGS = state.COGS * costMultiplier * volumeMultiplier

		CalculateFinancials(&simState)

		profitDist[i] = simState.NetProfit
		revenueDist[i] = simState.Revenue

		if simState.NetProfit > 0 {
			positiveCount++
		}
		if simState.NetProfit < 0 {
			negativeCashCount++
		}
	}

	sort.Float64s(profitDist)
	sort.Float64s(revenueDist)

	return MonteCarloResult{
		Iterations:           params.Iterations,
		ProfitDistribution:   profitDist,
		RevenueDistribution:  revenueDist,
		MeanProfit:           mean(profitDist),
		MedianProfit:         percentile(profitDist, 50),
		StdDevProfit:         stddev(profitDist),
		MinProfit:            profitDist[0],
		MaxProfit:            profitDist[len(profitDist)-1],
		ProbPositiveProfit:   float64(positiveCount) / float64(params.Iterations) * 100,
		ProbNegativeCashFlow: float64(negativeCashCount) / float64(params.Iterations) * 100,
		ProfitPercentiles: map[string]float64{
			"p10": percentile(profitDist, 10),
			"p25": percentile(profitDist, 25),
			"p50": percentile(profitDist, 50),
			"p75": percentile(profitDist, 75),
			"p90": percentile(profitDist, 90),
		},
		RevenuePercentiles: map[string]float64{
			"p10": percentile(revenueDist, 10),
			"p25": percentile(revenueDist, 25),
			"p50": percentile(revenueDist, 50),
			"p75": percentile(revenueDist, 75),
			"p90": percentile(revenueDist, 90),
		},
	}
}

func randomRange(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func mean(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

func stddev(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	m := mean(data)
	sum := 0.0
	for _, v := range data {
		sum += (v - m) * (v - m)
	}
	return math.Sqrt(sum / float64(len(data)))
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	idx := (p / 100) * float64(len(sorted)-1)
	lower := int(idx)
	upper := lower + 1
	if upper >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	frac := idx - float64(lower)
	return sorted[lower]*(1-frac) + sorted[upper]*frac
}
