-- queries.sql

-- name: CreateUsers :one
INSERT INTO users (first_name, last_name, current_balance, current_income, age_months, age_years, physical_health)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, first_name, last_name, current_balance, current_income, age_months, age_years, physical_health;

-- name: GetUsersByID :one
SELECT id, first_name, last_name, current_balance, current_income, age_months, age_years, physical_health
FROM users
WHERE id = ?;

-- name: ListUsers :many
SELECT id, first_name, last_name, current_balance, current_income, age_months, age_years, physical_health
FROM users
ORDER BY created_at DESC;

-- name: UpdateUsersName :exec
UPDATE users
SET first_name = ?, last_name = ?
WHERE id = ?;

-- name: DeleteUsers :exec
DELETE FROM users WHERE id = ?;

-- name: UpdateNextMonth :exec
UPDATE users
SET
  current_balance = ?,
  current_income = ?,
  age_months = ?,
  age_years = ?,
  physical_health = ?
WHERE id = ?;