package simulation

type RiskLevel string

const (
	RiskHigh   RiskLevel = "high"
	RiskMedium RiskLevel = "medium"
	RiskLow    RiskLevel = "low"
)

type RiskEngine struct{}

type DetailedRisk struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Level       RiskLevel `json:"level"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Metric      string    `json:"metric"`
	Threshold   float64   `json:"threshold"`
	Current     float64   `json:"current"`
	Action      string    `json:"action"`
}

func NewRiskEngine() *RiskEngine {
	return &RiskEngine{}
}

func (r *RiskEngine) Analyze(state BusinessState, projected *BusinessState) []DetailedRisk {
	var risks []DetailedRisk

	risks = append(risks, r.checkCashFlowRisk(state, projected)...)
	risks = append(risks, r.checkProfitabilityRisk(state, projected)...)
	risks = append(risks, r.checkCostStructureRisk(state, projected)...)
	risks = append(risks, r.checkMarginRisk(state, projected)...)
	risks = append(risks, r.checkCustomerConcentrationRisk(state)...)
	risks = append(risks, r.checkExpenseGrowthRisk(state, projected)...)
	risks = append(risks, r.checkProductDependencyRisk(state)...)

	return risks
}

func (r *RiskEngine) checkCashFlowRisk(state BusinessState, projected *BusinessState) []DetailedRisk {
	var risks []DetailedRisk

	if state.NetProfit < 0 {
		risks = append(risks, DetailedRisk{
			ID:          "cash-flow-negative",
			Type:        "CASH_FLOW",
			Level:       RiskHigh,
			Title:       "Negative Cash Flow",
			Description: "Business is operating at a loss, depleting cash reserves",
			Metric:      "Net Profit",
			Threshold:   0,
			Current:     state.NetProfit,
			Action:      "Reduce expenses or increase revenue to reach break-even",
		})
	}

	if projected != nil && projected.NetProfit < 0 && state.NetProfit >= 0 {
		risks = append(risks, DetailedRisk{
			ID:          "cash-flow-projected-negative",
			Type:        "CASH_FLOW",
			Level:       RiskHigh,
			Title:       "Projected Cash Flow Risk",
			Description: "This scenario would result in negative cash flow",
			Metric:      "Projected Net Profit",
			Threshold:   0,
			Current:     projected.NetProfit,
			Action:      "Consider modifying the scenario to maintain positive cash flow",
		})
	}

	return risks
}

func (r *RiskEngine) checkProfitabilityRisk(state BusinessState, projected *BusinessState) []DetailedRisk {
	var risks []DetailedRisk

	if state.NetMargin < 5 && state.NetMargin >= 0 {
		risks = append(risks, DetailedRisk{
			ID:          "profitability-low-margin",
			Type:        "PROFITABILITY",
			Level:       RiskMedium,
			Title:       "Low Profit Margin",
			Description: "Net margin is below 5%, leaving little room for error",
			Metric:      "Net Margin",
			Threshold:   5,
			Current:     state.NetMargin,
			Action:      "Review pricing strategy and cost structure to improve margins",
		})
	}

	if state.NetMargin < 0 {
		risks = append(risks, DetailedRisk{
			ID:          "profitability-negative",
			Type:        "PROFITABILITY",
			Level:       RiskHigh,
			Title:       "Unprofitable Operations",
			Description: "Business is currently operating at a loss",
			Metric:      "Net Margin",
			Threshold:   0,
			Current:     state.NetMargin,
			Action:      "Immediate cost reduction or revenue increase required",
		})
	}

	return risks
}

func (r *RiskEngine) checkCostStructureRisk(state BusinessState, projected *BusinessState) []DetailedRisk {
	var risks []DetailedRisk

	cogsRatio := 0.0
	if state.Revenue > 0 {
		cogsRatio = (state.COGS / state.Revenue) * 100
	}

	if cogsRatio > 70 {
		risks = append(risks, DetailedRisk{
			ID:          "cost-high-cogs",
			Type:        "COST_STRUCTURE",
			Level:       RiskHigh,
			Title:       "High COGS Ratio",
			Description: "Cost of goods sold exceeds 70% of revenue",
			Metric:      "COGS Ratio",
			Threshold:   70,
			Current:     cogsRatio,
			Action:      "Negotiate with suppliers or increase prices to improve COGS ratio",
		})
	} else if cogsRatio > 55 {
		risks = append(risks, DetailedRisk{
			ID:          "cost-moderate-cogs",
			Type:        "COST_STRUCTURE",
			Level:       RiskMedium,
			Title:       "Moderate COGS Ratio",
			Description: "COGS is above 55% of revenue, approaching warning threshold",
			Metric:      "COGS Ratio",
			Threshold:   55,
			Current:     cogsRatio,
			Action:      "Monitor supplier costs and consider bulk purchasing",
		})
	}

	return risks
}

func (r *RiskEngine) checkMarginRisk(state BusinessState, projected *BusinessState) []DetailedRisk {
	var risks []DetailedRisk

	opexRatio := 0.0
	if state.Revenue > 0 {
		opexRatio = (state.OperatingExpenses / state.Revenue) * 100
	}

	if opexRatio > 50 {
		risks = append(risks, DetailedRisk{
			ID:          "cost-high-opex",
			Type:        "OPERATING_COSTS",
			Level:       RiskMedium,
			Title:       "High Operating Expenses",
			Description: "Operating expenses exceed 50% of revenue",
			Metric:      "Operating Expense Ratio",
			Threshold:   50,
			Current:     opexRatio,
			Action:      "Review fixed and variable expenses for optimization opportunities",
		})
	}

	return risks
}

func (r *RiskEngine) checkCustomerConcentrationRisk(state BusinessState) []DetailedRisk {
	var risks []DetailedRisk

	if state.Customers < 100 {
		risks = append(risks, DetailedRisk{
			ID:          "customer-low-count",
			Type:        "CUSTOMER_CONCENTRATION",
			Level:       RiskMedium,
			Title:       "Low Customer Count",
			Description: "Small customer base increases dependency risk",
			Metric:      "Monthly Customers",
			Threshold:   100,
			Current:     float64(state.Customers),
			Action:      "Diversify customer acquisition channels",
		})
	}

	return risks
}

func (r *RiskEngine) checkExpenseGrowthRisk(state BusinessState, projected *BusinessState) []DetailedRisk {
	var risks []DetailedRisk

	if projected != nil && projected.OperatingExpenses > state.OperatingExpenses*1.2 {
		increase := ((projected.OperatingExpenses - state.OperatingExpenses) / state.OperatingExpenses) * 100
		risks = append(risks, DetailedRisk{
			ID:          "expense-rapid-growth",
			Type:        "EXPENSE_GROWTH",
			Level:       RiskMedium,
			Title:       "Rapid Expense Growth",
			Description: "Operating expenses projected to increase significantly",
			Metric:      "Expense Increase",
			Threshold:   20,
			Current:     increase,
			Action:      "Ensure revenue growth can sustain the increased cost base",
		})
	}

	return risks
}

func (r *RiskEngine) checkProductDependencyRisk(state BusinessState) []DetailedRisk {
	var risks []DetailedRisk

	if len(state.Products) == 1 {
		risks = append(risks, DetailedRisk{
			ID:          "product-single-dependency",
			Type:        "PRODUCT_DEPENDENCY",
			Level:       RiskMedium,
			Title:       "Single Product Dependency",
			Description: "Business relies on a single product for all revenue",
			Metric:      "Product Count",
			Threshold:   2,
			Current:     1,
			Action:      "Diversify product offerings to reduce dependency risk",
		})
	} else if len(state.Products) == 2 {
		risks = append(risks, DetailedRisk{
			ID:          "product-low-diversification",
			Type:        "PRODUCT_DEPENDENCY",
			Level:       RiskLow,
			Title:       "Limited Product Diversification",
			Description: "Only two products - consider expanding the product line",
			Metric:      "Product Count",
			Threshold:   3,
			Current:     2,
			Action:      "Consider adding complementary products",
		})
	}

	return risks
}
