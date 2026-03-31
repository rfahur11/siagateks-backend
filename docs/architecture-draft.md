# Backend Architecture Draft (Go Fiber + GORM)

Dokumen draft ini menjelaskan arsitektur backend SiagaTeks setelah penambahan fitur pelapor terdaftar dan pelapor tamu (darurat), endpoint dashboard, serta modul autentikasi MVP (register/login).

## 1. Tujuan Arsitektur

- Memisahkan tanggung jawab tiap lapisan (Layered Architecture).
- Menjaga alur create report tetap kompatibel untuk guest maupun user terdaftar.
- Menyediakan endpoint agregasi statistik yang efisien untuk dashboard Next.js.
- Menyediakan endpoint pembaruan status laporan untuk workflow operator/relawan.
- Menyediakan autentikasi dasar berbasis phone/password + JWT.

## 2. Layered Architecture

### 2.1 Models (`backend/models`)

Menyimpan definisi entitas dan DTO:

- `User`
  - Menyimpan data user terdaftar.
  - Field penting: `ID`, `Phone` (unique), `Password` (disembunyikan dari JSON), `Role` default `warga`.

- `Report`
  - Entitas laporan darurat.
  - Mendukung dua mode pelapor:
    - User terdaftar: `user_id` terisi.
    - Guest: `user_id` bernilai null.
  - Field penting tambahan: `reporter_contact` (wajib diisi).

- DTO:
  - `CreateReportRequest` untuk input create report.
  - `UpdateStatusRequest` untuk endpoint update status.
  - `ReportStats` untuk response statistik dashboard.
  - `RegisterRequest`, `LoginRequest`, `AuthResponse` untuk modul auth.

### 2.2 Repositories (`backend/repositories`)

Akses data berbasis GORM:

- `CreateReport(report)`
- `UpdateReport(report)`
- `GetReportByID(id)`
- `GetAllReports()`
- `GetReportStats()`

Repository user:

- `CreateUser(user)`
- `GetUserByPhone(phone)`

Catatan:
- Query statistik dijalankan dengan count terpisah agar jelas dan mudah di-maintain.
- Repository tidak berisi validasi request atau logic HTTP.

### 2.3 Services (`backend/services`)

Business logic utama:

- `CreateAndAnalyzeReport(req)`
  - Membuat report awal.
  - Memanggil ML service untuk enrichment kategori/urgensi/confidence/entities.
  - Menyimpan hasil analisis jika ML berhasil.

- `UpdateReportStatus(id, status)`
  - Ambil report by id.
  - Ubah status.
  - Simpan perubahan.

- `GetReportStats()`
  - Ambil agregasi statistik dari repository.

Auth service:

- `Register(req)`
  - Validasi input wajib `phone` dan `password`.
  - Cek duplikasi phone.
  - Hash password dengan bcrypt.
  - Simpan user baru dengan role default `warga` jika role kosong.

- `Login(req)`
  - Ambil user berdasarkan phone.
  - Verifikasi password dengan bcrypt compare.
  - Generate JWT token.
  - Return `AuthResponse` (token + user profile ringkas).

Prinsip:
- Service tidak berinteraksi langsung dengan HTTP context.
- Service fokus pada aturan domain dan alur proses.

### 2.4 Controllers (`backend/controllers`)

Adaptor HTTP Fiber:

- Parse body/params.
- Validasi input wajib.
- Panggil service.
- Mapping response sukses/gagal ke JSON + status code.

Validasi saat ini:
- Create report: 
  - **Hybrid mode**: Jika ada header `Authorization: Bearer <token>`, parse JWT dan ambil `user_id` + nomor HP dari database. Jika tidak ada token, wajibkan `reporter_contact` dari body.
  - Field `text` wajib non-kosong.
- Update status: `status` wajib non-kosong.
- Register/Login: `phone` dan `password` wajib non-kosong.

### 2.5 Routes (`backend/routes`)

Deklarasi endpoint API v1:

