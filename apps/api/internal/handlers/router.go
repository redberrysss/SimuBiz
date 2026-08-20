package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/simubiz/api/internal/config"
	"github.com/simubiz/api/internal/database"
	"github.com/simubiz/api/internal/middleware"
)

func NewRouter(db *database.CompatDB, cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Compress(5))
	r.Use(middleware.CORS(cfg.FrontendURL))

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "healthy",
			"service": "simubiz-api",
		})
	})

	authHandler := NewAuthHandler(db, cfg)
	businessHandler := NewBusinessHandler(db)
	productHandler := NewProductHandler(db)
	expenseHandler := NewExpenseHandler(db)
	employeeHandler := NewEmployeeHandler(db)
	scenarioHandler := NewScenarioHandler(db)
	simulationHandler := NewSimulationHandler(db)
	aiHandler := NewAIHandler(db, cfg)

	r.Post("/api/auth/register", authHandler.Register)
	r.Post("/api/auth/login", authHandler.Login)
	r.Post("/api/auth/refresh", authHandler.Refresh)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))

		r.Get("/api/auth/me", authHandler.Me)

		r.Route("/api/businesses", func(r chi.Router) {
			r.Post("/", businessHandler.Create)
			r.Get("/", businessHandler.List)
			r.Get("/{businessID}", businessHandler.Get)
			r.Put("/{businessID}", businessHandler.Update)

			r.Route("/{businessID}/products", func(r chi.Router) {
				r.Post("/", productHandler.Create)
				r.Get("/", productHandler.List)
				r.Put("/{productID}", productHandler.Update)
				r.Delete("/{productID}", productHandler.Delete)
			})

			r.Route("/{businessID}/expenses", func(r chi.Router) {
				r.Post("/", expenseHandler.Create)
				r.Get("/", expenseHandler.List)
				r.Put("/{expenseID}", expenseHandler.Update)
				r.Delete("/{expenseID}", expenseHandler.Delete)
			})

			r.Route("/{businessID}/employees", func(r chi.Router) {
				r.Post("/", employeeHandler.Create)
				r.Get("/", employeeHandler.List)
				r.Put("/{employeeID}", employeeHandler.Update)
				r.Delete("/{employeeID}", employeeHandler.Delete)
			})

			r.Route("/{businessID}/scenarios", func(r chi.Router) {
				r.Post("/", scenarioHandler.Create)
				r.Get("/", scenarioHandler.List)
				r.Post("/{scenarioID}/simulate", simulationHandler.Run)
				r.Get("/{scenarioID}/results", simulationHandler.GetResults)
			})

			r.Get("/{businessID}/health", simulationHandler.GetHealthScore)
			r.Get("/{businessID}/sensitivity", simulationHandler.GetSensitivity)
			r.Post("/{businessID}/montecarlo", simulationHandler.RunMonteCarlo)
			r.Post("/{businessID}/compare", simulationHandler.CompareScenarios)
		})

		r.Post("/api/ai/analyze", aiHandler.Analyze)
		r.Post("/api/ai/chat", aiHandler.Chat)
	})

	r.Get("/api/demo/business", businessHandler.GetDemo)
	r.Get("/api/demo/products", businessHandler.GetDemoProducts)
	r.Get("/api/demo/scenarios", businessHandler.GetDemoScenarios)

	return r
}
