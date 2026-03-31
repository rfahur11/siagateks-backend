# CURL Testing Guide

Dokumentasi ini dipakai untuk menguji endpoint Go API (`:3000`) dan ML service Python (`:8000`).

## 1) Jalankan service

Terminal A (Go API):

```bash
go run main.go
```

Terminal B (Python ML service):

```bash
python main.py
```

## 2) Cek health ML service

```bash
curl -X GET http://127.0.0.1:8000/
```

Contoh respons:

```json
{
  "service": "SiagaTeks ML",
  "status": "ready"
}
```

## 3) Uji endpoint ML analyze langsung

```bash
curl -X POST http://127.0.0.1:8000/api/v1/analyze \
  -H "Content-Type: application/json" \
  -d '{
    "report_id": "REP-TEST-001",
    "text": "Ada 3 lansia dan 1 balita terjebak banjir"
  }'
```

## 4) Uji register user (Auth)

```bash
curl -X POST http://127.0.0.1:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Budi",
    "phone": "081234567890",
    "password": "rahasia123",
    "role": "warga"
  }'
```

Expected:
- HTTP 201
- data user berisi `id`, `name`, `phone`, `role`

## 5) Uji login user (Auth)

```bash
curl -X POST http://127.0.0.1:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "081234567890",
    "password": "rahasia123"
  }'
```

Contoh respons:

```json
{
  "status": "success",
  "data": {
    "token": "<JWT_TOKEN>",
    "user": {
      "id": "USR-xxxx",
      "name": "Budi",
      "phone": "081234567890",
      "role": "warga"
    }
  }
}
```

## 6) Uji create report dari Go API (Hybrid Endpoint: Guest & Authenticated User)

Endpoint `/api/v1/reports` sekarang mendukung **dua mode**:
- **Guest (Darurat)**: Tanpa login, kirim `reporter_contact` di body
- **User (Terdaftar)**: Dengan token JWT, `reporter_contact` auto-fill dari nomor HP user

### 6a) Guest (Darurat) - Tanpa Authorization Header

```bash
curl -X POST http://127.0.0.1:3000/api/v1/reports \
  -H "Content-Type: application/json" \
  -d '{
    "reporter_contact": "081234567890",
    "text": "Ada 3 lansia butuh bantuan medis segera di area komplek",
    "location": "Bandung"
  }'
```

**Penjelasan**:
- TIDAK ada header `Authorization`
- Field `reporter_contact` WAJIB diisi (nomor HP pelapor darurat)
- Field `text` WAJIB diisi (deskripsi situasi)

**Expected**:
- HTTP 201
- `data.user_id` = `null` (karena guest)
- `data.reporter_contact` = nilai yang dikirim (081234567890)
- `data.category`, `data.urgency` terisi dari ML service jika aktif

### 6b) User Terdaftar (Authenticated) - Dengan Authorization Bearer Token

**Langkah 1: Login dulu untuk mendapat JWT token**

```bash
curl -X POST http://127.0.0.1:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "081234567890",
    "password": "rahasia123"
  }'
```

Response akan berisi `token` (JWT):
```json
{
  "status": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "USR-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "name": "Budi",
      "phone": "081234567890",
      "role": "warga"
    }
  }
}
```

**Langkah 2: Gunakan token di Authorization header untuk membuat laporan**

```bash
curl -X POST http://127.0.0.1:3000/api/v1/reports \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{
    "text": "Ada korban luka di area pasar sebelah toko elektronik",
    "location": "Cimahi"
  }'
```

**Penjelasan**:
- Header `Authorization: Bearer <JWT_TOKEN>` WAJIB ada
- Field `reporter_contact` TIDAK perlu diisi (auto-fill dari user.phone di token)
- Field `text` WAJIB diisi
- `user_id` otomatis diambil dari claims token (sub claim)
- Nomor HP user (081234567890) otomatis menjadi `reporter_contact`

**Expected**:
- HTTP 201
- `data.user_id` = USR-xxxxxxxx (dari JWT token)
- `data.reporter_contact` = 081234567890 (nomor HP user dari database, bukan dari body)
- `data.category`, `data.urgency` terisi dari ML service

## 7) Uji list reports dari Go API

```bash
curl -X GET http://127.0.0.1:3000/api/v1/reports
```

## 8) Uji update status report (wajib Authorization)

```bash
curl -X PUT http://127.0.0.1:3000/api/v1/reports/REP-TEST-001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT_TOKEN_RELAWAN>" \
  -d '{
    "status": "Diproses"
  }'
```

Endpoint kompatibilitas lama juga tetap aktif:

```bash
curl -X PUT http://127.0.0.1:3000/api/v1/reports/REP-TEST-001/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT_TOKEN_RELAWAN>" \
  -d '{
    "status": "Diproses"
  }'
```

Expected:
- HTTP 200
- `data.status` berubah sesuai payload
- `data.volunteer_id` terisi dari claim `sub` JWT
- `data.volunteer_name` terisi dari tabel user

## 9) Uji endpoint stats dashboard

```bash
curl -X GET http://127.0.0.1:3000/api/v1/reports/stats
```

Contoh respons:

```json
{
  "status": "success",
  "data": {
    "total": 12,
    "kritis": 4,
    "selesai": 5
  }
}
```

## 10) Skenario error untuk validasi

Payload register tanpa phone/password:

