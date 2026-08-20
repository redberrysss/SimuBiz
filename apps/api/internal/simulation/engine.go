package simulation

import (
	"math"
)

type BusinessState struct {
	Revenue           float64
	COGS              float64
	GrossProfit       float64
	OperatingExpenses float64
	NetProfit         float64
	GrossMargin       float64
	NetMargin         float64
	Customers         int
	AvgOrderValue     float64
	Products          []Product
	Expenses          []Expense
	Employees         []Employee
}

type Product struct {
	Name      string
	Price     float64
	Cost      float64
	UnitsSold int
}

type Expense struct {
	Name   string
	Amount float64
	Type   string // FIXED or VARIABLE
}

type Employee struct {
	Role   string
	Salary float64
	Count  int
}

type ScenarioParams struct {
	PriceChangePercent  *float64
	DemandElasticity    *float64
	SalesChangePercent  *float64
	EmployeeChange      *int
	SalaryChange        *float64
	SalaryChangePercent *float64
	RentChange          *float64
	SupplierCostPercent *float64
	SupplierCostChange  *float64
}

type SimulationResult struct {
	Current    BusinessState
	Projected  BusinessState
	Changes    []MetricChange
	Assumptions []string
	Risks      []RiskAlert
}

type MetricChange struct {
	Metric    string
	Current   float64
	Projected float64
	Change    float64
	Direction string
}

type RiskAlert struct {
	Type    string
	Level   string
	Message string
}

func CalculateFinancials(state *BusinessState) {
	state.GrossProfit = state.Revenue - state.COGS

	if state.Revenue > 0 {
		state.GrossMargin = (state.GrossProfit / state.Revenue) * 100
	}

	state.NetProfit = state.GrossProfit - state.OperatingExpenses

	if state.Revenue > 0 {
		state.NetMargin = (state.NetProfit / state.Revenue) * 100
	}
}

func Simulate(state BusinessState, params ScenarioParams) SimulationResult {
	projected := state
	var assumptions []string

	if params.PriceChangePercent != nil {
		projected, assumptions = applyPriceChange(state, params)
	} else if params.SalesChangePercent != nil {
		projected, assumptions = applySalesChange(state, params)
	} else if params.EmployeeChange != nil || params.SalaryChangePercent != nil {
		projected, assumptions = applyEmployeeChange(state, params)
	} else if params.RentChange != nil {
		projected, assumptions = applyRentChange(state, params)
	} else if params.SupplierCostPercent != nil || params.SupplierCostChange != nil {
		projected, assumptions = applySupplierCostChange(state, params)
	}

	CalculateFinancials(&projected)

	changes := calculateChanges(state, projected)
	risks := analyzeRisks(projected)

	return SimulationResult{
		Current:    state,
		Projected:  projected,
		Changes:    changes,
		Assumptions: assumptions,
		Risks:      risks,
	}
}

func applyPriceChange(state BusinessState, params ScenarioParams) (BusinessState, []string) {
	projected := state
	var assumptions []string

	priceMultiplier := 1.0 + (*params.PriceChangePercent / 100)
	assumptions = append(assumptions, "Price changed by "+formatPercent(*params.PriceChangePercent))

	elasticity := -1.5
	if params.DemandElasticity != nil {
		elasticity = *params.DemandElasticity
	}
	assumptions = append(assumptions, "Demand elasticity: "+formatFloat(elasticity))

	demandChangePercent := *params.PriceChangePercent * elasticity
	demandMultiplier := 1.0 + (demandChangePercent / 100)
	projected.Customers = int(float64(state.Customers) * demandMultiplier)
	assumptions = append(assumptions, "Demand changed by "+formatPercent(demandChangePercent))

	if state.Customers > 0 {
		avgRevenue := state.Revenue / float64(state.Customers)
		projected.Revenue = avgRevenue * float64(projected.Customers) * priceMultiplier
	} else {
		projected.Revenue = state.Revenue * priceMultiplier
	}

	return projected, assumptions
}

func applySalesChange(state BusinessState, params ScenarioParams) (BusinessState, []string) {
	projected := state
	var assumptions []string

	multiplier := 1.0 + (*params.SalesChangePercent / 100)
	assumptions = append(assumptions, "Sales volume changed by "+formatPercent(*params.SalesChangePercent))

	projected.Revenue = state.Revenue * multiplier
	projected.COGS = state.COGS * multiplier
	projected.Customers = int(float64(state.Customers) * multiplier)

	return projected, assumptions
}

