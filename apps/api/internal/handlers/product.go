package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/simubiz/api/internal/database"
)

type ProductHandler struct {
	db *database.CompatDB
}

type CreateProductRequest struct {
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
	Cost       float64 `json:"cost"`
	UnitsSold  int     `json:"unitsSold"`
	Category   string  `json:"category"`
}

type ProductResponse struct {
	ID         string  `json:"id"`
	BusinessID string  `json:"businessId"`
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
	Cost       float64 `json:"cost"`
	UnitsSold  int     `json:"unitsSold"`
	Category   string  `json:"category"`
	CreatedAt  string  `json:"createdAt"`
}

func NewProductHandler(db *database.CompatDB) *ProductHandler {
	return &ProductHandler{db: db}
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "Product name is required")
		return
	}

	id := uuid.New().String()
	now := time.Now()

	_, err := h.db.ExecContext(r.Context(),
		`INSERT INTO products (id, business_id, name, price, cost, units_sold, category, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, businessID, req.Name, req.Price, req.Cost, req.UnitsSold, req.Category, now,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create product")
		return
	}

	writeJSON(w, http.StatusCreated, ProductResponse{
		ID:         id,
		BusinessID: businessID,
		Name:       req.Name,
		Price:      req.Price,
		Cost:       req.Cost,
		UnitsSold:  req.UnitsSold,
		Category:   req.Category,
		CreatedAt:  now.Format(time.RFC3339),
	})
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	businessID := chi.URLParam(r, "businessID")

	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, business_id, name, price, cost, units_sold, category, created_at
		 FROM products WHERE business_id = $1 ORDER BY created_at DESC`, businessID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list products")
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

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productID")

	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	_, err := h.db.ExecContext(r.Context(),
		`UPDATE products SET name = $1, price = $2, cost = $3, units_sold = $4, category = $5
		 WHERE id = $6`,
		req.Name, req.Price, req.Cost, req.UnitsSold, req.Category, productID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update product")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productID")

	_, err := h.db.ExecContext(r.Context(), `DELETE FROM products WHERE id = $1`, productID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
