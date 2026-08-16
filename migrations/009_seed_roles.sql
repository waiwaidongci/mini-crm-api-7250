INSERT INTO roles (code, name)
VALUES ('sales', 'Sales'), ('manager', 'Manager')
ON CONFLICT (code) DO NOTHING;
