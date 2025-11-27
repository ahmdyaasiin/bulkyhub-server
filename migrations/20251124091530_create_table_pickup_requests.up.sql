-- Table: pickup_requests
CREATE TABLE pickup_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_code VARCHAR(8) NOT NULL UNIQUE,
    name VARCHAR(50) NOT NULL,
    email VARCHAR(60) NOT NULL,
    whatsapp_number VARCHAR(15) NOT NULL,
    full_address VARCHAR(255) NOT NULL,
    photo_url TEXT NOT NULL,
    status pickup_status_enum NOT NULL DEFAULT 'waiting',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    pickup_schedule_slot_id UUID NOT NULL,
    truck_id UUID,
    FOREIGN KEY (pickup_schedule_slot_id) REFERENCES pickup_schedule_slots(id) ON DELETE RESTRICT,
    FOREIGN KEY (truck_id) REFERENCES trucks(id) ON DELETE RESTRICT
);

-- Create indexes
CREATE INDEX idx_pickup_requests_status ON pickup_requests(status);
CREATE INDEX idx_pickup_requests_booking_code ON pickup_requests(booking_code);