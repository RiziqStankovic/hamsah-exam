


PROPOSAL PENGEMBANGAN
HAMASAH EXAM PLATFORM
Platform Ujian Online Berbasis Web
HAMASAH INTERNATIONAL
PRP-LZW-2026-07-004

Disusun oleh:
Nama: Abdul Rahman Effendi
Peran: Founder lazwan.com
Tanggal: 19 Juli 2026

Proposal ini berlaku selama 30 hari sejak tanggal diterbitkan.

DAFTAR ISI
DAFTAR ISI	2
1. Pendahuluan	4
2. Tujuan Pengembangan	4
3. Target Pengguna	4
4. Alur Sistem Hamasah Exam Platform	5
4.1 Alur Peserta Ujian	5
4.2 Alur Guru / Pembuat Soal	5
4.3 Mode Akses Waktu Ujian	6
5. Ruang Lingkup Pengembangan	6
5.1 Dashboard & Monitoring Module	6
5.2 User & Participant Registration Module	6
5.3 Question Bank Module (Bank Soal)	7
5.4 Exam Builder & Scheduling Module	7
5.5 Exam Engine & Auto-Grading Module	8
5.6 Anti-Cheat & Exam Security Module	8
5.7 Enrollment & Payment Module	9
5.8 Remedial & Retake Rules Module	9
5.9 Certificate & Result Module	9
5.10 Multi-Language Interface Module	10
5.11 Item Analysis & Reporting Module	10
5.12 Email Notification Module	11
5.13 Super Admin Panel	11
5.14 Admin / Guru Panel	11
5.15 Participant Portal	12
5.16 Data Migration & Bulk Import Module	12
6. Arsitektur & Teknologi	12
6.1 Frontend	12
6.2 Backend	13
6.3 Database	13
6.4 Storage	13
6.5 Authentication	13
6.6 Payment Gateway	13
6.7 Infrastructure	13
6.8 Email Official	13
6.9 Catatan Kapasitas	13
7. Deliverables	14
8. Timeline Pengerjaan	14
8.1 Ketentuan Pelaksanaan Fast-Track	15
8.2 Prioritas Pengerjaan	15
Catatan:	16
9. Biaya dan Investasi	16
9.1 Development Hamasah Exam Platform	16
10. Skema Pembayaran	20
Catatan	20
11. Keunggulan Solusi	21
12. Ketentuan Komunikasi & Koordinasi Project	22
12.1 Alur Komunikasi	22
12.2 Koordinasi Selama Development	22
12.3 Ketentuan Testing & UAT (User Acceptance Testing)	22
12.4 Approval & Go-Live	22
13. Pembatasan Akses	23
14. Out of Scope (Di Luar Ruang Lingkup)	23
Catatan	24
15. Penutupdsvdsvs	24

1. Pendahuluan
Pelaksanaan ujian secara manual atau semi-digital seringkali menimbulkan kendala pada proses penggandaan soal, pengawasan pelaksanaan, pemeriksaan jawaban, rekapitulasi nilai, serta penyampaian hasil kepada peserta. Proses tersebut membutuhkan waktu yang panjang dan rentan terhadap kesalahan administrasi.
Hamasah International memerlukan sebuah platform ujian online berbasis web yang dapat digunakan secara berulang untuk berbagai jenis ujian, mampu menampung pelaksanaan ujian serentak, memiliki mekanisme pencegahan kecurangan, serta dapat melakukan penilaian dan penerbitan sertifikat secara otomatis.
Hamasah Exam Platform dirancang sebagai sistem ujian mandiri yang dapat diakses publik. Peserta dapat mendaftarkan akun secara mandiri, memilih ujian yang tersedia, melakukan pembayaran pendaftaran ujian melalui payment gateway, mengikuti ujian sesuai jadwal, memperoleh nilai secara otomatis, serta menerima sertifikat digital apabila dinyatakan lulus.
2. Tujuan Pengembangan
Digitalisasi pelaksanaan ujian secara menyeluruh, dari pembuatan soal hingga penerbitan hasil.
Menyediakan bank soal terpusat yang dapat digunakan kembali untuk berbagai ujian.
Mendukung pelaksanaan ujian serentak hingga 300 peserta secara bersamaan.
Mengurangi potensi kecurangan melalui mekanisme anti-cheat berbasis sistem.
Mempercepat proses penilaian melalui auto-grading.
Menyediakan sertifikat digital resmi yang dapat diverifikasi keasliannya.
Memberikan akses ujian yang terbuka bagi peserta umum melalui pendaftaran mandiri.
Menyediakan data analitik butir soal untuk evaluasi kualitas soal.
3. Target Pengguna
Level
Role
Fungsi
0
Super Admin
Mengelola konfigurasi sistem, user management, role management, kategori ujian, konfigurasi payment gateway, template sertifikat, pengaturan bahasa, monitoring seluruh aktivitas ujian dan transaksi, audit log, serta pengaturan sistem secara keseluruhan.
1
Admin, Pengawas, Guru (Pembuat Soal)
Mengelola bank soal, menyusun paket ujian, menentukan durasi, jadwal, passing grade, dan harga ujian. Melakukan monitoring pelaksanaan ujian secara real-time, meninjau catatan pelanggaran anti-cheat, melihat hasil dan analisis butir soal, mengelola peserta, serta mengunduh laporan.
2
Peserta Ujian
Mendaftarkan akun secara mandiri dengan verifikasi email/OTP, melihat daftar ujian yang tersedia, melakukan enrollment dan pembayaran ujian, mengikuti ujian sesuai jadwal, melihat nilai setelah submit, mengikuti remedial, serta mengunduh sertifikat digital apabila lulus.

