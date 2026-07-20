# Keputusan teknis

1. Hamasah LMS menjadi referensi identitas visual dan alur integrasi, bukan shared database.
2. Backend menggunakan Gin Framework dengan handler modular per domain.
3. PostgreSQL merupakan source of truth; tidak ada fallback JSON.
4. Redis dipakai untuk state sementara dan koordinasi, bukan penyimpanan jawaban permanen.
5. Bahasa antarmuka dasar Arab dengan locale `ar`, `en`, dan `id`; RTL harus didukung dari komponen dasar.
6. Seluruh keputusan waktu ujian dihitung backend berdasarkan waktu server.
7. Webhook pembayaran dan submit jawaban wajib idempotent.

