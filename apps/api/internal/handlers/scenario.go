package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/simubiz/api/internal/database"
)

type ScenarioHandler struct {
	db *database.CompatDB
}

type CreateScenarioRequest struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Type        string          `json:"type"`
	Parameters  json.RawMessage `json:"parameters"`
}

type ScenarioResponse struct {
	ID          string          `json:"id"`
	BusinessID  string          `json:"businessId"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Type        string          `json:"type"`
	Parameters  json.RawMessage `json:"parameters"`
	CreatedAt   string          `json:"createdAt"`
}

func NewScenarioHandler(db *database.CompatDB) *ScenarioHandler {
	return &ScenarioHandler{db: db}
}

func (h *ScenarioHandler) Create(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	var req CreateScenarioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" || req.Type == "" {
		writeError(w, http.StatusBadRequest, "Name and type are required")
		return
	}

	id := uuid.New().String()
	now := time.Now()

	_, err := h.db.ExecContext(r.Context(),
		`INSERT INTO scenarios (id, business_id, name, description, type, parameters, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		id, businessID, req.Name, req.Description, req.Type, req.Parameters, now,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create scenario")
		return
	}

	writeJSON(w, http.StatusCreated, ScenarioResponse{
		ID:          id,
		BusinessID:  businessID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Parameters:  req.Parameters,
		CreatedAt:   now.Format(time.RFC3339),
	})
}

func (h *ScenarioHandler) List(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, business_id, name, description, type, parameters, created_at
		 FROM scenarios WHERE business_id = $1 ORDER BY created_at DESC`, businessID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list scenarios")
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
