-- ============================================================
-- MIGRASI DATABASE: RentCar Application
-- Jalankan file ini di PostgreSQL untuk membuat skema awal
-- ============================================================

-- Buat database (jalankan sebagai superuser jika belum ada)
-- CREATE DATABASE rentcar_db;

-- Tabel Users
CREATE TABLE IF NOT EXISTS users (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    email       VARCHAR(100) NOT NULL UNIQUE,
    password    VARCHAR(255) NOT NULL,
    role        VARCHAR(20) NOT NULL DEFAULT 'user',
    phone       VARCHAR(20),
    address     TEXT,
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- Tabel Cars
CREATE TABLE IF NOT EXISTS cars (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(100) NOT NULL,
    brand         VARCHAR(100) NOT NULL,
    price_per_day DECIMAL(12, 2) NOT NULL,
    is_available  BOOLEAN NOT NULL DEFAULT TRUE,
    image_url     VARCHAR(255),
    description   TEXT,
    transmission  VARCHAR(20) DEFAULT 'Manual',
    seats         INTEGER DEFAULT 5,
    year          INTEGER,
    license_plate VARCHAR(20) UNIQUE,
    created_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cars_brand ON cars(brand);
CREATE INDEX IF NOT EXISTS idx_cars_is_available ON cars(is_available);
CREATE INDEX IF NOT EXISTS idx_cars_price ON cars(price_per_day);

-- Tabel Rentals
CREATE TABLE IF NOT EXISTS rentals (
    id          SERIAL PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    car_id      INTEGER NOT NULL REFERENCES cars(id) ON DELETE CASCADE,
    start_date  TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date    TIMESTAMP WITH TIME ZONE NOT NULL,
    total_days  INTEGER NOT NULL,
    total_price DECIMAL(12, 2) NOT NULL,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending',
    notes       TEXT,
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT chk_rental_dates CHECK (end_date > start_date),
    CONSTRAINT chk_rental_status CHECK (status IN ('pending', 'confirmed', 'ongoing', 'completed', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_rentals_user_id ON rentals(user_id);
CREATE INDEX IF NOT EXISTS idx_rentals_car_id ON rentals(car_id);
CREATE INDEX IF NOT EXISTS idx_rentals_status ON rentals(status);
CREATE INDEX IF NOT EXISTS idx_rentals_created_at ON rentals(created_at);

-- Fungsi otomatis update kolom updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_cars_updated_at
    BEFORE UPDATE ON cars
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_rentals_updated_at
    BEFORE UPDATE ON rentals
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
