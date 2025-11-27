-- Table: trucks
CREATE TABLE trucks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(50) NOT NULL,
    email VARCHAR(60) NOT NULL UNIQUE,
    password TEXT NOT NULL,
    plate_number VARCHAR(10) NOT NULL UNIQUE,
    driver_name VARCHAR(50) NOT NULL,
    status truck_status_enum NOT NULL DEFAULT 'inactive',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);