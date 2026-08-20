package handlers

import (
	"database/sql"
	"encoding/json"
	"math"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/simubiz/api/internal/database"
	"github.com/simubiz/api/internal/simulation"
)

type SimulationHandler struct {
	db *database.CompatDB
}

type SimulationResult struct {
	ID           string                    `json:"id"`
	ScenarioID   string                    `json:"scenarioId"`
	BusinessID   string                    `json:"businessId"`
	Current      simulation.BusinessState  `json:"current"`
	Projected    simulation.BusinessState  `json:"projected"`
	Changes      []simulation.MetricChange `json:"changes"`
	Assumptions  []string                  `json:"assumptions"`
	RiskAnalysis []simulation.RiskAlert    `json:"riskAnalysis"`
	CreatedAt    string                    `json:"createdAt"`
}

type ScenarioParams struct {
	PriceChange         *float64 `json:"priceChange,omitempty"`
	PriceChangePercent  *float64 `json:"priceChangePercent,omitempty"`
	DemandChange        *float64 `json:"demandChange,omitempty"`
	DemandElasticity    *float64 `json:"demandElasticity,omitempty"`
	SalesChangePercent  *float64 `json:"salesChangePercent,omitempty"`
	EmployeeChange      *int     `json:"employeeChange,omitempty"`
	SalaryChange        *float64 `json:"salaryChange,omitempty"`
	SalaryChangePercent *float64 `json:"salaryChangePercent,omitempty"`
	RentChange          *float64 `json:"rentChange,omitempty"`
	SupplierCostChange  *float64 `json:"supplierCostChange,omitempty"`
	SupplierCostPercent *float64 `json:"supplierCostPercent,omitempty"`
	MarketingChange     *float64 `json:"marketingChange,omitempty"`
}

func NewSimulationHandler(db *database.CompatDB) *SimulationHandler {
	return &SimulationHandler{db: db}
}

func (h *SimulationHandler) Run(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r.Context())
	businessID := chi.URLParam(r, "businessID")
	scenarioID := chi.URLParam(r, "scenarioID")

	var exists bool
	err := h.db.QueryRowContext(r.Context(),
		`SELECT EXISTS(SELECT 1 FROM businesses WHERE id = $1 AND user_id = $2)`,
		businessID, userID,
	).Scan(&exists)

	if err != nil || !exists {
		writeError(w, http.StatusNotFound, "Business not found")
		return
	}

	var params json.RawMessage
	var scenarioType, scenarioName string
	err = h.db.QueryRowContext(r.Context(),
		`SELECT type, name, parameters FROM scenarios WHERE id = $1 AND business_id = $2`,
		scenarioID, businessID,
	).Scan(&scenarioType, &scenarioName, &params)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Scenario not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get scenario")
		return
	}

	current, err := h.loadBusinessState(businessID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load business state")
		return
	}

	var scenarioParams ScenarioParams
	if err := json.Unmarshal(params, &scenarioParams); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scenario parameters")
		return
	}

	simParams := convertToSimParams(scenarioParams)
	result := simulation.Simulate(current, simParams)

	simResult := SimulationResult{
		ID:           uuid.New().String(),
		ScenarioID:   scenarioID,
		BusinessID:   businessID,
		Current:      result.Current,
		Projected:    result.Projected,
		Changes:      result.Changes,
		Assumptions:  result.Assumptions,
		RiskAnalysis: result.Risks,
		CreatedAt:    time.Now().Format(time.RFC3339),
	}

	resultJSON, _ := json.Marshal(simResult)
	_, _ = h.db.ExecContext(r.Context(),
		`INSERT INTO scenario_results (id, scenario_id, business_id, result_data, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		simResult.ID, scenarioID, businessID, resultJSON, time.Now(),
	)

	writeJSON(w, http.StatusOK, simResult)
}

func (h *SimulationHandler) GetResults(w http.ResponseWriter, r *http.Request) {
	scenarioID := chi.URLParam(r, "scenarioID")

	var resultData json.RawMessage
	err := h.db.QueryRowContext(r.Context(),
		`SELECT result_data FROM scenario_results WHERE scenario_id = $1
		 ORDER BY created_at DESC LIMIT 1`, scenarioID,
	).Scan(&resultData)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "No simulation results found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get results")
		return
	}

	var result SimulationResult
	if err := json.Unmarshal(resultData, &result); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to parse results")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *SimulationHandler) GetHealthScore(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	state, err := h.loadBusinessState(businessID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load business state")
		return
	}

	health := simulation.CalculateHealthScore(state, nil)
	writeJSON(w, http.StatusOK, health)
}

func (h *SimulationHandler) GetSensitivity(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	state, err := h.loadBusinessState(businessID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load business state")
		return
	}

	results := simulation.RunFullSensitivity(state)
	writeJSON(w, http.StatusOK, results)
}

func (h *SimulationHandler) RunMonteCarlo(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	state, err := h.loadBusinessState(businessID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load business state")
		return
	}

	var params simulation.MonteCarloParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		params = simulation.MonteCarloParams{
			Iterations:       1000,
			PriceChangeRange: [2]float64{-10, 15},
			DemandRange:      [2]float64{-15, 10},
			CostRange:        [2]float64{-5, 15},
			SalesVolumeRange: [2]float64{-10, 10},
		}
	}

	if params.Iterations <= 0 || params.Iterations > 10000 {
		params.Iterations = 1000
	}

	result := simulation.RunMonteCarlo(state, params)
	writeJSON(w, http.StatusOK, result)
}

func (h *SimulationHandler) CompareScenarios(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	var req struct {
		ScenarioIDs []string `json:"scenarioIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	if len(req.ScenarioIDs) < 2 {
		writeError(w, http.StatusBadRequest, "At least 2 scenarios required for comparison")
		return
	}

	type ScenarioComparison struct {
		Name       string                `json:"name"`
		Type       string                `json:"type"`
		Parameters json.RawMessage       `json:"parameters"`
		Result     *SimulationResult     `json:"result,omitempty"`
	}

	var comparisons []ScenarioComparison

	for _, sid := range req.ScenarioIDs {
		var name, scenarioType string
		var params json.RawMessage

		err := h.db.QueryRowContext(r.Context(),
			`SELECT name, type, parameters FROM scenarios WHERE id = $1 AND business_id = $2`,
			sid, businessID,
		).Scan(&name, &scenarioType, &params)

		if err != nil {
			continue
		}

		comp := ScenarioComparison{
			Name:       name,
			Type:       scenarioType,
			Parameters: params,
		}

		var resultData json.RawMessage
		err = h.db.QueryRowContext(r.Context(),
			`SELECT result_data FROM scenario_results WHERE scenario_id = $1
			 ORDER BY created_at DESC LIMIT 1`, sid,
		).Scan(&resultData)

		if err == nil {
			var result SimulationResult
			if json.Unmarshal(resultData, &result) == nil {
				comp.Result = &result
			}
		}

		comparisons = append(comparisons, comp)
	}

	writeJSON(w, http.StatusOK, comparisons)
}