4. Alur Sistem Hamasah Exam Platform
4.1 Alur Peserta Ujian
Peserta melakukan registrasi akun mandiri di website dan melakukan verifikasi email melalui kode OTP.
Peserta melihat katalog ujian yang tersedia beserta informasi jadwal, durasi, jumlah soal, passing grade, dan biaya.
Peserta melakukan enrollment pada ujian yang dipilih dan melanjutkan ke proses pembayaran melalui Midtrans.
Setelah pembayaran terkonfirmasi, sistem menerbitkan kwitansi digital dan status enrollment peserta menjadi aktif.
Peserta mengakses ujian sesuai ketentuan waktu yang ditetapkan, baik terjadwal serentak maupun fleksibel.
Sistem menjalankan timer, randomisasi soal, dan mekanisme anti-cheat selama ujian berlangsung.
Peserta melakukan submit jawaban, atau sistem melakukan auto-submit apabila waktu habis.
Sistem melakukan penilaian otomatis dan menampilkan nilai kepada peserta.
Apabila lulus, sistem menerbitkan sertifikat digital PDF bernomor dengan QR verifikasi dan mengirimkannya ke email peserta.
Apabila tidak lulus, peserta menerima email pemberitahuan beserta nilai, dan dapat mengikuti remedial sesuai ketentuan.
4.2 Alur Guru / Pembuat Soal
Guru menyusun dan mengelola soal pada bank soal berdasarkan kategori dan tingkat kesulitan.
Guru membuat paket ujian dengan menarik soal dari bank soal.
Guru menentukan durasi ujian, jumlah soal, metode randomisasi, passing grade, harga ujian, dan mode akses waktu.
Guru mempublikasikan ujian sehingga tampil pada katalog peserta.
Guru melakukan monitoring pelaksanaan ujian secara real-time.
Guru meninjau hasil ujian, catatan pelanggaran anti-cheat, dan analisis butir soal.
4.3 Mode Akses Waktu Ujian
Sistem mendukung dua mode pelaksanaan ujian yang dapat dipilih pada saat pembuatan ujian:
Mode Terjadwal (Scheduled): ujian hanya dapat diakses pada rentang tanggal dan jam tertentu, digunakan untuk pelaksanaan ujian serentak.
Mode Fleksibel (Anytime): ujian dapat diakses kapan saja oleh peserta yang telah melakukan enrollment, dalam periode aktif yang ditentukan.
5. Ruang Lingkup Pengembangan
Sistem yang dikembangkan merupakan platform ujian online berbasis web yang berfokus pada pengelolaan bank soal, penyelenggaraan ujian, pencegahan kecurangan, penilaian otomatis, dan penerbitan sertifikat digital.
Platform ini merupakan versi production-ready (final version), dirancang responsive sehingga dapat diakses melalui desktop maupun perangkat mobile browser, serta disiapkan untuk pengembangan aplikasi mobile pada tahap berikutnya.
5.1 Dashboard & Monitoring Module
Dashboard digunakan untuk memonitor seluruh aktivitas ujian dan pendaftaran peserta.
Fitur:
Statistik jumlah peserta terdaftar
Statistik ujian aktif dan ujian terjadwal
Monitoring peserta yang sedang mengerjakan ujian secara real-time
Statistik tingkat kelulusan
Statistik pendapatan dari enrollment ujian
Ringkasan catatan pelanggaran anti-cheat
Ringkasan aktivitas sistem
Export data dashboard
Mobile responsive
5.2 User & Participant Registration Module
Modul ini menangani pendaftaran akun peserta secara mandiri yang terbuka untuk umum.
Fitur:
Registrasi akun mandiri melalui website
Verifikasi email melalui kode OTP
Login dan manajemen sesi berbasis JWT
Lupa password dan reset password
Profil peserta
Riwayat ujian peserta
Status akun aktif/nonaktif
Management peserta oleh Admin
5.3 Question Bank Module (Bank Soal)
Bank soal merupakan pusat penyimpanan soal yang dapat digunakan kembali pada berbagai ujian.
Fitur:
Management bank soal terpusat
Kategori dan sub-kategori soal
Tingkat kesulitan soal (mudah, sedang, sulit)
Jenis soal pilihan ganda (single answer)
Jenis soal pilihan ganda (multiple answer)
Jenis soal benar-salah
Jenis soal menjodohkan (matching)
Jenis soal mengurutkan (ordering)
Penyisipan gambar pada soal dan pilihan jawaban
Penentuan bobot nilai per soal
Pembahasan atau penjelasan jawaban
Duplikasi dan pengarsipan soal
Import soal melalui file Excel
Pencarian dan filter soal
Catatan: soal berjenis esai atau isian panjang tidak termasuk dalam ruang lingkup fase ini, sehingga seluruh penilaian dapat dilakukan secara otomatis.
5.4 Exam Builder & Scheduling Module
Modul ini digunakan oleh Guru untuk menyusun paket ujian dan mengatur ketentuan pelaksanaannya.
Fitur:
Pembuatan paket ujian dari bank soal
Pemilihan soal secara manual atau otomatis berdasarkan kategori
Pengaturan jumlah soal per ujian
Pengaturan durasi ujian (timer per ujian)
Randomisasi urutan soal
Randomisasi urutan pilihan jawaban
Pengaturan passing grade per ujian
Pengaturan harga enrollment per ujian
Mode akses terjadwal pada tanggal dan jam tertentu
Mode akses fleksibel dalam periode aktif
Pengaturan kuota peserta
Status ujian: draft, published, closed, archived
Preview ujian sebelum dipublikasikan
Duplikasi ujian untuk penggunaan berulang
5.5 Exam Engine & Auto-Grading Module
Modul inti yang menjalankan proses pelaksanaan dan penilaian ujian.
Fitur:
Halaman pengerjaan ujian yang responsive untuk desktop dan mobile
Timer hitung mundur dengan sinkronisasi waktu server
Auto-save jawaban peserta secara berkala
Resume session: peserta dapat melanjutkan ujian dengan sisa waktu apabila koneksi terputus
Navigasi soal dan penanda soal ragu-ragu
Konfirmasi sebelum submit
Auto-submit otomatis saat waktu habis
Penilaian otomatis seluruh jenis soal
Perhitungan nilai berdasarkan bobot soal
Penentuan status lulus atau tidak lulus berdasarkan passing grade
Tampilan hasil nilai kepada peserta setelah submit
Dukungan pelaksanaan serentak hingga 300 peserta
5.6 Anti-Cheat & Exam Security Module
Modul ini digunakan untuk meminimalkan potensi kecurangan selama pelaksanaan ujian. Seluruh pelanggaran yang terdeteksi dicatat sebagai flag pada log peserta tanpa menghentikan ujian secara otomatis, sehingga keputusan akhir tetap berada pada pengawas.
Fitur:
Deteksi perpindahan tab dan perpindahan window
Deteksi keluar dari mode fullscreen
Pemaksaan mode fullscreen selama ujian berlangsung
Pemblokiran copy, cut, dan paste
Pemblokiran klik kanan dan menu konteks
Pemblokiran shortcut developer tools dan print
Pencegahan seleksi teks pada halaman ujian
Pembatasan satu sesi ujian aktif per akun peserta
Pencatatan seluruh pelanggaran pada log ujian dengan penanda waktu
Penghitungan jumlah pelanggaran per peserta
Penandaan peserta dengan pelanggaran tinggi untuk ditinjau pengawas
Laporan pelanggaran per ujian dan per peserta
Catatan: mekanisme anti-cheat pada fase ini merupakan lockdown berbasis browser. Rekaman webcam atau video proctoring tidak termasuk dalam ruang lingkup fase ini.
5.7 Enrollment & Payment Module
Modul ini menangani proses pendaftaran peserta pada suatu ujian beserta pembayarannya melalui payment gateway.
Fitur:
Katalog ujian yang tersedia untuk peserta
Proses enrollment ujian oleh peserta
Harga enrollment yang ditentukan per ujian oleh Guru
Integrasi payment gateway Midtrans
Pembuatan payment request atau payment link
Callback dan webhook status pembayaran
Sinkronisasi status pembayaran otomatis
Aktivasi akses ujian otomatis setelah pembayaran terkonfirmasi
Kwitansi atau invoice digital enrollment
Nomor invoice otomatis
Riwayat transaksi peserta
Monitoring seluruh transaksi oleh Admin dan Super Admin
Export data transaksi
Catatan: sesuai kebijakan yang ditetapkan, biaya enrollment yang telah dibayarkan tidak dapat dikembalikan (non-refundable).
5.8 Remedial & Retake Rules Module
Modul ini mengatur ketentuan pengulangan ujian bagi peserta yang belum mencapai passing grade.
Fitur:
Deteksi otomatis status tidak lulus berdasarkan passing grade
Remedial kesempatan pertama tanpa biaya tambahan
Remedial kesempatan kedua dan seterusnya dikenakan biaya sebesar 50% dari harga ujian
Remedial tanpa batas jumlah pengulangan
Pengacakan ulang soal dari bank soal yang sama pada setiap remedial
Riwayat seluruh percobaan ujian per peserta
Pencatatan nilai pada setiap percobaan
Penentuan nilai final berdasarkan percobaan terakhir yang lulus
Monitoring peserta remedial oleh Admin
5.9 Certificate & Result Module
Modul ini menangani penerbitan hasil ujian dan sertifikat digital.
Fitur:
Tampilan hasil nilai secara langsung setelah submit
Penerbitan sertifikat digital PDF bagi peserta yang lulus
Nomor sertifikat otomatis
QR code verifikasi keaslian sertifikat
Halaman verifikasi sertifikat publik
Template sertifikat dengan identitas dan logo lembaga
Pengiriman sertifikat ke email peserta secara otomatis
Pengiriman email pemberitahuan hasil beserta nilai bagi peserta yang tidak lulus
Download ulang sertifikat melalui portal peserta
Riwayat penerbitan sertifikat
5.10 Multi-Language Interface Module
Sistem menggunakan Bahasa Arab sebagai bahasa dasar antarmuka, dengan opsi peralihan ke Bahasa Inggris dan Bahasa Indonesia.
Fitur:
Antarmuka dasar berbahasa Arab
Toggle peralihan bahasa Arab, Inggris, dan Indonesia
Dukungan tata letak RTL (right-to-left) untuk Bahasa Arab
Dukungan tata letak LTR untuk Bahasa Inggris dan Indonesia
Penyimpanan preferensi bahasa per pengguna
File terjemahan terpusat yang mudah diperbarui
Catatan: peralihan bahasa berlaku pada antarmuka sistem. Isi soal ditampilkan sesuai bahasa yang diinput oleh Guru dan tidak diterjemahkan secara otomatis.
5.11 Item Analysis & Reporting Module
Modul ini menyediakan laporan hasil ujian serta analisis kualitas butir soal.
Fitur:
Laporan hasil ujian per peserta
Laporan hasil ujian per paket ujian
Rekap nilai dan peringkat peserta
Statistik tingkat kelulusan
Distribusi nilai peserta
Analisis butir soal: tingkat kesukaran (difficulty index)
Analisis butir soal: daya pembeda (discrimination index)
Analisis efektivitas pengecoh (distractor analysis)
Statistik soal yang paling sering dijawab salah
Laporan pelanggaran anti-cheat
Laporan pendapatan enrollment ujian
Export Excel
Export PDF
Dashboard analytics
5.12 Email Notification Module
Notifikasi operasional harian ditampilkan di dalam sistem. Pengiriman email dibatasi pada kebutuhan penting berikut.
Fitur:
Email verifikasi akun (OTP)
Email reset password
Email konfirmasi pembayaran dan kwitansi enrollment
Email hasil ujian beserta nilai
Email sertifikat kelulusan dengan lampiran PDF
Notifikasi in-app untuk jadwal dan pengumuman ujian
Status pengiriman email dengan opsi kirim ulang
5.13 Super Admin Panel
Role: Super Admin, Level 0
Fitur:
Management user
Management role dan hak akses
Management Admin, Pengawas, dan Guru
Management kategori ujian
Management konfigurasi sistem
Management konfigurasi payment gateway
Management template sertifikat
Management pengaturan bahasa
Monitoring seluruh ujian dan transaksi
Audit log aktivitas
Backup dan restore
Master configuration
5.14 Admin / Guru Panel
Role: Admin, Pengawas, Guru, Level 1
Fitur:
Management bank soal
Management paket ujian dan penjadwalan
Management peserta ujian
Monitoring pelaksanaan ujian real-time
Peninjauan catatan pelanggaran anti-cheat
Peninjauan hasil dan analisis butir soal
Management penerbitan sertifikat
Reporting dan export data
5.15 Participant Portal
Role: Peserta Ujian, Level 2
Fitur:
Login portal peserta
Katalog ujian yang tersedia
Enrollment dan pembayaran ujian
Halaman pelaksanaan ujian
Tampilan hasil dan nilai
Riwayat ujian dan percobaan remedial
Download sertifikat dan kwitansi
Profil peserta
Toggle bahasa antarmuka
Responsive mobile
5.16 Data Migration & Bulk Import Module
Modul ini digunakan untuk mempercepat proses setup awal sistem dengan melakukan import data dari file Excel yang telah disiapkan.
Fitur:
Import bank soal dari file Excel
Import data peserta dari file Excel
Validasi format data sebelum import
Penyesuaian template import sesuai kebutuhan awal project
Setup awal master data
6. Arsitektur & Teknologi
Sistem dibangun dengan pendekatan modern, modular, dan scalable.
6.1 Frontend
Typescript
Next.js
Tailwind CSS
Responsive design
Dukungan RTL untuk Bahasa Arab
6.2 Backend
Golang
REST API
6.3 Database
PostgreSQL
Database terpisah dari LMS dan sistem existing lainnya
6.4 Storage
Cloud Storage (TencentCloud Object Storage) untuk gambar soal dan file sertifikat
6.5 Authentication
JWT
Verifikasi email berbasis OTP
6.6 Payment Gateway
Midtrans milik Hamasah International
6.7 Infrastructure
VPS / Cloud Server Tencent Cloud Milik Hamasah
Subdomain Hamasah
Web Server
SSL HTTPS
SCM: Github Hamasah
Deployment Platform: Vercel Hamasah
Github Actions
6.8 Email Official
1 email official dari hamasah untuk pengiriman notifikasi sistem
6.9 Catatan Kapasitas
Sistem dirancang untuk mendukung pelaksanaan ujian serentak hingga 300 peserta. Untuk menjamin performa pada beban puncak, spesifikasi minimum server yang direkomendasikan adalah 4 vCPU, RAM 8 GB, dan SSD 100 GB. Penyediaan dan pembiayaan infrastruktur menjadi tanggung jawab pihak Hamasah International.
7. Deliverables
Berikut hasil yang akan diserahkan:
Platform Ujian Online (Hamasah Exam Platform)
Dashboard Admin
Super Admin Panel
Modul Bank Soal
Modul Exam Builder dan Scheduling
Exam Engine dengan Auto-Grading
Modul Anti-Cheat
Modul Enrollment dan Payment
Modul Sertifikat Digital
Participant Portal
Reporting dan Item Analysis
Source Code Frontend
Source Code Backend
Database
Dokumentasi penggunaan
Deployment Production
Seluruh akses sistem, repository, dan environment
8. Timeline Pengerjaan
Berdasarkan target Go-Live yang ditetapkan oleh pihak Hamasah International, proyek dilaksanakan dengan skema pengerjaan terakselerasi (fast-track) selama 11 hari kalender, terhitung sejak 21 Juli 2026 hingga 31 Juli 2026, dengan rincian sebagai berikut:
Periode
Tahap
Aktivitas
21 Juli 2026
Kickoff Project & Requirement Freeze
Kickoff meeting, finalisasi kebutuhan bisnis dan teknis, penyerahan akses environment, penguncian requirement, dan penyusunan struktur database.
21 - 27 Juli 2026
Development Sprint
Pengembangan Bank Soal, Exam Builder, Exam Engine, Auto-Grading, Anti-Cheat, Enrollment & Payment, Sertifikat Digital, Multi-Language, Dashboard, Admin Panel, dan Super Admin Panel.
28 Juli 2026
Internal Testing & Load Testing
Pengujian internal, pengujian beban simulasi 300 peserta serentak, perbaikan bug, dan validasi fitur.
29 - 30 Juli 2026
User Acceptance Test (UAT)
Pengujian bersama pihak Hamasah International dan penyempurnaan berdasarkan feedback.
31 Juli 2026
Deployment, Go-Live & Training
Deployment ke environment production, aktivasi sistem, training penggunaan sistem, dan serah terima seluruh akses.
1 - 30 Agustus 2026
Support & Monitoring
Pendampingan, monitoring, dan minor bug fixing selama 30 hari setelah sistem berjalan.

