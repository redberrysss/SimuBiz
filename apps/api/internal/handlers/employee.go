package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/simubiz/api/internal/database"
)

type EmployeeHandler struct {
	db *database.CompatDB
}

type CreateEmployeeRequest struct {
	Role    string  `json:"role"`
	Salary  float64 `json:"salary"`
	Count   int     `json:"count"`
}

type EmployeeResponse struct {
	ID         string  `json:"id"`
	BusinessID string  `json:"businessId"`
	Role       string  `json:"role"`
	Salary     float64 `json:"salary"`
	Count      int     `json:"count"`
	CreatedAt  string  `json:"createdAt"`
}

func NewEmployeeHandler(db *database.CompatDB) *EmployeeHandler {
	return &EmployeeHandler{db: db}
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	var req CreateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Role == "" {
		writeError(w, http.StatusBadRequest, "Role is required")
		return
	}

	if req.Count <= 0 {
		req.Count = 1
	}

	id := uuid.New().String()
	now := time.Now()

	_, err := h.db.ExecContext(r.Context(),
		`INSERT INTO employees (id, business_id, role, salary, count, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		id, businessID, req.Role, req.Salary, req.Count, now,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create employee")
		return
	}

	writeJSON(w, http.StatusCreated, EmployeeResponse{
		ID:         id,
		BusinessID: businessID,
		Role:       req.Role,
		Salary:     req.Salary,
		Count:      req.Count,
		CreatedAt:  now.Format(time.RFC3339),
	})
}

func (h *EmployeeHandler) List(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, business_id, role, salary, count, created_at
		 FROM employees WHERE business_id = $1 ORDER BY created_at DESC`, businessID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list employees")
		return
	}
	defer rows.Close()

	var employees []EmployeeResponse
	for rows.Next() {
		var e EmployeeResponse
		var createdAt time.Time
		err := rows.Scan(&e.ID, &e.BusinessID, &e.Role, &e.Salary, &e.Count, &createdAt)
		if err != nil {
			continue
		}
		e.CreatedAt = createdAt.Format(time.RFC3339)
		employees = append(employees, e)
	}

	if employees == nil {
		employees = []EmployeeResponse{}
	}

	writeJSON(w, http.StatusOK, employees)
}

func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	employeeID := chi.URLParam(r, "employeeID")

	var req CreateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	_, err := h.db.ExecContext(r.Context(),
		`UPDATE employees SET role = $1, salary = $2, count = $3
		 WHERE id = $4`,
		req.Role, req.Salary, req.Count, employeeID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update employee")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	employeeID := chi.URLParam(r, "employeeID")

	_, err := h.db.ExecContext(r.Context(), `DELETE FROM employees WHERE id = $1`, employeeID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete employee")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
