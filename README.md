# RentCar Backend API

Backend aplikasi Sewa Mobil dibangun dengan Go (Gin Gonic), GORM, dan PostgreSQL.

## Prasyarat
- Go 1.21+
- PostgreSQL 14+

## Setup

1. Clone dan masuk ke direktori proyek
2. Copy `.env` dan sesuaikan konfigurasi database
3. Buat database PostgreSQL: `CREATE DATABASE rentcar_db;`
4. Jalankan migrasi: `psql -U postgres -d rentcar_db -f database/migrations/001_create_tables.sql`
5. (Opsional) Jalankan seeder: `psql -U postgres -d rentcar_db -f database/seeders/seed.sql`
6. Jalankan server: `go run main.go`

## Endpoint API

### Auth
| Method | Endpoint | Akses | Deskripsi |
|--------|----------|-------|-----------|
| POST | /api/v1/auth/register | Public | Registrasi user baru |
| POST | /api/v1/auth/login | Public | Login dan dapatkan JWT |
| GET | /api/v1/auth/profile | User | Lihat profil sendiri |

### Mobil
| Method | Endpoint | Akses | Deskripsi |
|--------|----------|-------|-----------|
| GET | /api/v1/cars | Public | Daftar semua mobil (filter & pagination) |
| GET | /api/v1/cars/:id | Public | Detail satu mobil |
| POST | /api/v1/cars | Admin | Tambah mobil baru |
| PUT | /api/v1/cars/:id | Admin | Update data mobil |
| DELETE | /api/v1/cars/:id | Admin | Hapus mobil |
| POST | /api/v1/cars/:id/upload-image | Admin | Upload gambar mobil |

### Sewa
| Method | Endpoint | Akses | Deskripsi |
|--------|----------|-------|-----------|
| POST | /api/v1/rentals | User | Buat transaksi sewa |
| GET | /api/v1/rentals | User | Riwayat sewa milik sendiri |
| GET | /api/v1/rentals/:id | User/Admin | Detail transaksi sewa |
| GET | /api/v1/rentals/:id/receipt | User/Admin | Download PDF resi |
| GET | /api/v1/rentals/all/list | Admin | Semua transaksi sewa |
| PUT | /api/v1/rentals/:id/status | Admin | Update status sewa |

### Admin Dashboard
| Method | Endpoint | Akses | Deskripsi |
|--------|----------|-------|-----------|
| GET | /api/v1/admin/dashboard | Admin | Statistik lengkap |
| GET | /api/v1/admin/top-cars | Admin | Mobil paling sering disewa |
| GET | /api/v1/admin/users | Admin | Daftar semua user |

## Query Parameter GET /api/v1/cars
- `brand` - Filter berdasarkan merek
- `available` - Filter ketersediaan (true/false)
- `min_price` - Harga minimum per hari
- `max_price` - Harga maksimum per hari
- `page` - Halaman (default: 1)
- `limit` - Jumlah per halaman (default: 10)

## Akun Default (setelah seeder)
- Admin: admin@rentcar.com / password123
- User: budi@example.com / password123