8.1 Ketentuan Pelaksanaan Fast-Track
Target Go-Live pada 31 Juli 2026 merupakan tenggat yang bersifat tetap. Untuk memastikan target tersebut tercapai, pelaksanaan proyek mensyaratkan hal-hal berikut:
Seluruh requirement dikunci (requirement freeze) pada tanggal kickoff. Perubahan requirement setelah tanggal tersebut akan dialihkan ke fase pengembangan berikutnya.
Seluruh akses yang dibutuhkan, meliputi VPS, Github, Vercel, subdomain, akun Midtrans, email official, dan object storage, telah diserahkan paling lambat pada tanggal kickoff.
Feedback, review, dan approval dari pihak Hamasah International diberikan pada hari yang sama, maksimal 1x24 jam.
Materi konten seperti bank soal awal, logo, identitas lembaga, dan desain sertifikat disediakan oleh pihak Hamasah International paling lambat pada tanggal kickoff.
PIC dari kedua belah pihak tersedia untuk koordinasi harian selama masa pengerjaan.
8.2 Prioritas Pengerjaan
Dengan mempertimbangkan rentang waktu pengerjaan, pengembangan dilaksanakan berdasarkan urutan prioritas berikut untuk memastikan seluruh fungsi inti ujian siap digunakan pada tanggal Go-Live:
Prioritas
Modul
Target
P1
Bank Soal, Exam Builder & Scheduling, Exam Engine & Auto-Grading, Anti-Cheat, Registrasi Peserta, dan Admin Panel
Siap dan teruji pada tanggal Go-Live, 31 Juli 2026
P2
Enrollment & Payment (Midtrans), Sertifikat Digital & QR Verifikasi, Remedial Rules, dan Email Notification
Siap pada tanggal Go-Live, 31 Juli 2026
P3
Item Analysis, Reporting lanjutan, Multi-Language (Inggris & Indonesia), dan Bulk Import
Diselesaikan pada tanggal Go-Live dan disempurnakan pada masa support 30 hari

