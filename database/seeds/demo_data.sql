-- SimuBiz AI Demo Data
-- "Kopi Kita" - Malaysian Coffee Shop

-- Demo User
INSERT INTO users (id, email, password_hash, name, created_at, updated_at)
VALUES (
    'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    'demo@simubiz.ai',
    '$2a$10$YQ8GvFOHMsKzLhPmZGhUrOiTmRYVbYKqQvGpL5J6G5M0qWn5MhNi',
    'Demo User',
    NOW(),
    NOW()
) ON CONFLICT (email) DO NOTHING;

-- Demo Subscription
INSERT INTO subscriptions (id, user_id, plan, status, max_businesses, max_simulations, has_ai_advisor, has_forecasting, has_monte_carlo)
VALUES (
    'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    'FREE',
    'active',
    1,
    10,
    FALSE,
    FALSE,
    FALSE
) ON CONFLICT DO NOTHING;

-- Demo Business: Kopi Kita
INSERT INTO businesses (id, user_id, name, industry, country, currency, monthly_revenue, avg_order_value, monthly_customers, is_demo, created_at, updated_at)
VALUES (
    'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11',
    'Kopi Kita',
    'Coffee Shop',
    'Malaysia',
    'MYR',
    48000.00,
    12.50,
    3840,
    TRUE,
    NOW(),
    NOW()
);

-- Products
INSERT INTO products (id, business_id, name, price, cost, units_sold, category, created_at)
VALUES
    ('d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Kopi O', 5.50, 1.80, 1800, 'Hot Beverages', NOW()),
    ('d1eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Teh Tarik', 6.00, 2.00, 1500, 'Hot Beverages', NOW()),
    ('d2eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Iced Latte', 12.00, 4.50, 800, 'Cold Beverages', NOW()),
    ('d3eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Nasi Lemak', 8.00, 3.20, 600, 'Food', NOW()),
    ('d4eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Roti Bakar', 4.50, 1.50, 1200, 'Food', NOW()),
    ('d5eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Mee Goreng', 9.00, 3.80, 400, 'Food', NOW());

-- Expenses
INSERT INTO expenses (id, business_id, name, category, amount, type, created_at)
VALUES
    ('e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Rent', 'Rent', 8500.00, 'FIXED', NOW()),
    ('e1eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Utilities', 'Utilities', 1800.00, 'FIXED', NOW()),
    ('e2eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Insurance', 'Insurance', 650.00, 'FIXED', NOW()),
    ('e3eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Marketing', 'Marketing', 1200.00, 'VARIABLE', NOW()),
    ('e4eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Supplies', 'Supplies', 2400.00, 'VARIABLE', NOW()),
    ('e5eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Maintenance', 'Maintenance', 500.00, 'FIXED', NOW());

-- Employees
INSERT INTO employees (id, business_id, role, salary, count, created_at)
VALUES
    ('f0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Barista', 2800.00, 3, NOW()),
    ('f1eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Kitchen Staff', 2600.00, 2, NOW()),
    ('f2eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Manager', 3500.00, 1, NOW());

-- Demo Scenarios
INSERT INTO scenarios (id, business_id, name, description, type, parameters, created_at)
VALUES
    ('10eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Price Increase 10%', 'What if we increase all prices by 10%?', 'PRICE_CHANGE', '{"priceChangePercent": 10, "demandElasticity": -1.5}', NOW()),
    ('11eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Sales Drop 20%', 'What if sales decrease by 20%?', 'SALES_CHANGE', '{"salesChangePercent": -20}', NOW()),
    ('12eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Hire 2 Staff', 'What if we hire 2 more baristas?', 'EMPLOYEE_CHANGE', '{"employeeChange": 2, "salaryChange": 2800}', NOW());

-- Demo Customers
INSERT INTO customers (id, business_id, segment, count, average_order_value, created_at)
VALUES
    ('13eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Regular', 2400, 12.50, NOW()),
    ('14eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Occasional', 1000, 15.00, NOW()),
    ('15eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'New', 440, 10.00, NOW());
