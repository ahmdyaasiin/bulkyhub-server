-- Table: pickup_items
CREATE TABLE pickup_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    detail VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity >= 0),
    photo_url TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    pickup_request_id UUID NOT NULL,
    waste_type_id UUID NOT NULL,
    FOREIGN KEY (pickup_request_id) REFERENCES pickup_requests(id) ON DELETE CASCADE,
    FOREIGN KEY (waste_type_id) REFERENCES waste_types(id) ON DELETE RESTRICT
);

-- Create index
CREATE INDEX idx_pickup_items_request_id ON pickup_items(pickup_request_id);