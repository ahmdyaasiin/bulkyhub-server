-- Table: pickup_schedule_slots
CREATE TABLE pickup_schedule_slots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_date DATE NOT NULL,
    start_time TIME NOT NULL,
    capacity INTEGER NOT NULL CHECK (capacity >= 0),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    service_area_id UUID NOT NULL,
    FOREIGN KEY (service_area_id) REFERENCES service_areas(id) ON DELETE CASCADE
);

-- Create index
CREATE INDEX idx_pickup_schedule_slots_date ON pickup_schedule_slots(schedule_date);