Auth:

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`

Reports:

- `GET /api/v1/reports`
- `POST /api/v1/reports`
- `PUT /api/v1/reports/:id`
- `PUT /api/v1/reports/:id/status`
- `GET /api/v1/reports/stats`

## 3. Security Stack (MVP)

- Password hashing: `golang.org/x/crypto/bcrypt`.
- Token: `github.com/golang-jwt/jwt/v5` (HS256).
- Secret key: dari env `JWT_SECRET` (fallback development: `siagateks-secret-key`).

## 4. Database & Migration

Auto-migrate dijalankan di startup aplikasi:

- `User`
- `Report`

Tujuan:
- Menjamin skema sinkron dengan model terbaru.
- Mendukung evolusi fitur tanpa migrasi manual awal.

## 5. Alur Data Utama

### 5.1 Register

1. Client kirim `POST /auth/register`.
2. Controller parse + validasi payload.
3. Service cek phone sudah terdaftar atau belum.
4. Service hash password dan simpan user.
5. Response user dikembalikan tanpa password.

### 5.2 Login

1. Client kirim `POST /auth/login`.
2. Controller parse + validasi payload.
3. Service cari user by phone.
4. Service verifikasi password.
5. Service generate JWT.
6. Response `token` + `user` dikembalikan.

### 5.3 Create Report (Hybrid: Guest + Authenticated User)

Endpoint `POST /api/v1/reports` mendukung dua skenario:

**Skenario A: Guest (Tanpa Login)**

1. Client kirim `POST /reports` **TANPA** header `Authorization`.
2. Body WAJIB berisi `reporter_contact` (nomor HP/kontak pelapor).
3. Controller cek field `reporter_contact` tidak kosong (jika kosong → 400 Bad Request).
4. Service membuat record report dengan `user_id = null` dan `reporter_contact` dari body.
5. Service memanggil ML service untuk enrichment.
6. Response report dikembalikan.

**Skenario B: Authenticated User (Login Dulu)**

1. Client login dulu ke `/auth/login` dan dapatkan JWT token.
2. Client kirim `POST /reports` **DENGAN** header `Authorization: Bearer <JWT_TOKEN>`.
3. Controller parse JWT dan ekstrak `user_id` dari claims (`sub`).
4. Controller query database untuk cari user by `user_id` → ambil nomor HP user.
5. Controller set `reporter_contact` = nomor HP user (dari database, bukan dari body).
6. Service membuat record report dengan `user_id` dan `reporter_contact` otomatis.
7. Service memanggil ML service.
8. Response report dikembalikan.

**Catatan**:
- Guest: `reporter_contact` **wajib** dari body request.
- User: `reporter_contact` **auto-fill** dari nomor HP user (field `phone` di tabel `User`).
- Kedua skenario menghasilkan report yang valid dan siap dianalisis ML.

### 5.4 Update Status

1. Client kirim `PUT /reports/:id` (utama) atau `PUT /reports/:id/status` (kompatibilitas).
2. Controller validasi `status` dan header `Authorization: Bearer <token>`.
3. Controller parse JWT, ambil `user_id` dari claim `sub`.
4. Controller query user berdasarkan `user_id` untuk mendapatkan `volunteer_name`.
5. Service update field `status`, `volunteer_id`, dan `volunteer_name`.
6. Response berisi data terbaru.

### 5.5 Get Stats

1. Client kirim `GET /reports/stats`.
2. Controller memanggil service.
3. Service/repository menghitung:
   - `total`
   - `kritis` (`urgency='Kritis'` dan `status!='Selesai'`)
   - `selesai` (`status='Selesai'`)
4. Response JSON dikembalikan.

## 6. Kontrak Response (Ringkas)

- Sukses umum:
  - `status: "success"`
  - `data: ...`

- Error umum:
  - `error: "..."`

- Auth login sukses:
  - `data.token`
  - `data.user` (`id`, `name`, `phone`, `role`)

## 7. Catatan Integrasi Frontend Next.js

- Halaman auth dapat menggunakan:
  - `POST /api/v1/auth/register` (daftar user baru)
  - `POST /api/v1/auth/login` (login dan dapatkan JWT token)
- Simpan token JWT di client (sesuai kebijakan keamanan frontend).

- Dashboard list menggunakan `GET /api/v1/reports`.
- Dashboard kartu statistik menggunakan `GET /api/v1/reports/stats`.
- Aksi tombol status menggunakan `PUT /api/v1/reports/:id`.
- Endpoint `PUT /api/v1/reports/:id/status` tetap tersedia untuk kompatibilitas lama.

- **Form create report (Hybrid)**:
  - Jika user **sudah login**: Kirim token di header `Authorization: Bearer <token>`, field `reporter_contact` **tidak perlu** diisi (auto-fill dari nomor HP user).
  - Jika user **belum login (guest/darurat)**: Tidak perlu token, **wajibkan** field `reporter_contact` dari user input (nomor HP pelapor darurat).
  - Field `text` wajib dalam kedua skenario.

## 8. Roadmap Lanjutan (Opsional)

- Tambahkan validasi whitelist status (`Menunggu`, `Diproses`, `Selesai`).
- Tambahkan middleware JWT untuk endpoint privat.
- Tambahkan refresh token dan masa aktif token yang dapat dikonfigurasi.
- Tambahkan audit log perubahan status report.
- Tambahkan pagination/filter server-side untuk endpoint list reports.