func (h *SimulationHandler) loadBusinessState(businessID string) (simulation.BusinessState, error) {
	var s simulation.BusinessState

	err := h.db.QueryRow(`
		SELECT COALESCE(SUM(price * units_sold), 0)
		FROM products WHERE business_id = $1
	`, businessID).Scan(&s.Revenue)
	if err != nil {
		return s, err
	}

	err = h.db.QueryRow(`
		SELECT COALESCE(SUM(cost * units_sold), 0)
		FROM products WHERE business_id = $1
	`, businessID).Scan(&s.COGS)
	if err != nil {
		return s, err
	}

	var totalExpenses float64
	err = h.db.QueryRow(`
		SELECT COALESCE(SUM(amount), 0)
		FROM expenses WHERE business_id = $1
	`, businessID).Scan(&totalExpenses)
	if err != nil {
		return s, err
	}

	var employeeCosts float64
	err = h.db.QueryRow(`
		SELECT COALESCE(SUM(salary * count), 0)
		FROM employees WHERE business_id = $1
	`, businessID).Scan(&employeeCosts)
	if err != nil {
		return s, err
	}

	err = h.db.QueryRow(`
		SELECT COALESCE(SUM(monthly_customers), 0)
		FROM businesses WHERE id = $1
	`, businessID).Scan(&s.Customers)
	if err != nil {
		return s, err
	}

	err = h.db.QueryRow(`
		SELECT COALESCE(avg_order_value, 0)
		FROM businesses WHERE id = $1
	`, businessID).Scan(&s.AvgOrderValue)
	if err != nil {
		return s, err
	}

	s.OperatingExpenses = totalExpenses + employeeCosts

	// Load products
	rows, err := h.db.Query(`
		SELECT name, price, cost, units_sold
		FROM products WHERE business_id = $1
	`, businessID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var p simulation.Product
			if rows.Scan(&p.Name, &p.Price, &p.Cost, &p.UnitsSold) == nil {
				s.Products = append(s.Products, p)
			}
		}
	}

	// Load expenses
	expRows, err := h.db.Query(`
		SELECT name, amount, type
		FROM expenses WHERE business_id = $1
	`, businessID)
	if err == nil {
		defer expRows.Close()
		for expRows.Next() {
			var e simulation.Expense
			if expRows.Scan(&e.Name, &e.Amount, &e.Type) == nil {
				s.Expenses = append(s.Expenses, e)
			}
		}
	}

	// Load employees
	empRows, err := h.db.Query(`
		SELECT role, salary, count
		FROM employees WHERE business_id = $1
	`, businessID)
	if err == nil {
		defer empRows.Close()
		for empRows.Next() {
			var emp simulation.Employee
			if empRows.Scan(&emp.Role, &emp.Salary, &emp.Count) == nil {
				s.Employees = append(s.Employees, emp)
			}
		}
	}

	simulation.CalculateFinancials(&s)

	return s, nil
}

func convertToSimParams(p ScenarioParams) simulation.ScenarioParams {
	return simulation.ScenarioParams{
		PriceChangePercent:  p.PriceChangePercent,
		DemandElasticity:    p.DemandElasticity,
		SalesChangePercent:  p.SalesChangePercent,
		EmployeeChange:      p.EmployeeChange,
		SalaryChange:        p.SalaryChange,
		SalaryChangePercent: p.SalaryChangePercent,
		RentChange:          p.RentChange,
		SupplierCostPercent: p.SupplierCostPercent,
		SupplierCostChange:  p.SupplierCostChange,
	}
}

func formatCurrency(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := "RM" + formatFloat(v)
	if neg {
		return "-" + s
	}
	return s
}

func formatFloat(v float64) string {
	if v == float64(int(v)) {
		return itoa(int(v))
	}
	s := ""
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

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}
