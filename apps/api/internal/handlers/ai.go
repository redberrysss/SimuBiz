package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/simubiz/api/internal/ai"
	"github.com/simubiz/api/internal/config"
	"github.com/simubiz/api/internal/database"
)

type AIHandler struct {
	db  *database.CompatDB
	cfg *config.Config
	ai  *ai.Client
}

type AnalyzeRequest struct {
	BusinessID   string                   `json:"businessId"`
	ScenarioID   string                   `json:"scenarioId"`
	ChatHistory  []ai.ChatMessage         `json:"chatHistory"`
	UserMessage  string                   `json:"userMessage,omitempty"`
}

type ChatRequest struct {
	BusinessID  string           `json:"businessId"`
	ChatHistory []ai.ChatMessage `json:"chatHistory"`
	UserMessage string           `json:"userMessage"`
}

func NewAIHandler(db *database.CompatDB, cfg *config.Config) *AIHandler {
	aiClient := ai.NewClient(cfg.OpenAIAPIKey, cfg.OpenAIModel)
	return &AIHandler{db: db, cfg: cfg, ai: aiClient}
}

func (h *AIHandler) Analyze(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r.Context())

	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	businessID := req.BusinessID
	if businessID == "" {
		writeError(w, http.StatusBadRequest, "businessId is required")
		return
	}

	var exists bool
	h.db.QueryRowContext(r.Context(),
		`SELECT EXISTS(SELECT 1 FROM businesses WHERE id = $1 AND user_id = $2)`,
		businessID, userID,
	).Scan(&exists)

	if !exists {
		writeError(w, http.StatusNotFound, "Business not found")
		return
	}

	var businessName, industry, currency string
	err := h.db.QueryRowContext(r.Context(),
		`SELECT name, industry, currency FROM businesses WHERE id = $1`, businessID,
	).Scan(&businessName, &industry, &currency)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load business")
		return
	}

	metrics := h.loadMetrics(businessID)

	var scenarioParams map[string]interface{}
	var scenarioType string
	if req.ScenarioID != "" {
		h.db.QueryRowContext(r.Context(),
			`SELECT type, parameters FROM scenarios WHERE id = $1`, req.ScenarioID,
		).Scan(&scenarioType, &scenarioParams)
	}

	aiReq := ai.AnalysisRequest{
		BusinessName:    businessName,
		Industry:        industry,
		Currency:        currency,
		CurrentMetrics:  metrics,
		ScenarioType:    scenarioType,
		ScenarioParams:  scenarioParams,
		ChatHistory:     req.ChatHistory,
		UserMessage:     req.UserMessage,
	}

	result, err := h.ai.AnalyzeBusiness(aiReq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "AI analysis failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *AIHandler) Chat(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r.Context())

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	businessID := req.BusinessID
	if businessID == "" {
		writeError(w, http.StatusBadRequest, "businessId is required")
		return
	}

	var exists bool
	h.db.QueryRowContext(r.Context(),
		`SELECT EXISTS(SELECT 1 FROM businesses WHERE id = $1 AND user_id = $2)`,
		businessID, userID,
	).Scan(&exists)

	if !exists {
		writeError(w, http.StatusNotFound, "Business not found")
		return
	}

	var businessName, industry, currency string
	h.db.QueryRowContext(r.Context(),
		`SELECT name, industry, currency FROM businesses WHERE id = $1`, businessID,
	).Scan(&businessName, &industry, &currency)

	metrics := h.loadMetrics(businessID)

	aiReq := ai.AnalysisRequest{
		BusinessName:   businessName,
		Industry:       industry,
		Currency:       currency,
		CurrentMetrics: metrics,
		ChatHistory:    req.ChatHistory,
		UserMessage:    req.UserMessage,
	}

	result, err := h.ai.Chat(aiReq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "AI chat failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *AIHandler) loadMetrics(businessID string) map[string]float64 {
	metrics := make(map[string]float64)

	var revenue, avgOrder float64
	var customers int
	h.db.QueryRow(`SELECT COALESCE(SUM(price * units_sold), 0) FROM products WHERE business_id = $1`, businessID).Scan(&revenue)
	h.db.QueryRow(`SELECT COALESCE(avg_order_value, 0) FROM businesses WHERE id = $1`, businessID).Scan(&avgOrder)
	h.db.QueryRow(`SELECT COALESCE(monthly_customers, 0) FROM businesses WHERE id = $1`, businessID).Scan(&customers)

	var cogs float64
	h.db.QueryRow(`SELECT COALESCE(SUM(cost * units_sold), 0) FROM products WHERE business_id = $1`, businessID).Scan(&cogs)

	var expenses float64
	h.db.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE business_id = $1`, businessID).Scan(&expenses)

	var empCosts float64
	h.db.QueryRow(`SELECT COALESCE(SUM(salary * count), 0) FROM employees WHERE business_id = $1`, businessID).Scan(&empCosts)

	profit := revenue - cogs - expenses - empCosts
	margin := 0.0
	if revenue > 0 {
		margin = (profit / revenue) * 100
	}

	metrics["revenue"] = revenue
	metrics["cogs"] = cogs
	metrics["gross_profit"] = revenue - cogs
	metrics["expenses"] = expenses
	metrics["employee_costs"] = empCosts
	metrics["net_profit"] = profit
	metrics["gross_margin"] = 0
	if revenue > 0 {
		metrics["gross_margin"] = ((revenue - cogs) / revenue) * 100
	}
	metrics["net_margin"] = margin
	metrics["customers"] = float64(customers)
	metrics["avg_order_value"] = avgOrder

	return metrics
}