func applyEmployeeChange(state BusinessState, params ScenarioParams) (BusinessState, []string) {
	projected := state
	var assumptions []string

	additionalCost := 0.0
	if params.EmployeeChange != nil && params.SalaryChange != nil {
		additionalCost = float64(*params.EmployeeChange) * *params.SalaryChange
		assumptions = append(assumptions, "Added "+itoa(*params.EmployeeChange)+" employees")
		assumptions = append(assumptions, "Additional monthly cost: "+formatCurrency(additionalCost))
	}

	if params.SalaryChangePercent != nil {
		currentSalaryCost := 0.0
		for _, e := range state.Employees {
			currentSalaryCost += e.Salary * float64(e.Count)
		}
		additionalCost = currentSalaryCost * (*params.SalaryChangePercent / 100)
		assumptions = append(assumptions, "Salary increased by "+formatPercent(*params.SalaryChangePercent))
	}

	projected.OperatingExpenses = state.OperatingExpenses + additionalCost

	return projected, assumptions
}

func applyRentChange(state BusinessState, params ScenarioParams) (BusinessState, []string) {
	projected := state
	var assumptions []string

	projected.OperatingExpenses = state.OperatingExpenses + *params.RentChange
	assumptions = append(assumptions, "Rent changed by "+formatCurrency(*params.RentChange))

	return projected, assumptions
}

func applySupplierCostChange(state BusinessState, params ScenarioParams) (BusinessState, []string) {
	projected := state
	var assumptions []string

	if params.SupplierCostPercent != nil {
		multiplier := 1.0 + (*params.SupplierCostPercent / 100)
		projected.COGS = state.COGS * multiplier
		assumptions = append(assumptions, "Supplier costs changed by "+formatPercent(*params.SupplierCostPercent))
	} else if params.SupplierCostChange != nil {
		projected.COGS = state.COGS + *params.SupplierCostChange
		assumptions = append(assumptions, "Supplier costs changed by "+formatCurrency(*params.SupplierCostChange))
	}

	return projected, assumptions
}

func calculateChanges(current, projected BusinessState) []MetricChange {
	metrics := []struct {
		name     string
		current  float64
		projected float64
	}{
		{"Revenue", current.Revenue, projected.Revenue},
		{"COGS", current.COGS, projected.COGS},
		{"Gross Profit", current.GrossProfit, projected.GrossProfit},
		{"Operating Expenses", current.OperatingExpenses, projected.OperatingExpenses},
		{"Net Profit", current.NetProfit, projected.NetProfit},
		{"Gross Margin", current.GrossMargin, projected.GrossMargin},
		{"Net Margin", current.NetMargin, projected.NetMargin},
		{"Customers", float64(current.Customers), float64(projected.Customers)},
	}

	var changes []MetricChange
	for _, m := range metrics {
		change := 0.0
		if m.current != 0 {
			change = ((m.projected - m.current) / math.Abs(m.current)) * 100
		}

		direction := "neutral"
		if change > 0.5 {
			direction = "positive"
		} else if change < -0.5 {
			direction = "negative"
		}

		changes = append(changes, MetricChange{
			Metric:    m.name,
			Current:   m.current,
			Projected: m.projected,
			Change:    math.Round(change*100) / 100,
			Direction: direction,
		})
	}

	return changes
}

func analyzeRisks(state BusinessState) []RiskAlert {
	var risks []RiskAlert

	if state.NetProfit < 0 {
		risks = append(risks, RiskAlert{
			Type:    "PROFITABILITY",
			Level:   "high",
			Message: "Projected net profit is negative",
		})
	}

	if state.NetMargin >= 0 && state.NetMargin < 5 {
		risks = append(risks, RiskAlert{
			Type:    "MARGIN",
			Level:   "medium",
			Message: "Net margin is below 5%",
		})
	}

	cogsRatio := 0.0
	if state.Revenue > 0 {
		cogsRatio = (state.COGS / state.Revenue) * 100
	}
	if cogsRatio > 70 {
		risks = append(risks, RiskAlert{
			Type:    "COST_STRUCTURE",
			Level:   "high",
			Message: "COGS ratio exceeds 70% of revenue",
		})
	}

	if state.Revenue > 0 && state.OperatingExpenses/state.Revenue > 0.5 {
		risks = append(risks, RiskAlert{
			Type:    "OPERATING_COSTS",
			Level:   "medium",
			Message: "Operating expenses exceed 50% of revenue",
		})
	}

	return risks
}

func formatPercent(v float64) string {
	if v >= 0 {
		return "+" + formatFloat(v) + "%"
	}
	return formatFloat(v) + "%"
}

func formatFloat(v float64) string {
	if v == float64(int(v)) {
		return itoa(int(v))
	}
	s := ""
	neg := v < 0
	if neg {
		v = -v
	}

	intPart := int(v)
	decPart := v - float64(intPart)

	s = itoa(intPart)

	if decPart > 0 {
		decStr := ""
		for i := 0; i < 2; i++ {
			decPart *= 10
			d := int(decPart)
			decStr += itoa(d)
			decPart -= float64(d)
		}
		s += "." + decStr
	}

	if neg {
		s = "-" + s
	}
	return s
}

func formatCurrency(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}

	s := "RM" + formatFloat(v)
	if neg {
		s = "-RM" + formatFloat(v)
	}
	return s
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