Catatan:
Progress pengerjaan akan dilaporkan setiap hari selama masa development.
Keterlambatan penyerahan akses, konten, feedback, atau approval dari pihak terkait dapat mempengaruhi ketercapaian target Go-Live.
Sistem yang dikembangkan merupakan versi final (production-ready), bukan MVP.
Seluruh fitur dirancang responsive untuk perangkat desktop dan mobile, serta siap dikembangkan menjadi aplikasi Android dan iOS pada fase berikutnya.
Penyempurnaan minor pada modul prioritas P3 dilakukan pada masa support tanpa biaya tambahan.
9. Biaya dan Investasi
9.1 Development Hamasah Exam Platform
Biaya pengembangan mencakup pembangunan sistem versi production-ready (final version) yang terdiri dari beberapa modul utama sebagai berikut:
No
Modul
Deskripsi
Biaya
1
Dashboard & Monitoring Module
Dashboard statistik peserta, ujian aktif, monitoring pelaksanaan ujian real-time, tingkat kelulusan, ringkasan pendapatan enrollment, dan ringkasan aktivitas sistem.
Rp 1.500.000
2
User & Participant Registration Module
Registrasi akun mandiri, verifikasi email OTP, login, reset password, profil peserta, riwayat ujian, dan management peserta oleh admin.
Rp 1.500.000
3
Question Bank Module
Bank soal terpusat, kategori dan tingkat kesulitan, dukungan soal pilihan ganda, benar-salah, menjodohkan, dan mengurutkan, gambar pada soal, bobot nilai, serta import soal via Excel.
Rp 2.500.000
4
Exam Builder & Scheduling Module
Penyusunan paket ujian dari bank soal, pengaturan durasi, randomisasi soal dan jawaban, passing grade, harga ujian, kuota peserta, serta mode akses terjadwal dan fleksibel.
Rp 2.500.000
5
Exam Engine & Auto-Grading Module
Halaman pengerjaan ujian, timer server-side, auto-save, resume session saat koneksi terputus, auto-submit, penilaian otomatis, dan dukungan 300 peserta serentak.
Rp 3.000.000
6
Anti-Cheat & Exam Security Module
Deteksi perpindahan tab dan window, pemaksaan fullscreen, blokir copy paste, blokir klik kanan dan shortcut, pembatasan sesi ganda, serta pencatatan dan pelaporan pelanggaran.
Rp 2.000.000
7
Enrollment & Payment Module
Katalog ujian, proses enrollment, integrasi payment gateway Midtrans, payment link, webhook status pembayaran, aktivasi akses otomatis, kwitansi digital, dan riwayat transaksi.
Rp 2.500.000
8
Remedial & Retake Rules Module
Deteksi status tidak lulus, remedial pertama gratis, remedial berikutnya 50% dari harga ujian, pengacakan ulang soal, serta riwayat seluruh percobaan ujian.
Rp 1.000.000
9
Certificate & Result Module
Tampilan hasil setelah submit, sertifikat PDF bagi peserta lulus, nomor sertifikat otomatis, QR verifikasi, halaman verifikasi publik, dan pengiriman ke email peserta.
Rp 1.750.000
10
Multi-Language Interface Module
Antarmuka dasar Bahasa Arab dengan dukungan RTL, toggle bahasa Inggris dan Indonesia, serta penyimpanan preferensi bahasa pengguna.
Rp 1.500.000
11
Item Analysis & Reporting Module
Laporan hasil ujian, rekap nilai dan peringkat, distribusi nilai, analisis tingkat kesukaran, daya pembeda, analisis pengecoh, laporan pelanggaran, serta export Excel dan PDF.
Rp 1.750.000
12
Admin Panel & Super Admin Panel
Management user, role, kategori ujian, konfigurasi sistem, konfigurasi payment gateway, template sertifikat, dan audit log.
Rp 1.750.000
13
Email Notification Module
Email OTP verifikasi, reset password, konfirmasi pembayaran, hasil ujian, dan pengiriman sertifikat kelulusan.
Rp 750.000
14
Data Migration & Bulk Import Module
Setup awal data dari file Excel, termasuk import bank soal dan data peserta, serta validasi format data agar proses awal penggunaan sistem lebih cepat.
Rp 1.000.000
15
QA Testing, Load Testing, Deployment & Training
Internal testing, pengujian beban 300 peserta serentak, UAT, deployment production, dan training pengguna.
Rp 1.500.000
16
Clean, Security Code and Infrastructure
Clean, Secure System and Implementation
Rp 1.500.000
17
Support & Monitoring
Support pasca Go-Live selama 30 hari
Free / Included
Total Investasi Normal
Rp 28.000.000
Diskon Partnership
- Rp 1.500.000
Diskon Project Progressive
- Rp 1.500.000
Subtotal Setelah Kalkulasi Diskon
Rp 25.000.000
Total Investasi Project
Rp 25.000.000

