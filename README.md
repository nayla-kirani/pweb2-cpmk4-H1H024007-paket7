# Bank Sampah Digital — REST API

## Deskripsi Proyek

Bank Sampah Digital merupakan sistem REST API untuk mengelola data nasabah, jenis sampah, transaksi penyetoran sampah, penarikan saldo, dan riwayat mutasi nasabah. Sistem dikembangkan menggunakan Go Fiber dengan database MySQL dan autentikasi JSON Web Token (JWT).

Proyek ini dibuat untuk memenuhi tugas Pemrograman Web II CPMK 4 Paket 7.

## Identitas Pengembang

- Nama: Nayla Zazki Kirani
- NIM: H1H024007
- Paket: 7
- Proyek: Bank Sampah Digital

## Teknologi yang Digunakan

| Teknologi      | Kegunaan                   |
| -------------- | -------------------------- |
| Go             | Bahasa pemrograman backend |
| Fiber v3       | Framework REST API         |
| GORM           | Object Relational Mapping  |
| MySQL          | Database utama             |
| SQLite         | Database untuk pengujian   |
| JWT            | Autentikasi pengguna       |
| bcrypt         | Password hashing           |
| Validator      | Validasi data request      |
| Godotenv       | Pengelolaan environment    |
| Postman        | Pengujian REST API         |
| Git dan GitHub | Version control            |

## Fitur Utama

- Registrasi dan login pengguna.
- Autentikasi menggunakan JWT.
- CRUD data nasabah.
- CRUD jenis sampah dan harga per kilogram.
- CRUD transaksi penyetoran sampah.
- CRUD transaksi penarikan saldo.
- Perhitungan nilai penyetoran secara otomatis.
- Validasi saldo sebelum penarikan.
- Riwayat mutasi dan saldo berjalan nasabah.
- Pagination data.
- Pencarian dan pengurutan data jenis sampah.
- Validasi input dan respons JSON terstandarisasi.
- Relasi database menggunakan foreign key.
- Database migration dan seeder.

## Struktur Folder

```text
pweb2-cpmk4-H1H024007-paket7/
├── app/
│   ├── controllers/
│   ├── middleware/
│   ├── models/
│   ├── requests/
│   └── resources/
├── bootstrap/
├── config/
├── database/
│   ├── migrations/
│   └── seeders/
├── docs/
│   ├── screenshots/
│   ├── Bank-Sampah-Digital-Postman-Collection.json
│   ├── openapi.yaml
│   └── testing-results.md
├── routes/
│   └── api.go
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## Struktur Database

| Tabel       | Keterangan                  |
| ----------- | --------------------------- |
| users       | Data akun pengguna          |
| customers   | Data nasabah bank sampah    |
| waste_types | Jenis sampah dan harga      |
| deposits    | Transaksi penyetoran sampah |
| withdrawals | Transaksi penarikan saldo   |

### Relasi Database

- Customers memiliki banyak deposits.
- Customers memiliki banyak withdrawals.
- Waste Types memiliki banyak deposits.
- Setiap deposit terhubung dengan satu customer dan satu waste type.
- Setiap withdrawal terhubung dengan satu customer.

Relasi menggunakan foreign key dengan aturan ON UPDATE CASCADE dan ON DELETE RESTRICT.

## Instalasi dan Konfigurasi

### 1. Clone Repository

```bash
git clone https://github.com/nayla-kirani/pweb2-cpmk4-H1H024007-paket7.git
cd pweb2-cpmk4-H1H024007-paket7
```

### 2. Instalasi Dependensi

```bash
go mod download
```

### 3. Konfigurasi Environment

Salin file `.env.example` menjadi `.env`.

Untuk Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

Sesuaikan konfigurasi berikut:

```env
APP_NAME=Bank-Sampah-Digital
APP_ENV=development
APP_PORT=3000

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=bank_sampah_digital