```bash
curl -X POST http://127.0.0.1:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Ani",
    "phone": "",
    "password": ""
  }'
```

Expected:
- HTTP 400
- message error `phone dan password wajib diisi`

Payload register phone duplikat:

```bash
curl -X POST http://127.0.0.1:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Budi 2",
    "phone": "081234567890",
    "password": "rahasia123"
  }'
```

Expected:
- HTTP 409
- message error `Nomor telepon sudah terdaftar`

Payload login salah password:

```bash
curl -X POST http://127.0.0.1:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "081234567890",
    "password": "salah"
  }'
```

Expected:
- HTTP 401
- message error `Phone atau password salah`

Payload invalid ke Go API:

```bash
curl -X POST http://127.0.0.1:3000/api/v1/reports \
  -H "Content-Type: application/json" \
  -d '{invalid-json}'
```

Expected:
- HTTP 400
- message error `Format JSON tidak valid`

Payload valid tapi reporter_contact kosong dan tanpa Authorization header (Guest):

```bash
curl -X POST http://127.0.0.1:3000/api/v1/reports \
  -H "Content-Type: application/json" \
  -d '{
    "reporter_contact": "",
    "text": "Perlu evakuasi segera",
    "location": "Bandung"
  }'
```

Expected:
- HTTP 400
- message error `reporter_contact wajib diisi untuk guest atau sertakan Authorization header untuk user terautentikasi`

Payload dengan Authorization header tapi token invalid:

```bash
curl -X POST http://127.0.0.1:3000/api/v1/reports \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer invalid.token.here" \
  -d '{
    "text": "Perlu bantuan segera",
    "location": "Bandung"
  }'
```

Expected:
- HTTP 401
- message error `gagal parse token: ...` atau `token tidak valid`

Payload dengan Authorization header tapi user tidak ditemukan di database:

```bash
curl -X POST http://127.0.0.1:3000/api/v1/reports \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <VALID_TOKEN_BUT_USER_DELETED>" \
  -d '{
    "text": "Perlu bantuan segera",
    "location": "Bandung"
  }'
```

Expected:
- HTTP 401
- message error `user tidak ditemukan`

Payload status kosong ke endpoint update status:

```bash
curl -X PUT http://127.0.0.1:3000/api/v1/reports/REP-TEST-001/status \
  -H "Content-Type: application/json" \
  -d '{
    "status": ""
  }'
```

Expected:
- HTTP 400
- message error `status wajib diisi`

Payload kosong ke ML API:

```bash
curl -X POST http://127.0.0.1:8000/api/v1/analyze \
  -H "Content-Type: application/json" \
  -d '{
    "report_id": "REP-TEST-002",
    "text": "   "
  }'
```

Expected:
- HTTP 400
- detail `Teks laporan kosong!`

## 11) Uji manajemen user (CRUD + RBAC admin)

Endpoint manajemen user dilindungi JWT dan role-based access control. Hanya token user dengan role `admin` yang dapat mengakses endpoint berikut.

**Daftar endpoint admin-only**:
- `GET /api/v1/users`
- `GET /api/v1/users/:id`
- `POST /api/v1/users`
- `PUT /api/v1/users/:id`
- `PATCH /api/v1/users/:id/role`
- `DELETE /api/v1/users/:id`

### 11a) List semua user (admin)

```bash
curl -X GET http://127.0.0.1:3000/api/v1/users \
  -H "Authorization: Bearer <JWT_TOKEN_ADMIN>"
```

Expected:
- HTTP 200
- `data` berisi array user tanpa field password

### 11b) Create user baru (admin)

```bash
curl -X POST http://127.0.0.1:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT_TOKEN_ADMIN>" \
  -d '{
    "name": "Relawan Baru",
    "phone": "081234000111",
    "password": "rahasia123",
    "role": "relawan"
  }'
```

Expected:
- HTTP 201
- `data.role` sesuai payload (`admin|relawan|warga`)

### 11c) Update data user (admin)

```bash
curl -X PUT http://127.0.0.1:3000/api/v1/users/USR-xxxxxxxx \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT_TOKEN_ADMIN>" \
  -d '{
    "name": "Relawan Utama",
    "phone": "081234000112",
    "role": "relawan",
    "password": "passwordBaru"
  }'
```

Expected:
- HTTP 200
- Data user terbarui

### 11d) Update role saja (admin)

```bash
curl -X PATCH http://127.0.0.1:3000/api/v1/users/USR-xxxxxxxx/role \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT_TOKEN_ADMIN>" \
  -d '{
    "role": "admin"
  }'
```

Expected:
- HTTP 200
- `data.role` berubah sesuai payload

### 11e) Delete user (admin)

```bash
curl -X DELETE http://127.0.0.1:3000/api/v1/users/USR-xxxxxxxx \
  -H "Authorization: Bearer <JWT_TOKEN_ADMIN>"
```

Expected:
- HTTP 200
- message `User berhasil dihapus`

### 11f) Validasi RBAC - token non-admin

```bash
curl -X GET http://127.0.0.1:3000/api/v1/users \
  -H "Authorization: Bearer <JWT_TOKEN_RELAWAN_ATAU_WARGA>"
```

Expected:
- HTTP 403
- error `Akses ditolak, role tidak memiliki izin`

## 12) Menjalankan unit test

Go:

```bash
go test ./...
```

Python:

```bash
python -m unittest discover -s ml_service/tests -p "test_*.py"
```