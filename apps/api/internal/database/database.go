package database

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

func Connect(databaseURL string) (*sql.DB, error) {
	if strings.HasPrefix(databaseURL, "sqlite") || strings.HasSuffix(databaseURL, ".db") {
		return connectSQLite(databaseURL)
	}
	return connectPostgres(databaseURL)
}

func connectSQLite(databaseURL string) (*sql.DB, error) {
	// Convert sqlite://path to path
	dbPath := strings.TrimPrefix(databaseURL, "sqlite://")
	dbPath = strings.TrimPrefix(dbPath, "sqlite:")

	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping sqlite database: %w", err)
	}

	return db, nil
}

func connectPostgres(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func InitSQLite(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		name TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS subscriptions (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		plan TEXT NOT NULL DEFAULT 'FREE',
		status TEXT NOT NULL DEFAULT 'active',
		max_businesses INTEGER NOT NULL DEFAULT 1,
		max_simulations INTEGER NOT NULL DEFAULT 10,
		has_ai_advisor INTEGER DEFAULT 0,
		has_forecasting INTEGER DEFAULT 0,
		has_monte_carlo INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS businesses (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		industry TEXT NOT NULL,
		country TEXT NOT NULL,
		currency TEXT NOT NULL DEFAULT 'USD',
		monthly_revenue REAL,
		avg_order_value REAL,
		monthly_customers INTEGER,
		is_demo INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS products (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		price REAL NOT NULL DEFAULT 0,
		cost REAL NOT NULL DEFAULT 0,
		units_sold INTEGER NOT NULL DEFAULT 0,
		category TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS expenses (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		category TEXT,
		amount REAL NOT NULL DEFAULT 0,
		type TEXT NOT NULL CHECK (type IN ('FIXED', 'VARIABLE')),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS employees (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		role TEXT NOT NULL,
		salary REAL NOT NULL DEFAULT 0,
		count INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS customers (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		segment TEXT,
		count INTEGER NOT NULL DEFAULT 0,
		average_order_value REAL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS branches (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		location TEXT,
		rent REAL DEFAULT 0,
		employees INTEGER DEFAULT 0,
		revenue REAL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS scenarios (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		description TEXT,
		type TEXT NOT NULL,
		parameters TEXT NOT NULL DEFAULT '{}',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS scenario_results (
		id TEXT PRIMARY KEY,
		scenario_id TEXT NOT NULL REFERENCES scenarios(id) ON DELETE CASCADE,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		result_data TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS historical_metrics (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		month DATE NOT NULL,
		revenue REAL DEFAULT 0,
		expenses REAL DEFAULT 0,
		profit REAL DEFAULT 0,
		customers INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS forecasts (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		metric TEXT NOT NULL,
		forecast_values TEXT NOT NULL,
		confidence REAL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS risk_alerts (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		type TEXT NOT NULL,
		level TEXT NOT NULL,
		message TEXT NOT NULL,
		metric TEXT,
		threshold REAL,
		current_value REAL,
		resolved INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS reports (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS team_members (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		role TEXT NOT NULL DEFAULT 'viewer',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(business_id, user_id)
	);

	CREATE TABLE IF NOT EXISTS locations (
		id TEXT PRIMARY KEY,
		business_id TEXT NOT NULL REFERENCES businesses(id) ON DELETE CASCADE,
		name TEXT,
		latitude REAL,
		longitude REAL,
		address TEXT,
		population INTEGER,
		population_density REAL,
		market_potential REAL,
		competition_score REAL,
		accessibility_score REAL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_businesses_user_id ON businesses(user_id);
	CREATE INDEX IF NOT EXISTS idx_businesses_is_demo ON businesses(is_demo);
	CREATE INDEX IF NOT EXISTS idx_products_business_id ON products(business_id);
	CREATE INDEX IF NOT EXISTS idx_expenses_business_id ON expenses(business_id);
	CREATE INDEX IF NOT EXISTS idx_employees_business_id ON employees(business_id);
	CREATE INDEX IF NOT EXISTS idx_customers_business_id ON customers(business_id);
	CREATE INDEX IF NOT EXISTS idx_branches_business_id ON branches(business_id);
	CREATE INDEX IF NOT EXISTS idx_scenarios_business_id ON scenarios(business_id);
	CREATE INDEX IF NOT EXISTS idx_scenario_results_scenario_id ON scenario_results(scenario_id);
	CREATE INDEX IF NOT EXISTS idx_scenario_results_business_id ON scenario_results(business_id);
	`

	_, err := db.Exec(schema)
	return err
}

func SeedDemoData(db *sql.DB) error {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users WHERE email = 'demo@simubiz.ai'").Scan(&count)
	if count > 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		INSERT INTO users (id, email, password_hash, name, created_at, updated_at)
		VALUES ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'demo@simubiz.ai',
			'$2a$10$YQ8GvFOHMsKzLhPmZGhUrOiTmRYVbYKqQvGpL5J6G5M0qWn5MhNi',
			'Demo User', datetime('now'), datetime('now'))`)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		INSERT INTO businesses (id, user_id, name, industry, country, currency,
			monthly_revenue, avg_order_value, monthly_customers, is_demo, created_at, updated_at)
		VALUES ('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
			'Kopi Kita', 'Coffee Shop', 'Malaysia', 'MYR',
			48000.00, 12.50, 3840, 1, datetime('now'), datetime('now'))`)
	if err != nil {
		return err
	}

	products := []struct{ id, name string; price, cost float64; units int; cat string }{
		{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Kopi O", 5.50, 1.80, 1800, "Hot Beverages"},
		{"d1eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Teh Tarik", 6.00, 2.00, 1500, "Hot Beverages"},
		{"d2eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Iced Latte", 12.00, 4.50, 800, "Cold Beverages"},
		{"d3eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Nasi Lemak", 8.00, 3.20, 600, "Food"},
		{"d4eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Roti Bakar", 4.50, 1.50, 1200, "Food"},
		{"d5eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Mee Goreng", 9.00, 3.80, 400, "Food"},
	}
	for _, p := range products {
		tx.Exec(`INSERT INTO products (id, business_id, name, price, cost, units_sold, category, created_at)
			VALUES (?, 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', ?, ?, ?, ?, ?, datetime('now'))`,
			p.id, p.name, p.price, p.cost, p.units, p.cat)
	}

	expenses := []struct{ id, name, cat string; amt float64; expType string }{
		{"e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Rent", "Rent", 8500.00, "FIXED"},
		{"e1eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Utilities", "Utilities", 1800.00, "FIXED"},
		{"e2eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Insurance", "Insurance", 650.00, "FIXED"},
		{"e3eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Marketing", "Marketing", 1200.00, "VARIABLE"},
		{"e4eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Supplies", "Supplies", 2400.00, "VARIABLE"},
		{"e5eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Maintenance", "Maintenance", 500.00, "FIXED"},
	}
	for _, e := range expenses {
		tx.Exec(`INSERT INTO expenses (id, business_id, name, category, amount, type, created_at)
			VALUES (?, 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', ?, ?, ?, ?, datetime('now'))`,
			e.id, e.name, e.cat, e.amt, e.expType)
	}

	employees := []struct{ id, role string; salary, count float64 }{
		{"f0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Barista", 2800.00, 3},
		{"f1eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Kitchen Staff", 2600.00, 2},
		{"f2eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Manager", 3500.00, 1},
	}
	for _, e := range employees {
		tx.Exec(`INSERT INTO employees (id, business_id, role, salary, count, created_at)
			VALUES (?, 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', ?, ?, ?, datetime('now'))`,
			e.id, e.role, e.salary, e.count)
	}

	scenarios := []struct{ id, name, desc, stype, params string }{
		{"10eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Price Increase 10%", "What if we increase all prices by 10%?", "PRICE_CHANGE", `{"priceChangePercent": 10, "demandElasticity": -1.5}`},
		{"11eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Sales Drop 20%", "What if sales decrease by 20%?", "SALES_CHANGE", `{"salesChangePercent": -20}`},
		{"12eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Hire 2 Staff", "What if we hire 2 more baristas?", "EMPLOYEE_CHANGE", `{"employeeChange": 2, "salaryChange": 2800}`},
	}
	for _, s := range scenarios {
		tx.Exec(`INSERT INTO scenarios (id, business_id, name, description, type, parameters, created_at)
			VALUES (?, 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', ?, ?, ?, ?, datetime('now'))`,
			s.id, s.name, s.desc, s.stype, s.params)
	}

	customers := []struct{ id, segment string; count int; aov float64 }{
		{"13eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Regular", 2400, 12.50},
		{"14eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Occasional", 1000, 15.00},
		{"15eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "New", 440, 10.00},
	}
	for _, c := range customers {
		tx.Exec(`INSERT INTO customers (id, business_id, segment, count, average_order_value, created_at)
			VALUES (?, 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', ?, ?, ?, datetime('now'))`,
			c.id, c.segment, c.count, c.aov)
	}

	return tx.Commit()
}
