package simulation

type HealthScore struct {
	Overall               int            `json:"overall"`
	FinancialHealth       ScoreComponent `json:"financialHealth"`
	Growth                ScoreComponent `json:"growth"`
	Profitability         ScoreComponent `json:"profitability"`
	OperationalEfficiency ScoreComponent `json:"operationalEfficiency"`
	CustomerStability     ScoreComponent `json:"customerStability"`
	Risk                  ScoreComponent `json:"risk"`
	Explanation           string         `json:"explanation"`
}

type ScoreComponent struct {
	Score       int    `json:"score"`
	Reason      string `json:"reason"`
	Benchmark   string `json:"benchmark"`
}

func CalculateHealthScore(state BusinessState, historicalData []BusinessState) HealthScore {
	financial := calculateFinancialHealth(state)
	profitability := calculateProfitabilityScore(state)
	operational := calculateOperationalEfficiency(state)
	customer := calculateCustomerStability(state, historicalData)
	risk := calculateRiskScore(state)
	growth := calculateGrowthScore(state, historicalData)

	overall := int(float64(financial.Score)*0.25 + float64(profitability.Score)*0.25 + float64(operational.Score)*0.20 + float64(customer.Score)*0.15 + float64(risk.Score)*0.05 + float64(growth.Score)*0.10)

	return HealthScore{
		Overall:               overall,
		FinancialHealth:       financial,
		Growth:                growth,
		Profitability:         profitability,
		OperationalEfficiency: operational,
		CustomerStability:     customer,
		Risk:                  risk,
		Explanation:           generateExplanation(overall, financial, profitability, operational),
	}
}

func calculateFinancialHealth(state BusinessState) ScoreComponent {
	score := 50

	if state.NetProfit > 0 {
		score += 20
	}
	if state.NetMargin > 10 {
		score += 10
	}
	if state.NetMargin > 20 {
		score += 10
	}
	if state.GrossMargin > 50 {
		score += 10
	}

	reason := "Moderate financial position"
	if state.NetProfit > 0 && state.NetMargin > 15 {
		reason = "Strong profitability with healthy margins"
	} else if state.NetProfit <= 0 {
		reason = "Operating at a loss"
		score = 25
	}

	return ScoreComponent{
		Score:     clamp(score, 0, 100),
		Reason:    reason,
		Benchmark: "Net margin > 15% is healthy for most industries",
	}
}

func calculateProfitabilityScore(state BusinessState) ScoreComponent {
	score := 50

	if state.NetMargin > 0 {
		score += 10
	}
	if state.NetMargin > 10 {
		score += 10
	}
	if state.NetMargin > 20 {
		score += 10
	}
	if state.GrossMargin > 40 {
		score += 10
	}
	if state.GrossMargin > 60 {
		score += 10
	}
	if state.NetMargin < 0 {
		score = 20
	}
	if state.NetMargin < 5 && state.NetMargin >= 0 {
		score = 35
	}

	reason := "Acceptable profitability"
	if state.NetMargin > 20 {
		reason = "Excellent profit margins"
	} else if state.NetMargin > 10 {
		reason = "Good profit margins"
	} else if state.NetMargin < 0 {
		reason = "Currently unprofitable"
	}

	return ScoreComponent{
		Score:     clamp(score, 0, 100),
		Reason:    reason,
		Benchmark: "Gross margin > 40%, Net margin > 10%",
	}
}

func calculateOperationalEfficiency(state BusinessState) ScoreComponent {
	score := 60

	cogsRatio := 0.0
	if state.Revenue > 0 {
		cogsRatio = state.COGS / state.Revenue
	}

	if cogsRatio < 0.3 {
		score += 20
	} else if cogsRatio < 0.5 {
		score += 10
	} else if cogsRatio > 0.7 {
		score -= 20
	}

	opexRatio := 0.0
	if state.Revenue > 0 {
		opexRatio = state.OperatingExpenses / state.Revenue
	}

	if opexRatio < 0.2 {
		score += 15
	} else if opexRatio < 0.35 {
		score += 5
	} else if opexRatio > 0.5 {
		score -= 15
	}

	reason := "Average operational efficiency"
	if cogsRatio < 0.4 && opexRatio < 0.25 {
		reason = "Highly efficient cost structure"
	} else if cogsRatio > 0.6 {
		reason = "High cost of goods relative to revenue"
	}

	return ScoreComponent{
		Score:     clamp(score, 0, 100),
		Reason:    reason,
		Benchmark: "COGS < 50%, Operating expenses < 30% of revenue",
	}
}

