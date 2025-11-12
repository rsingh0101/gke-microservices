-- name: CreateUsers :one
INSERT INTO users (
    first_name,
    last_name,
    current_balance,
    current_income,
    age_months,
    age_years,
    physical_health
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, first_name, last_name, current_balance, current_income, age_months, age_years, physical_health;

-- name: GetUsersByID :one
SELECT id, first_name, last_name, current_balance, current_income, age_months, age_years, physical_health
FROM users
WHERE id = $1;

-- name: ListUsers :many
SELECT id, first_name, last_name, current_balance, current_income, age_months, age_years, physical_health
FROM users
ORDER BY created_at DESC;

-- name: UpdateUsersName :exec
UPDATE users
SET first_name = $1, last_name = $2
WHERE id = $3;

-- name: DeleteUsers :exec
DELETE FROM users WHERE id = $1;

-- name: UpdateNextMonth :exec
UPDATE users
SET
  current_balance = $1,
  current_income = $2,
  age_months = $3,
  age_years = $4,
  physical_health = $5
WHERE id = $6;
