-- schema.sql

CREATE TABLE IF NOT EXISTS users (
    -- id INTEGER PRIMARY KEY AUTOINCREMENT,
    id BIGSERIAL PRIMARY KEY,
    -- Basic info
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    age_years INTEGER NOT NULL DEFAULT 0,
    age_months INTEGER NOT NULL DEFAULT 0,

    -- Optional family references
    father_id INTEGER,
    mother_id INTEGER,
    spouse_id INTEGER,

    -- Education
    highest_education_level TEXT,
    
    -- Skills (abilities)
    intelligence INTEGER,
    appearance INTEGER,
    physical_health INTEGER NOT NULL,
    emotional_health INTEGER,
    
    -- Expenses
    food_expense REAL DEFAULT 0,
    rent_expense REAL DEFAULT 0,
    utilities_expense REAL DEFAULT 0,
    electricity_expense REAL DEFAULT 0,
    
    -- Income
    current_balance REAL DEFAULT 0,
    current_income REAL DEFAULT 0,
    
    -- Location & Accommodation
    accommodation TEXT,
    location TEXT,
    
    -- Time tracking
    time_left INTEGER DEFAULT 0,
    
    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- Foreign keys
    FOREIGN KEY(father_id) REFERENCES users(id),
    FOREIGN KEY(mother_id) REFERENCES users(id),
    FOREIGN KEY(spouse_id) REFERENCES users(id)
);

-- CREATE SEQUENCE IF NOT EXISTS users_id_seq OWNED BY users.id;
-- CREATE TABLE IF NOT EXISTS job (
--     title TEXT NOT NULL,


-- );