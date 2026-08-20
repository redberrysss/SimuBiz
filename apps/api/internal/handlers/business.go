package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/simubiz/api/internal/database"
)

type BusinessHandler struct {
	db *database.CompatDB
}

type CreateBusinessRequest struct {
	Name     string `json:"name"`
	Industry string `json:"industry"`
	Country  string `json:"country"`
	Currency string `json:"currency"`
}

type BusinessResponse struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Industry        string  `json:"industry"`
	Country         string  `json:"country"`
	Currency        string  `json:"currency"`
	MonthlyRevenue  float64 `json:"monthlyRevenue"`
	AvgOrderValue   float64 `json:"avgOrderValue"`
	MonthlyCustomers int    `json:"monthlyCustomers"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

func NewBusinessHandler(db *database.CompatDB) *BusinessHandler {
	return &BusinessHandler{db: db}
}

func (h *BusinessHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r.Context())

	var req CreateBusinessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" || req.Industry == "" || req.Country == "" || req.Currency == "" {
		writeError(w, http.StatusBadRequest, "Name, industry, country, and currency are required")
		return
	}

	id := uuid.New().String()
	now := time.Now()

	_, err := h.db.ExecContext(r.Context(),
		`INSERT INTO businesses (id, user_id, name, industry, country, currency, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, userID, req.Name, req.Industry, req.Country, req.Currency, now, now,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create business")
		return
	}

	business := BusinessResponse{
		ID:        id,
		Name:      req.Name,
		Industry:  req.Industry,
		Country:   req.Country,
		Currency:  req.Currency,
		CreatedAt: now.Format(time.RFC3339),
		UpdatedAt: now.Format(time.RFC3339),
	}

	writeJSON(w, http.StatusCreated, business)
}

func (h *BusinessHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r.Context())

	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, name, industry, country, currency,
		        COALESCE(monthly_revenue, 0), COALESCE(avg_order_value, 0), COALESCE(monthly_customers, 0),
		        created_at, updated_at
		 FROM businesses WHERE user_id = $1 ORDER BY created_at DESC`, userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list businesses")
		return
	}
	defer rows.Close()

	var businesses []BusinessResponse
	for rows.Next() {
		var b BusinessResponse
		var createdAt, updatedAt time.Time
		err := rows.Scan(&b.ID, &b.Name, &b.Industry, &b.Country, &b.Currency,
			&b.MonthlyRevenue, &b.AvgOrderValue, &b.MonthlyCustomers,
			&createdAt, &updatedAt)
		if err != nil {
			continue
		}
		b.CreatedAt = createdAt.Format(time.RFC3339)
		b.UpdatedAt = updatedAt.Format(time.RFC3339)
		businesses = append(businesses, b)
	}

	if businesses == nil {
		businesses = []BusinessResponse{}
	}

	writeJSON(w, http.StatusOK, businesses)
}

func (h *BusinessHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r.Context())
	businessID := chi.URLParam(r, "businessID")

	var b BusinessResponse
	var createdAt, updatedAt time.Time
	err := h.db.QueryRowContext(r.Context(),
		`SELECT id, name, industry, country, currency,
		        COALESCE(monthly_revenue, 0), COALESCE(avg_order_value, 0), COALESCE(monthly_customers, 0),
		        created_at, updated_at
		 FROM businesses WHERE id = $1 AND user_id = $2`, businessID, userID,
	).Scan(&b.ID, &b.Name, &b.Industry, &b.Country, &b.Currency,
		&b.MonthlyRevenue, &b.AvgOrderValue, &b.MonthlyCustomers,
		&createdAt, &updatedAt)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Business not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get business")
		return
	}

	b.CreatedAt = createdAt.Format(time.RFC3339)
	b.UpdatedAt = updatedAt.Format(time.RFC3339)

	writeJSON(w, http.StatusOK, b)
}

func (h *BusinessHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r.Context())
	businessID := chi.URLParam(r, "businessID")

	var req CreateBusinessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	_, err := h.db.ExecContext(r.Context(),
		`UPDATE businesses SET name = $1, industry = $2, country = $3, currency = $4, updated_at = $5
		 WHERE id = $6 AND user_id = $7`,
		req.Name, req.Industry, req.Country, req.Currency, time.Now(), businessID, userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update business")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *BusinessHandler) GetDemo(w http.ResponseWriter, r *http.Request) {
	var b BusinessResponse
	var createdAt, updatedAt time.Time
	err := h.db.QueryRowContext(r.Context(),
		`SELECT id, name, industry, country, currency,
		        COALESCE(monthly_revenue, 0), COALESCE(avg_order_value, 0), COALESCE(monthly_customers, 0),
		        created_at, updated_at
		 FROM businesses WHERE is_demo = 1 LIMIT 1`,
	).Scan(&b.ID, &b.Name, &b.Industry, &b.Country, &b.Currency,
		&b.MonthlyRevenue, &b.AvgOrderValue, &b.MonthlyCustomers,
		&createdAt, &updatedAt)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Demo business not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get demo business")
		return
	}

	b.CreatedAt = createdAt.Format(time.RFC3339)
	b.UpdatedAt = updatedAt.Format(time.RFC3339)

	writeJSON(w, http.StatusOK, b)
}

func (h *BusinessHandler) GetDemoProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, business_id, name, price, cost, units_sold, category, created_at
		 FROM products WHERE business_id = (SELECT id FROM businesses WHERE is_demo = true LIMIT 1)
		 ORDER BY created_at DESC`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list demo products")
		return
	}
	defer rows.Close()

	var products []ProductResponse
	for rows.Next() {
		var p ProductResponse
		var createdAt time.Time
		err := rows.Scan(&p.ID, &p.BusinessID, &p.Name, &p.Price, &p.Cost, &p.UnitsSold, &p.Category, &createdAt)
		if err != nil {
			continue
		}
		p.CreatedAt = createdAt.Format(time.RFC3339)
		products = append(products, p)
	}

	if products == nil {
		products = []ProductResponse{}
	}

	writeJSON(w, http.StatusOK, products)
}

func (h *BusinessHandler) GetDemoScenarios(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, business_id, name, description, type, parameters, created_at
		 FROM scenarios WHERE business_id = (SELECT id FROM businesses WHERE is_demo = true LIMIT 1)
		 ORDER BY created_at DESC`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list demo scenarios")
		return
	}
	defer rows.Close()

	var scenarios []ScenarioResponse
	for rows.Next() {
		var s ScenarioResponse
		var createdAt time.Time
		err := rows.Scan(&s.ID, &s.BusinessID, &s.Name, &s.Description, &s.Type, &s.Parameters, &createdAt)
		if err != nil {
			continue
		}
		s.CreatedAt = createdAt.Format(time.RFC3339)
		scenarios = append(scenarios, s)
	}

	if scenarios == nil {
		scenarios = []ScenarioResponse{}
	}

	writeJSON(w, http.StatusOK, scenarios)
}
