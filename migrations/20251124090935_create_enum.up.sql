DO $$
BEGIN
    -- district_enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'district_enum') THEN
        CREATE TYPE district_enum AS ENUM ('Blimbing', 'Kedungkandang', 'Klojen', 'Lowokwaru', 'Sukun');
    END IF;

    -- sub_district_enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'sub_district_enum') THEN
        CREATE TYPE sub_district_enum AS ENUM ('Arjosari', 'Balearjosari', 'Blimbing', 'Bunulrejo', 'Jodipan', 'Ketawanggede');
    END IF;

    -- pickup_status_enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'pickup_status_enum') THEN
        CREATE TYPE pickup_status_enum AS ENUM ('waiting', 'pending', 'scheduled', 'completed', 'cancelled');
    END IF;

    -- truck_status_enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'truck_status_enum') THEN
        CREATE TYPE truck_status_enum AS ENUM ('inactive', 'active');
    END IF;
END $$;
