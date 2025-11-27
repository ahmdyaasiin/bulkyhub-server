-- Drop indexes and table: pickup_requests
DROP INDEX IF EXISTS idx_pickup_requests_booking_code;
DROP INDEX IF EXISTS idx_pickup_requests_status;
DROP TABLE IF EXISTS pickup_requests;