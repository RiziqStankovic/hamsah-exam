# Hamasah Exam

Platform ujian online Hamasah International. Repository ini berisi frontend Next.js dan REST API Go menggunakan Gin.

## Stack

- Frontend: Next.js, TypeScript, Tailwind CSS
- Backend: Go, Gin, pgx
- Database: PostgreSQL
- Cache/session coordination: Redis opsional; PostgreSQL digunakan pada fase awal

## Menjalankan lokal

Prasyarat: Node.js, Go, dan Docker.

```bash
cp .env.example .env
cp frontend/.env.example frontend/.env.local
docker compose up -d
npm install
npm run migrate
npm run dev
```

Konfigurasi development backend juga tersedia di `backend/.env`. File `.env` tidak disimpan ke Git. Ganti seluruh secret dan credential sebelum deployment production.

Frontend tersedia di `http://localhost:3000`, API di `http://localhost:8080`, dan health check di `http://localhost:8080/api/v1/health`.

## Docker

Build dan jalankan seluruh stack lokal:

```bash
docker compose up --build
```

Image terpisah tersedia di:

- `backend/Dockerfile` untuk API Go di port `8080`
- `frontend/Dockerfile` untuk Next.js di port `3000`

Backend production membutuhkan `DATABASE_URL`, `JWT_SECRET` minimal 32 karakter, dan `RESEND_API_KEY`. Untuk development compose, migrasi otomatis aktif dengan `AUTO_MIGRATE=true`.

## CI GitHub Actions

Workflow tersedia di `.github/workflows/ci.yml` dan menjalankan:

- backend `go test ./...`
- frontend `npm run typecheck` dan `npm run build`
- build Docker image frontend/backend
- publish image ke GHCR saat push ke `main` atau `master`

Set repository variable `NEXT_PUBLIC_API_URL` bila image frontend production perlu diarahkan ke API publik.

Jalankan backend pada terminal terpisah:

```bash
cd backend
go run ./cmd/api
```

Endpoint identity tersedia di `/api/v1/auth`: `register`, `verify-email`, `resend-verification`, `login`, `refresh`, `logout`, `me`, `forgot-password`, dan `reset-password`. Dalam development, OTP hanya ikut dikembalikan apabila `EXPOSE_DEV_OTP=true`; opsi ini selalu diabaikan pada production. Production menggunakan Resend dan mewajibkan `RESEND_API_KEY`.

UI bank soal pengelola tersedia di `http://localhost:3000/admin/questions` setelah login sebagai Guru, Admin, atau Super Admin.

Redis tidak wajib pada fase awal. Dengan `USE_REDIS=false`, OTP dan cooldown disimpan secara transaksional di PostgreSQL. Untuk mengaktifkan Redis kemudian, jalankan service profile Redis dan ubah `USE_REDIS=true`:

```bash
docker compose --profile redis up -d
```

Lihat [arsitektur](docs/architecture.md) dan [keputusan teknis](docs/decisions.md).
