package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/simubiz/api/internal/database"
)

type ExpenseHandler struct {
	db *database.CompatDB
}

type CreateExpenseRequest struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Type     string  `json:"type"`
}

type ExpenseResponse struct {
	ID         string  `json:"id"`
	BusinessID string  `json:"businessId"`
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Amount     float64 `json:"amount"`
	Type       string  `json:"type"`
	CreatedAt  string  `json:"createdAt"`
}

func NewExpenseHandler(db *database.CompatDB) *ExpenseHandler {
	return &ExpenseHandler{db: db}
}

func (h *ExpenseHandler) Create(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	var req CreateExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" || req.Type == "" {
		writeError(w, http.StatusBadRequest, "Name and type are required")
		return
	}

	if req.Type != "FIXED" && req.Type != "VARIABLE" {
		writeError(w, http.StatusBadRequest, "Type must be FIXED or VARIABLE")
		return
	}

	id := uuid.New().String()
	now := time.Now()

	_, err := h.db.ExecContext(r.Context(),
		`INSERT INTO expenses (id, business_id, name, category, amount, type, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		id, businessID, req.Name, req.Category, req.Amount, req.Type, now,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create expense")
		return
	}

	writeJSON(w, http.StatusCreated, ExpenseResponse{
		ID:         id,
		BusinessID: businessID,
		Name:       req.Name,
		Category:   req.Category,
		Amount:     req.Amount,
		Type:       req.Type,
		CreatedAt:  now.Format(time.RFC3339),
	})
}

func (h *ExpenseHandler) List(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, business_id, name, category, amount, type, created_at
		 FROM expenses WHERE business_id = $1 ORDER BY created_at DESC`, businessID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list expenses")
		return
	}
	defer rows.Close()

	var expenses []ExpenseResponse
	for rows.Next() {
		var e ExpenseResponse
		var createdAt time.Time
		err := rows.Scan(&e.ID, &e.BusinessID, &e.Name, &e.Category, &e.Amount, &e.Type, &createdAt)
		if err != nil {
			continue
		}
		e.CreatedAt = createdAt.Format(time.RFC3339)
		expenses = append(expenses, e)
	}

	if expenses == nil {
		expenses = []ExpenseResponse{}
	}

	writeJSON(w, http.StatusOK, expenses)
}

func (h *ExpenseHandler) Update(w http.ResponseWriter, r *http.Request) {
	expenseID := chi.URLParam(r, "expenseID")

	var req CreateExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	_, err := h.db.ExecContext(r.Context(),
		`UPDATE expenses SET name = $1, category = $2, amount = $3, type = $4
		 WHERE id = $5`,
		req.Name, req.Category, req.Amount, req.Type, expenseID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update expense")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *ExpenseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	expenseID := chi.URLParam(r, "expenseID")

	_, err := h.db.ExecContext(r.Context(), `DELETE FROM expenses WHERE id = $1`, expenseID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete expense")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