JWT_SECRET=change_this_to_a_secure_random_secret
JWT_EXPIRE_HOURS=24
```

Gunakan JWT secret yang kuat dan unik. Jangan mengunggah file `.env` ke GitHub.

### 4. Persiapan Database

Aktifkan MySQL melalui Laragon, kemudian buat database:

```sql
CREATE DATABASE IF NOT EXISTS bank_sampah_digital;
```

Untuk database pengembangan baru, jalankan migrasi dan seeder:

```bash
go run . migrate:fresh
go run . seed
```

**Perhatian:** `migrate:fresh` hanya digunakan pada database pengembangan karena dapat menghapus data yang sudah ada.

### 5. Menjalankan Aplikasi

```bash
go run .
```

Base URL:

```text
http://localhost:3000/api/v1
```

## Dokumentasi Endpoint API

### Authentication

| Method | Endpoint       | JWT   |
| ------ | -------------- | ----- |
| POST   | /auth/register | Tidak |
| POST   | /auth/login    | Tidak |
| GET    | /auth/me       | Ya    |

### Customers

| Method | Endpoint       | JWT   |
| ------ | -------------- | ----- |
| GET    | /customers     | Tidak |
| GET    | /customers/:id | Tidak |
| POST   | /customers     | Ya    |
| PUT    | /customers/:id | Ya    |
| PATCH  | /customers/:id | Ya    |
| DELETE | /customers/:id | Ya    |

### Waste Types

| Method | Endpoint         | JWT   |
| ------ | ---------------- | ----- |
| GET    | /waste-types     | Tidak |
| GET    | /waste-types/:id | Tidak |
| POST   | /waste-types     | Ya    |
| PUT    | /waste-types/:id | Ya    |
| PATCH  | /waste-types/:id | Ya    |
| DELETE | /waste-types/:id | Ya    |

### Deposits

| Method | Endpoint      | JWT   |
| ------ | ------------- | ----- |
| GET    | /deposits     | Tidak |
| GET    | /deposits/:id | Tidak |
| POST   | /deposits     | Ya    |
| PUT    | /deposits/:id | Ya    |
| PATCH  | /deposits/:id | Ya    |
| DELETE | /deposits/:id | Ya    |

### Withdrawals

| Method | Endpoint         | JWT   |
| ------ | ---------------- | ----- |
| GET    | /withdrawals     | Tidak |
| GET    | /withdrawals/:id | Tidak |
| POST   | /withdrawals     | Ya    |
| PUT    | /withdrawals/:id | Ya    |
| PATCH  | /withdrawals/:id | Ya    |
| DELETE | /withdrawals/:id | Ya    |

### Customer Mutations

| Method | Endpoint                 | JWT   |
| ------ | ------------------------ | ----- |
| GET    | /customers/:id/mutations | Tidak |

**Total endpoint: 28.**

## JWT Authentication

Lakukan login melalui endpoint `POST /auth/login` untuk memperoleh token.

Gunakan token pada header request yang membutuhkan autentikasi:

```http
Authorization: Bearer <JWT_TOKEN>
```

## Logika Bisnis

### Perhitungan Deposit

Total deposit dihitung secara otomatis berdasarkan berat sampah dan harga per kilogram.

```text
Total Deposit = Berat Sampah × Harga per Kg
```

Contoh:

```text
Berat sampah = 10 kg
Harga per kg = Rp2.500
Total deposit = Rp25.000
```

### Perhitungan Saldo

```text
Saldo = Total Deposit - Total Withdrawal
```

Contoh:

```text
Total deposit    = Rp25.000
Total withdrawal = Rp5.000
Saldo akhir      = Rp20.000
```

Sistem melakukan validasi saldo sebelum transaksi penarikan diproses. Penarikan yang melebihi saldo tersedia akan ditolak dengan respons HTTP 422 Unprocessable Entity.

### Riwayat Mutasi

Riwayat mutasi menampilkan transaksi deposit sebagai kredit dan transaksi withdrawal sebagai debit, disertai saldo berjalan nasabah.

## Pagination, Search, dan Sorting

Contoh pagination:

```http
GET /api/v1/customers?page=1&per_page=10
```

Contoh filter transaksi deposit berdasarkan nasabah dan tanggal:

```http
GET /api/v1/deposits?customer_id=1&dari=2026-12-01&sampai=2026-12-31
```

Parameter filter deposit:
- `customer_id`: ID nasabah (opsional).
- `dari`: tanggal awal dengan format YYYY-MM-DD (opsional).
- `sampai`: tanggal akhir dengan format YYYY-MM-DD (opsional).
- Jika format tanggal salah atau tanggal awal melewati tanggal akhir, API mengembalikan HTTP 422.

Detail nasabah pada `GET /api/v1/customers/:id` juga menyertakan field `saldo`, yang dihitung dari total deposit dikurangi total penarikan.

Contoh pencarian jenis sampah:

```http
GET /api/v1/waste-types?q=Kertas
```

Contoh pengurutan harga:

```http
GET /api/v1/waste-types?sort=harga_per_kg&order=asc
```

Contoh pagination mutasi:

```http
GET /api/v1/customers/2/mutations?page=1&per_page=10
```

## Standar HTTP Status Code

| Status                    | Keterangan                                     |
| ------------------------- | ---------------------------------------------- |
| 200 OK                    | Request berhasil                               |
| 201 Created               | Data berhasil dibuat                           |
| 204 No Content            | Data berhasil dihapus                          |
| 400 Bad Request           | Format request tidak valid                     |
| 401 Unauthorized          | Autentikasi tidak valid                        |
| 404 Not Found             | Data tidak ditemukan                           |
| 409 Conflict              | Konflik atau duplikasi data                  |
| 422 Unprocessable Entity  | Validasi gagal                                 |
| 500 Internal Server Error | Kesalahan internal server                      |

## Bukti Pengujian

Dokumentasi hasil pengujian Postman dan tangkapan layar tersedia pada:

- [Dokumentasi hasil pengujian](docs/testing-results.md)
- [Bukti screenshot Postman](docs/screenshots/README.md)
- [Postman Collection](docs/Bank-Sampah-Digital-Postman-Collection.json)
- [Dokumentasi OpenAPI](docs/openapi.yaml)

## Pengujian API

Pengujian manual dilakukan menggunakan Postman.

| Skenario Pengujian                | Hasil            |
| --------------------------------- | ---------------- |
| Mengakses profil dengan JWT valid | Berhasil         |
| Mengakses profil tanpa JWT        | 401 Unauthorized |
| CRUD nasabah                      | Berhasil         |
| CRUD jenis sampah                 | Berhasil         |
| CRUD deposit                      | Berhasil         |
| CRUD withdrawal                   | Berhasil         |
| Penarikan melebihi saldo          | 409 Conflict     |
| Perhitungan total deposit         | Berhasil         |
| Perhitungan saldo nasabah         | Berhasil         |
| Riwayat mutasi nasabah            | Berhasil         |
| Pagination mutasi                 | Berhasil         |
| Mengakses data yang telah dihapus | 404 Not Found    |

### Pemeriksaan Otomatis

Pengujian otomatis dilakukan menggunakan Go Testing Framework dengan menjalankan perintah:

```bash
go test -count=1 ./... -v
```

Pengujian mencakup beberapa package aplikasi, yaitu:

1. **Controllers:** pengujian perhitungan deposit dan validasi ID transaksi.
2. **Middleware:** pengujian autentikasi JWT, termasuk token valid, tidak valid, tanpa token, dan secret yang tidak tersedia.
3. **Models:** pengujian nama tabel, relasi antarmodel, dan keamanan penyimpanan password.
4. **Requests:** pengujian validasi data withdrawal dan withdrawal patch.
5. **Resources:** pengujian format respons berhasil dan gagal.
6. **Bootstrap:** pengujian inisialisasi aplikasi, health endpoint, dan CORS.
7. **Config:** pengujian konfigurasi koneksi database.
8. **Migrations:** pengujian pembuatan tabel database.
9. **Seeders:** pengujian pengisian data awal dan idempotensi.
10. **Routes:** pengujian perlindungan endpoint menggunakan JWT.

Seluruh pengujian otomatis berhasil dijalankan dengan status PASS.

Pemeriksaan tambahan dilakukan menggunakan perintah:

```bash
go vet ./...
go build ./...
```

Kedua pemeriksaan berhasil dijalankan tanpa kesalahan.

## Repository

https://github.com/nayla-kirani/pweb2-cpmk4-H1H024007-paket7
