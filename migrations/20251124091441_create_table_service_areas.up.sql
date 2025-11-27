-- Table: service_areas
CREATE TABLE service_areas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    district district_enum NOT NULL,
    sub_district sub_district_enum NOT NULL,
    community_number CHAR(2) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true
);