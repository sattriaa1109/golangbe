-- ============================================================
-- SEEDER: Data awal untuk testing aplikasi RentCar
-- Password untuk semua user: password123
-- Hash bcrypt dari "password123" (cost=10)
-- ============================================================

-- Seed Users (1 admin + 3 user biasa)
INSERT INTO users (name, email, password, role, phone, address) VALUES
(
    'Admin RentCar',
    'admin@rentcar.com',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
    'admin',
    '081234567890',
    'Jl. Admin No. 1, Jakarta'
),
(
    'Budi Santoso',
    'budi@example.com',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
    'user',
    '081298765432',
    'Jl. Merdeka No. 10, Bandung'
),
(
    'Siti Rahayu',
    'siti@example.com',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
    'user',
    '085612345678',
    'Jl. Sudirman No. 5, Surabaya'
),
(
    'Andi Wijaya',
    'andi@example.com',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
    'user',
    '087812345678',
    'Jl. Diponegoro No. 20, Yogyakarta'
)
ON CONFLICT (email) DO NOTHING;

-- Seed Cars
INSERT INTO cars (name, brand, price_per_day, is_available, description, transmission, seats, year, license_plate) VALUES
('Avanza', 'Toyota', 350000, TRUE, 'Mobil keluarga yang nyaman dan irit bahan bakar', 'Manual', 7, 2022, 'B 1234 ABC'),
('Innova Reborn', 'Toyota', 550000, TRUE, 'MPV premium dengan kabin luas dan mesin bertenaga', 'Automatic', 7, 2023, 'B 5678 DEF'),
('Brio', 'Honda', 280000, TRUE, 'City car lincah dan hemat bahan bakar, cocok untuk dalam kota', 'Automatic', 5, 2023, 'B 9012 GHI'),
('HR-V', 'Honda', 480000, TRUE, 'SUV compact stylish dengan fitur lengkap', 'Automatic', 5, 2022, 'B 3456 JKL'),
('Xpander', 'Mitsubishi', 420000, TRUE, 'MPV modern dengan desain sporty dan kabin lega', 'Automatic', 7, 2023, 'B 7890 MNO'),
('Pajero Sport', 'Mitsubishi', 850000, FALSE, 'SUV tangguh untuk segala medan, cocok untuk petualangan', 'Automatic', 7, 2022, 'B 2345 PQR'),
('Fortuner', 'Toyota', 900000, TRUE, 'SUV premium dengan performa tinggi dan kenyamanan maksimal', 'Automatic', 7, 2023, 'B 6789 STU'),
('Jazz', 'Honda', 320000, TRUE, 'Hatchback sporty dengan kabin yang lebih luas dari kelasnya', 'Automatic', 5, 2021, 'B 1357 VWX')
ON CONFLICT (license_plate) DO NOTHING;

-- Seed Rentals (data contoh transaksi)
INSERT INTO rentals (user_id, car_id, start_date, end_date, total_days, total_price, status, notes)
SELECT
    u.id,
    c.id,
    NOW() - INTERVAL '10 days',
    NOW() - INTERVAL '7 days',
    3,
    c.price_per_day * 3,
    'completed',
    'Perjalanan bisnis ke Bandung'
FROM users u, cars c
WHERE u.email = 'budi@example.com' AND c.license_plate = 'B 1234 ABC';

INSERT INTO rentals (user_id, car_id, start_date, end_date, total_days, total_price, status, notes)
SELECT
    u.id,
    c.id,
    NOW() - INTERVAL '5 days',
    NOW() - INTERVAL '2 days',
    3,
    c.price_per_day * 3,
    'completed',
    'Liburan keluarga'
FROM users u, cars c
WHERE u.email = 'siti@example.com' AND c.license_plate = 'B 5678 DEF';

INSERT INTO rentals (user_id, car_id, start_date, end_date, total_days, total_price, status, notes)
SELECT
    u.id,
    c.id,
    NOW() + INTERVAL '2 days',
    NOW() + INTERVAL '5 days',
    3,
    c.price_per_day * 3,
    'confirmed',
    'Acara pernikahan'
FROM users u, cars c
WHERE u.email = 'andi@example.com' AND c.license_plate = 'B 9012 GHI';