Catatan: proyek ini dilaksanakan dengan skema pengerjaan terakselerasi (fast-track). Biaya percepatan pengerjaan (rush fee) tidak dibebankan kepada pihak Hamasah International sebagai bentuk dukungan atas kerja sama yang telah berjalan.
Included Services
Harga di atas sudah mencakup:
Analisis kebutuhan sistem.
Desain UI/UX responsive dengan dukungan RTL.
Development frontend dan backend.
Dashboard dan monitoring ujian.
Bank soal dengan dukungan multi jenis soal.
Exam builder, penjadwalan, dan randomisasi soal.
Exam engine dengan timer dan auto-grading.
Modul anti-cheat berbasis browser.
Registrasi peserta mandiri dengan verifikasi OTP.
Integrasi payment gateway Midtrans untuk enrollment ujian.
Kwitansi digital enrollment.
Aturan remedial dan retake.
Sertifikat digital PDF dengan nomor otomatis dan QR verifikasi.
Halaman verifikasi sertifikat publik.
Email notification sesuai ruang lingkup.
Multi-language interface Arab, Inggris, dan Indonesia.
Item analysis dan reporting module.
Export laporan Excel dan PDF.
Admin Panel dan Super Admin Panel.
Data migration dan bulk import awal.
Clean code, basic security, dan infrastructure preparation.
Load testing simulasi 300 peserta serentak.
Source code ownership.
Deployment ke production environment.
User Acceptance Test.
Training pengguna.
Support dan monitoring selama 30 hari.
Dokumentasi penggunaan sistem.
Tidak Termasuk
Biaya berikut tidak termasuk dalam nilai investasi proyek:
Domain, subdomain, dan SSL Certificate.
VPS / Cloud Infrastructure.
Biaya layanan Payment Gateway pihak ketiga.
Biaya transaksi dari Payment Gateway.
Email Service Provider.
Object Storage.
WhatsApp API Official.
Penyusunan konten dan materi soal ujian.
Desain grafis sertifikat kustom di luar template standar.
Maintenance setelah masa support 30 hari berakhir.
Pengembangan Mobile Application Android dan iOS.
Integrasi dengan LMS dan sistem existing lainnya.
Webcam proctoring dan rekaman video ujian.
Aplikasi lockdown browser berbasis desktop native.
Penetration Test atau security audit dari pihak ketiga.
Penambahan fitur di luar ruang lingkup proyek yang telah disepakati.
Catatan
Sistem yang dikembangkan merupakan versi final atau production-ready, bukan MVP.
Database PostgreSQL dibuat terpisah dari sistem LMS, sistem pendaftaran, dan sistem pembayaran asrama yang sudah berjalan.
Seluruh fitur dirancang responsive untuk desktop dan mobile browser.
Sistem dipersiapkan untuk pengembangan Mobile Application pada fase berikutnya.
Harga khusus diberikan kepada Hamasah International sebagai partner dan customer existing dari Lazwan Digital Studio.
Penambahan fitur di luar ruang lingkup proyek akan dibahas pada fase pengembangan berikutnya.
Support dan monitoring pasca Go-Live selama 30 hari diberikan secara free / included sebagai bagian dari komitmen Lazwan Digital Studio dalam memastikan sistem dapat berjalan dengan baik pada masa awal penggunaan.
Layanan support 30 hari mencakup bantuan operasional, pengecekan kendala, monitoring awal penggunaan sistem, serta minor adjustment sesuai ruang lingkup yang telah disepakati.
10. Skema Pembayaran
Pembayaran proyek dilakukan dalam dua tahap sebagai berikut:
Tahap
Persentase
Nominal
Keterangan
Down Payment (Kickoff Project)
25%
Rp 6.250.000
Pembayaran pertama dilakukan setelah proposal disetujui dan sebelum proses development dimulai.
Pelunasan (Go-Live & Serah Terima)
75%
Rp 18.750.000
Pembayaran kedua dilakukan setelah sistem selesai dikembangkan, dilakukan deployment ke production, pelaksanaan training pengguna, serta serah terima seluruh akses sistem, source code, dan repository.
Total
100%
Rp 25.000.000