func calculateCustomerStability(state BusinessState, historical []BusinessState) ScoreComponent {
	score := 60

	if state.Customers > 0 {
		score += 10
	}
	if state.AvgOrderValue > 10 {
		score += 5
	}
	if state.AvgOrderValue > 20 {
		score += 5
	}

	if len(historical) >= 3 {
		trend := calculateTrend(historical)
		if trend > 0 {
			score += 15
		} else if trend < -0.1 {
			score -= 15
		}
	}

	reason := "Stable customer base"
	if state.Customers > 1000 {
		reason = "Large, established customer base"
	} else if state.Customers < 100 {
		reason = "Small customer base - higher risk"
		score -= 10
	}

	return ScoreComponent{
		Score:     clamp(score, 0, 100),
		Reason:    reason,
		Benchmark: "Consistent or growing customer count",
	}
}

func calculateRiskScore(state BusinessState) ScoreComponent {
	score := 70
	risks := 0

	cogsRatio := 0.0
	if state.Revenue > 0 {
		cogsRatio = state.COGS / state.Revenue
	}

	if cogsRatio > 0.7 {
		risks++
		score -= 15
	}
	if state.NetProfit < 0 {
		risks++
		score -= 20
	}
	if state.NetMargin >= 0 && state.NetMargin < 5 {
		risks++
		score -= 5
	}
	if state.Customers < 100 {
		risks++
		score -= 10
	}

	reason := "Low risk profile"
	if risks == 0 {
		reason = "No significant risk factors detected"
	} else if risks == 1 {
		reason = "One risk factor identified"
	} else {
		reason = "Multiple risk factors detected"
	}

	return ScoreComponent{
		Score:     clamp(score, 0, 100),
		Reason:    reason,
		Benchmark: "No high-risk factors",
	}
}

func calculateGrowthScore(state BusinessState, historical []BusinessState) ScoreComponent {
	score := 50

	if len(historical) >= 2 {
		trend := calculateTrend(historical)
		if trend > 0.1 {
			score += 30
		} else if trend > 0 {
			score += 15
		} else if trend < -0.1 {
			score -= 20
		} else if trend < 0 {
			score -= 10
		}
	}

	reason := "Insufficient historical data for growth analysis"
	if len(historical) >= 3 {
		trend := calculateTrend(historical)
		if trend > 0.1 {
			reason = "Strong positive growth trend"
		} else if trend > 0 {
			reason = "Moderate growth"
		} else if trend < 0 {
			reason = "Declining trend detected"
		} else {
			reason = "Stable performance"
		}
	}

	return ScoreComponent{
		Score:     clamp(score, 0, 100),
		Reason:    reason,
		Benchmark: "Consistent month-over-month growth",
	}
}

func calculateTrend(data []BusinessState) float64 {
	if len(data) < 2 {
		return 0
	}

	n := len(data)
	first := data[0].Revenue
	last := data[n-1].Revenue

	if first == 0 {
		return 0
	}
	return (last - first) / first
}

func generateExplanation(overall int, financial, profitability, operational ScoreComponent) string {
	if overall >= 80 {
		return "Your business is in strong health. Financial metrics are solid with good profitability and operational efficiency."
	} else if overall >= 60 {
		return "Your business shows reasonable health. Key areas like " + financial.Reason + " contribute to the overall score."
	} else if overall >= 40 {
		return "Your business has some areas that need attention. Focus on improving " + profitability.Reason + " and operational efficiency."
	}
	return "Your business faces significant challenges. Prioritize addressing the core financial issues: " + financial.Reason
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
