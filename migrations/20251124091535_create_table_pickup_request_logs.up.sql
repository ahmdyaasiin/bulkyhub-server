-- Table: pickup_request_logs
CREATE TABLE pickup_request_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    detail VARCHAR(50) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    pickup_request_id UUID NOT NULL,
    FOREIGN KEY (pickup_request_id) REFERENCES pickup_requests(id) ON DELETE CASCADE
);

-- Create index
CREATE INDEX idx_pickup_request_logs_request_id ON pickup_request_logs(pickup_request_id);