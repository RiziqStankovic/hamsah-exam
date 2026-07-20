# Arsitektur Hamasah Exam

Frontend Next.js berkomunikasi dengan REST API Go/Gin. API menjadi satu-satunya pemilik aturan bisnis dan akses PostgreSQL. Redis digunakan untuk OTP, rate limit, distributed lock satu sesi ujian, serta state berumur pendek.

## Boundary modul backend

- `identity`: registrasi, OTP, token, profil, dan RBAC
- `questions`: kategori, bank soal, media, dan import
- `exams`: builder, schedule, publishing, dan eligibility
- `attempts`: snapshot, timer, autosave, submit, dan grading
- `proctoring`: sesi aktif dan event anti-cheat
- `commerce`: enrollment, invoice, Midtrans, dan remedial payment
- `certificates`: hasil, PDF, nomor, serta QR verification
- `reporting`: dashboard, item analysis, export, dan audit
- `notifications`: email dan in-app notifications

Setiap attempt menyimpan snapshot soal dan pilihan yang sudah diacak. Perubahan bank soal tidak boleh mengubah attempt yang telah dimulai.

## Kontrak bank soal

Pilihan jawaban disimpan sebagai array JSON tervalidasi dalam satu transaksi bersama soal. API pengelola mendukung `single_answer`, `multiple_answer`, `true_false`, `matching`, dan `ordering`. Field kunci jawaban hanya boleh dikirim melalui endpoint berizin Guru/Admin dan kelak harus dihapus saat membentuk snapshot untuk peserta.
