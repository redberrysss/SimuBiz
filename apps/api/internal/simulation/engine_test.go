package simulation

import (
	"math"
	"testing"
)

func getTestState() BusinessState {
	return BusinessState{
		Revenue:           48000,
		COGS:              21600,
		GrossProfit:       26400,
		OperatingExpenses: 14400,
		NetProfit:         12000,
		GrossMargin:       55.0,
		NetMargin:         25.0,
		Customers:         3840,
		AvgOrderValue:     12.5,
		Products: []Product{
			{Name: "Kopi O", Price: 5.50, Cost: 1.80, UnitsSold: 1800},
			{Name: "Teh Tarik", Price: 6.00, Cost: 2.00, UnitsSold: 1500},
			{Name: "Iced Latte", Price: 12.00, Cost: 4.50, UnitsSold: 800},
		},
		Expenses: []Expense{
			{Name: "Rent", Amount: 8500, Type: "FIXED"},
			{Name: "Utilities", Amount: 1800, Type: "FIXED"},
			{Name: "Marketing", Amount: 1200, Type: "VARIABLE"},
		},
		Employees: []Employee{
			{Role: "Barista", Salary: 2800, Count: 3},
			{Role: "Manager", Salary: 3500, Count: 1},
		},
	}
}

func approxEqual(a, b, epsilon float64) bool {
	return math.Abs(a-b) < epsilon
}

func TestCalculateFinancials(t *testing.T) {
	state := getTestState()
	CalculateFinancials(&state)

	if !approxEqual(state.GrossProfit, 26400, 0.01) {
		t.Errorf("Expected GrossProfit ~26400, got %f", state.GrossProfit)
	}

	if !approxEqual(state.NetProfit, 12000, 0.01) {
		t.Errorf("Expected NetProfit ~12000, got %f", state.NetProfit)
	}

	if !approxEqual(state.GrossMargin, 55.0, 0.01) {
		t.Errorf("Expected GrossMargin ~55.0, got %f", state.GrossMargin)
	}

	if !approxEqual(state.NetMargin, 25.0, 0.01) {
		t.Errorf("Expected NetMargin ~25.0, got %f", state.NetMargin)
	}
}

func TestPriceIncreaseLowElasticity(t *testing.T) {
	state := getTestState()
	percent := 10.0
	elasticity := -0.5

	result := Simulate(state, ScenarioParams{
		PriceChangePercent: &percent,
		DemandElasticity:   &elasticity,
	})

	// Price +10%, demand -5% (10% * -0.5)
	// Revenue should increase because price increase outweighs demand decrease
	if result.Projected.Revenue <= state.Revenue {
		t.Errorf("Expected revenue to increase with 10%% price increase and low elasticity, got %f vs %f",
			result.Projected.Revenue, state.Revenue)
	}

	if result.Projected.Customers >= state.Customers {
		t.Errorf("Expected customers to decrease, got %d vs %d",
			result.Projected.Customers, state.Customers)
	}
}

func TestPriceIncreaseHighElasticity(t *testing.T) {
	state := getTestState()
	percent := 10.0
	elasticity := -2.0

	result := Simulate(state, ScenarioParams{
		PriceChangePercent: &percent,
		DemandElasticity:   &elasticity,
	})

	// Price +10%, demand -20% (10% * -2.0)
	// Revenue should decrease because demand drop outweighs price increase
	if result.Projected.Revenue >= state.Revenue {
		t.Errorf("Expected revenue to decrease with high elasticity, got %f vs %f",
			result.Projected.Revenue, state.Revenue)
	}

	// Customers should decrease significantly
	if result.Projected.Customers >= state.Customers {
		t.Errorf("Expected customers to decrease, got %d vs %d",
			result.Projected.Customers, state.Customers)
	}
}

func TestPriceDecrease(t *testing.T) {
	state := getTestState()
	percent := -5.0
	elasticity := -1.5

	result := Simulate(state, ScenarioParams{
		PriceChangePercent: &percent,
		DemandElasticity:   &elasticity,
	})

	// Price -5%, demand +7.5% (5% * 1.5)
	if result.Projected.Customers <= state.Customers {
		t.Errorf("Expected customers to increase with price decrease")
	}
}