Catatan
Project akan dimulai setelah pembayaran tahap pertama (Down Payment) diterima.
Serah terima seluruh akses sistem, source code, repository, dan environment dilakukan setelah pelunasan diterima.
Masa support dan monitoring diberikan selama 30 hari setelah sistem Go-Live.
Revisi minor yang masih termasuk dalam ruang lingkup (scope) proyek akan dilakukan tanpa biaya tambahan selama masa support berlangsung.
Perubahan fitur atau penambahan requirement di luar scope akan masuk ke fase pengembangan berikutnya.
Pembayaran dapat dilakukan melalui transfer ke rekening berikut:
Bank Mandiri
No. Rekening : 1270014067159
Atas Nama : Abdul Rahman Effendi
11. Keunggulan Solusi
Production Ready (Final Version)
Dapat Digunakan Berulang untuk Berbagai Jenis Ujian
Bank Soal Terpusat dan Reusable
Dukungan Multi Jenis Soal
Randomisasi Soal dan Pilihan Jawaban
Timer Server-Side dan Auto-Submit
Resume Session saat Koneksi Terputus
Auto-Grading Otomatis
Anti-Cheat Berbasis Browser
Pencatatan dan Pelaporan Pelanggaran
Mendukung 300 Peserta Serentak
Mode Ujian Terjadwal dan Fleksibel
Pendaftaran Peserta Mandiri dengan Verifikasi OTP
Integrasi Payment Gateway Midtrans
Kwitansi Enrollment Otomatis
Aturan Remedial Otomatis
Sertifikat Digital dengan QR Verifikasi
Halaman Verifikasi Sertifikat Publik
Analisis Butir Soal
Reporting dan Analytics
Export Excel dan PDF
Multi Bahasa Arab, Inggris, dan Indonesia
Dukungan Tata Letak RTL
Multi Role Access
Super Admin Panel
Admin Panel
Participant Portal
Mobile Responsive
Arsitektur Modular dan Scalable
Database Terpisah dari LMS dan Sistem Existing
Backup dan Restore Data
Audit Log Aktivitas
Keamanan Berbasis Role
Source Code Ownership
Mudah Dikembangkan di Masa Mendatang
Siap Integrasi dengan Sistem Lain
Siap Dikembangkan Menjadi Mobile Application
Support dan Monitoring Pasca Go-Live
Teknologi Modern dan Open Source
High Maintainability
Future Ready
12. Ketentuan Komunikasi & Koordinasi Project
12.1 Alur Komunikasi
Komunikasi dilakukan secara aktif dan intensif setiap hari selama masa project.
Media komunikasi dapat berupa WhatsApp Group / Chat, Email untuk kebutuhan formal, serta meeting online melalui Google Meet atau Zoom.
Setiap perubahan requirement, feedback, atau approval wajib melalui PIC untuk menghindari miskomunikasi.
File dan dokumentasi tersimpan di google drive.
12.2 Koordinasi Selama Development
Progress update akan diberikan setiap hari oleh tim Lazwan.
Mengingat skema pengerjaan fast-track, pihak klien diharapkan memberikan feedback dalam waktu maksimal 1x24 jam.
Keterlambatan feedback dapat berdampak langsung pada ketercapaian target Go-Live 31 Juli 2026.
12.3 Ketentuan Testing & UAT (User Acceptance Testing)
Pada tahap testing, sistem akan diberikan kepada pihak Hamasah International untuk dilakukan pengecekan menyeluruh (UAT).
PIC dari kedua belah pihak wajib aktif berkoordinasi selama proses testing berlangsung.
Feedback hasil testing harus disampaikan secara terstruktur dalam bentuk list issue atau revisi.
Revisi yang termasuk dalam scope akan dikerjakan tanpa biaya tambahan.
Pengujian beban (load testing) simulasi 300 peserta serentak dilakukan sebelum tahap UAT.
12.4 Approval & Go-Live
Sistem akan dianggap siap go-live setelah mendapatkan approval dari PIC pihak Hamasah International.
Penambahan fitur atau perubahan requirement baru setelah proses Go-Live akan diperlakukan sebagai pengembangan lanjutan (Phase berikutnya). Selama masa support, perbaikan bug dan penyesuaian minor yang masih berada dalam ruang lingkup proyek akan dilakukan tanpa biaya tambahan.
13. Pembatasan Akses
Lazwan akan diberikan akses yang diperlukan terhadap environment dan layanan pendukung yang dimiliki Hamasah International untuk mendukung proses pengembangan dan integrasi sistem, meliputi VPS atau Cloud Server, repository Github, platform deployment Vercel, subdomain, akun payment gateway Midtrans, email official, dan object storage.
Seluruh akses tersebut diserahkan paling lambat pada tanggal kickoff project, dan akan dikembalikan sepenuhnya kepada pihak Hamasah International pada saat serah terima proyek.
14. Out of Scope (Di Luar Ruang Lingkup)
Untuk menjaga fokus pengembangan pada platform ujian online, beberapa fitur berikut belum termasuk dalam ruang lingkup proyek saat ini dan dapat dikembangkan pada fase berikutnya apabila diperlukan:
Soal berjenis esai, isian panjang, dan penilaian manual.
Webcam proctoring dan rekaman video pelaksanaan ujian.
AI proctoring dan deteksi kecurangan berbasis computer vision.
Aplikasi lockdown browser berbasis desktop native.
Mobile Application Android dan iOS.
Push notification mobile.
Integrasi dengan LMS Hamasah.
Integrasi dengan Sistem Pendaftaran Hamasah.
Integrasi dengan Sistem Pembayaran Asrama Hamasah.
Single Sign-On (SSO) dengan sistem existing.
Integrasi dengan sistem ERP atau Accounting.
Integrasi dengan aplikasi pihak ketiga selain Payment Gateway Midtrans.
Notifikasi WhatsApp dan WhatsApp API Official berbayar.
SMS Gateway.
Terjemahan otomatis isi soal ke dalam beberapa bahasa.
Ujian berbasis adaptive testing.
Ujian dengan soal berbasis audio atau video interaktif.
Sistem pembelajaran, materi, dan kelas online.
Sistem absensi peserta.
Multi cabang / multi lembaga.
Multi tenant system.
Workflow approval kompleks.
Multi currency.
Sistem refund otomatis.
AI Chatbot dan automation system.
Business Intelligence (BI) dan advanced analytics.
Data warehouse.
High Availability Cluster dan Load Balancer.
Disaster Recovery Site (DRS).
Integrasi dengan perangkat fingerprint atau RFID.
Audit compliance khusus.
Penetration test dan security assessment.
Maintenance dan operasional setelah masa support berakhir.
Hosting, domain, email, dan infrastruktur cloud pihak ketiga.
Migrasi data dari sistem existing (jika diperlukan) akan dilakukan sebagai proyek terpisah.
Perubahan major requirement atau penambahan fitur baru setelah proses User Acceptance Test (UAT) akan masuk ke fase pengembangan berikutnya.
Catatan
Pengembangan fitur tambahan di luar ruang lingkup proyek dapat dilakukan pada fase berikutnya sesuai kebutuhan operasional dan pertumbuhan sistem Hamasah International.
Mekanisme anti-cheat pada fase ini menggunakan pendekatan lockdown berbasis browser. Implementasi webcam proctoring maupun aplikasi lockdown browser native dapat dilakukan pada fase berikutnya apabila diperlukan.
15. Penutup
Proposal ini disusun sebagai langkah dalam mendukung transformasi digital penyelenggaraan ujian di Hamasah International melalui pembangunan Hamasah Exam Platform, sebuah platform ujian online yang terintegrasi, aman, modern, dan mudah digunakan oleh seluruh pihak yang terlibat.
Kami percaya bahwa digitalisasi proses ujian akan membantu meningkatkan efisiensi penyelenggaraan, menjaga integritas pelaksanaan ujian, mempercepat proses penilaian dan penerbitan hasil, serta memberikan pengalaman yang lebih baik bagi peserta, guru, pengawas, dan pihak pengelola.
PT. Lazwan Global Teknologi melalui unit bisnis Lazwan Digital Studio berkomitmen untuk menghadirkan solusi yang andal, scalable, dan siap dikembangkan seiring dengan pertumbuhan kebutuhan operasional Hamasah International di masa mendatang.
Sistem yang dikembangkan merupakan versi final (production-ready), dibangun dengan teknologi modern, arsitektur yang modular, serta dipersiapkan untuk mendukung pengembangan lanjutan seperti aplikasi mobile, integrasi dengan ekosistem LMS, maupun sistem digital lainnya yang dimiliki oleh Hamasah International.
Kami berharap proposal ini dapat menjadi kelanjutan dari kolaborasi yang berkelanjutan dalam membangun ekosistem digital yang terintegrasi dan memberikan manfaat jangka panjang bagi seluruh civitas Hamasah International.
Atas perhatian, kepercayaan, dan kesempatan yang diberikan, kami mengucapkan terima kasih.
Hormat kami,
PT. Lazwan Global Teknologi
Lazwan Digital Studio
Abdul Rahman Effendi
Founder