func TestSalesDecline(t *testing.T) {
	state := getTestState()
	decline := -20.0

	result := Simulate(state, ScenarioParams{
		SalesChangePercent: &decline,
	})

	expectedRevenue := state.Revenue * 0.8
	if !approxEqual(result.Projected.Revenue, expectedRevenue, 0.01) {
		t.Errorf("Expected revenue %f, got %f", expectedRevenue, result.Projected.Revenue)
	}

	expectedCOGS := state.COGS * 0.8
	if !approxEqual(result.Projected.COGS, expectedCOGS, 0.01) {
		t.Errorf("Expected COGS %f, got %f", expectedCOGS, result.Projected.COGS)
	}

	expectedCustomers := int(float64(state.Customers) * 0.8)
	if result.Projected.Customers != expectedCustomers {
		t.Errorf("Expected customers %d, got %d", expectedCustomers, result.Projected.Customers)
	}
}

func TestHireEmployee(t *testing.T) {
	state := getTestState()
	newEmployees := 2
	salary := 2800.0

	result := Simulate(state, ScenarioParams{
		EmployeeChange: &newEmployees,
		SalaryChange:   &salary,
	})

	expectedExpenses := state.OperatingExpenses + float64(newEmployees)*salary
	if !approxEqual(result.Projected.OperatingExpenses, expectedExpenses, 0.01) {
		t.Errorf("Expected operating expenses %f, got %f",
			expectedExpenses, result.Projected.OperatingExpenses)
	}

	if result.Projected.NetProfit >= state.NetProfit {
		t.Errorf("Expected net profit to decrease")
	}
}

func TestRentIncrease(t *testing.T) {
	state := getTestState()
	rentIncrease := 2000.0

	result := Simulate(state, ScenarioParams{
		RentChange: &rentIncrease,
	})

	expectedExpenses := state.OperatingExpenses + rentIncrease
	if !approxEqual(result.Projected.OperatingExpenses, expectedExpenses, 0.01) {
		t.Errorf("Expected operating expenses %f, got %f",
			expectedExpenses, result.Projected.OperatingExpenses)
	}

	if result.Projected.NetProfit >= state.NetProfit {
		t.Errorf("Expected net profit to decrease")
	}
}

func TestSupplierCostIncrease(t *testing.T) {
	state := getTestState()
	increasePercent := 15.0

	result := Simulate(state, ScenarioParams{
		SupplierCostPercent: &increasePercent,
	})

	expectedCOGS := state.COGS * 1.15
	if !approxEqual(result.Projected.COGS, expectedCOGS, 0.01) {
		t.Errorf("Expected COGS %f, got %f", expectedCOGS, result.Projected.COGS)
	}

	if result.Projected.NetProfit >= state.NetProfit {
		t.Errorf("Expected net profit to decrease")
	}
}

func TestNegativeRevenue(t *testing.T) {
	state := BusinessState{
		Revenue:           0,
		COGS:              0,
		OperatingExpenses: 5000,
		Customers:         0,
	}
	CalculateFinancials(&state)

	if !approxEqual(state.NetProfit, -5000, 0.01) {
		t.Errorf("Expected NetProfit -5000 with zero revenue, got %f", state.NetProfit)
	}

	if state.GrossMargin != 0 {
		t.Errorf("Expected GrossMargin 0 with zero revenue, got %f", state.GrossMargin)
	}
}

func TestZeroCustomers(t *testing.T) {
	state := getTestState()
	state.Customers = 0
	percent := 10.0
	elasticity := -1.5

	result := Simulate(state, ScenarioParams{
		PriceChangePercent: &percent,
		DemandElasticity:   &elasticity,
	})

	if result.Projected.Customers != 0 {
		t.Errorf("Expected 0 customers, got %d", result.Projected.Customers)
	}
}

func TestLargePriceIncrease(t *testing.T) {
	state := getTestState()
	percent := 50.0
	elasticity := -1.5

	result := Simulate(state, ScenarioParams{
		PriceChangePercent: &percent,
		DemandElasticity:   &elasticity,
	})

	if result.Projected.Revenue < 0 {
		t.Errorf("Expected non-negative revenue, got %f", result.Projected.Revenue)
	}
}

func TestRiskDetectionNegativeProfit(t *testing.T) {
	state := BusinessState{
		Revenue:           10000,
		COGS:              8000,
		OperatingExpenses: 3000,
		Customers:         100,
	}
	CalculateFinancials(&state)

	result := Simulate(state, ScenarioParams{})

	hasProfitabilityRisk := false
	for _, r := range result.Risks {
		if r.Type == "PROFITABILITY" {
			hasProfitabilityRisk = true
		}
	}

	if !hasProfitabilityRisk {
		t.Error("Expected profitability risk for negative profit")
	}
}

func TestMarginRisk(t *testing.T) {
	state := BusinessState{
		Revenue:           100000,
		COGS:              60000,
		OperatingExpenses: 36000,
		Customers:         1000,
	}
	CalculateFinancials(&state)

	// Net margin = 4%, which is below 5%
	if state.NetMargin >= 5 {
		t.Errorf("Expected net margin below 5%%, got %f", state.NetMargin)
	}

	result := Simulate(state, ScenarioParams{})

	hasMarginRisk := false
	for _, r := range result.Risks {
		if r.Type == "MARGIN" {
			hasMarginRisk = true
		}
	}

	if !hasMarginRisk {
		t.Error("Expected margin risk for low margin")
	}
}

func TestCostStructureRisk(t *testing.T) {
	state := BusinessState{
		Revenue:           100000,
		COGS:              80000,
		OperatingExpenses: 10000,
		Customers:         1000,
	}
	CalculateFinancials(&state)

	result := Simulate(state, ScenarioParams{})

	hasCostRisk := false
	for _, r := range result.Risks {
		if r.Type == "COST_STRUCTURE" {
			hasCostRisk = true
		}
	}

	if !hasCostRisk {
		t.Error("Expected cost structure risk for high COGS ratio")
	}
}

func TestOperatingCostRisk(t *testing.T) {
	state := BusinessState{
		Revenue:           100000,
		COGS:              40000,
		OperatingExpenses: 55000,
		Customers:         1000,
	}
	CalculateFinancials(&state)

	result := Simulate(state, ScenarioParams{})

	hasOpCostRisk := false
	for _, r := range result.Risks {
		if r.Type == "OPERATING_COSTS" {
			hasOpCostRisk = true
		}
	}

	if !hasOpCostRisk {
		t.Error("Expected operating cost risk when expenses > 50% of revenue")
	}
}

func TestMonteCarloRanges(t *testing.T) {
	state := getTestState()

	for _, priceChange := range []float64{-10, -5, 0, 5, 10, 15, 20} {
		percent := priceChange
		elasticity := -1.5
		result := Simulate(state, ScenarioParams{
			PriceChangePercent: &percent,
			DemandElasticity:   &elasticity,
		})

		if result.Projected.Revenue < 0 {
			t.Errorf("Revenue should not be negative at price change %.1f%%", priceChange)
		}
	}
}

func TestBreakevenAnalysis(t *testing.T) {
	state := getTestState()

	// With current state, profit is positive
	if state.NetProfit <= 0 {
		t.Error("Expected positive net profit for breakeven test")
	}

	// Increase expenses to push below breakeven
	largeIncrease := 15000.0
	result := Simulate(state, ScenarioParams{
		RentChange: &largeIncrease,
	})

	if result.Projected.NetProfit >= 0 {
		t.Error("Expected negative profit after large expense increase")
	}

	// Verify the direction is negative
	for _, c := range result.Changes {
		if c.Metric == "Net Profit" {
			if c.Direction != "negative" {
				t.Errorf("Expected negative direction for net profit, got %s", c.Direction)
			}
		}
	}
}

func BenchmarkSimulate(b *testing.B) {
	state := getTestState()
	percent := 10.0
	elasticity := -1.5

	for i := 0; i < b.N; i++ {
		Simulate(state, ScenarioParams{
			PriceChangePercent: &percent,
			DemandElasticity:   &elasticity,
		})
	}
}
