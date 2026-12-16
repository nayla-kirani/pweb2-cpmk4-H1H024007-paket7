# Jawaban Konsep – CPMK 4 Paket 7

**Nama:** Nayla Zazki Kirani  
**NIM:** H1H024007  
**Paket:** 7  
**Proyek:** Bank Sampah Digital

## 1. Mengapa proyek menggunakan REST API dan format JSON?

REST API digunakan agar fungsi pengelolaan bank sampah dapat diakses melalui endpoint yang terpisah berdasarkan sumber daya, seperti nasabah, jenis sampah, deposit, dan withdrawal. Setiap endpoint menggunakan HTTP method sesuai operasinya: GET untuk membaca, POST untuk menambah, PUT/PATCH untuk memperbarui, dan DELETE untuk menghapus data. JSON dipilih sebagai format pertukaran data karena ringan, mudah dibaca, dan didukung oleh Postman maupun aplikasi client lain. Prefix `/api/v1` juga membuat versi API jelas dan memudahkan pengembangan berikutnya tanpa harus mengubah seluruh endpoint sekaligus.

## 2. Bagaimana relasi database dan perhitungan saldo diterapkan?

Database menggunakan lima tabel utama, yaitu `users`, `customers`, `waste_types`, `deposits`, dan `withdrawals`. Satu nasabah dapat memiliki banyak transaksi deposit dan withdrawal. Setiap deposit terhubung dengan satu nasabah dan satu jenis sampah, sedangkan setiap withdrawal terhubung dengan satu nasabah. Relasi tersebut diterapkan menggunakan foreign key agar data transaksi tidak menunjuk ke data induk yang tidak tersedia. Nilai deposit dihitung otomatis dari berat sampah dikalikan harga per kilogram yang tersimpan pada tabel jenis sampah. Saldo nasabah dihitung dari total seluruh deposit dikurangi total seluruh withdrawal, sehingga saldo tidak disimpan sebagai angka terpisah yang berisiko tidak sinkron.

## 3. Bagaimana autentikasi dan validasi transaksi dilakukan?

Pengguna melakukan registrasi dan login melalui endpoint autentikasi. Password disimpan dalam bentuk hash menggunakan bcrypt, bukan sebagai teks biasa. Setelah login berhasil, sistem memberikan JWT yang dikirim client melalui header `Authorization: Bearer <token>` untuk mengakses endpoint yang dilindungi middleware. Request juga diperiksa menggunakan validator dan pemeriksaan tambahan pada controller, misalnya ID harus valid, berat dan nominal harus lebih dari nol, serta tanggal harus menggunakan format `YYYY-MM-DD`. Sebelum withdrawal disimpan, sistem menghitung saldo terkini dalam transaksi database dan mengunci data nasabah agar pemeriksaan saldo lebih konsisten ketika ada permintaan bersamaan. Jika nominal penarikan melebihi saldo, request ditolak dengan HTTP 422 Unprocessable Entity dan transaksi tidak disimpan.

## 4. Contoh pengujian yang perlu diperlihatkan

1. Registrasi dan login berhasil, kemudian gunakan JWT untuk mengakses `GET /api/v1/auth/me`.
2. Coba akses endpoint yang dilindungi tanpa token dan tunjukkan respons `401 Unauthorized`.
3. Uji operasi CRUD pada nasabah, jenis sampah, deposit, dan withdrawal.
4. Tambahkan deposit, lalu tunjukkan total deposit yang dihitung dari berat dikalikan harga per kilogram.
5. Lakukan withdrawal dengan nominal di bawah saldo dan pastikan transaksi berhasil.
6. Lakukan withdrawal melebihi saldo dan pastikan sistem menolak request dengan `422 Unprocessable Entity`.
7. Tunjukkan `GET /api/v1/customers/:id` untuk melihat detail nasabah beserta saldo, serta `GET /api/v1/customers/:id/mutations` untuk riwayat kredit, debit, dan saldo berjalan.
8. Uji filter deposit menggunakan `GET /api/v1/deposits?customer_id=1&dari=2026-12-01&sampai=2026-12-31`.

## 5. Struktur dan teknologi yang digunakan

- **Go dan Fiber v3:** membangun server dan routing REST API.
- **GORM:** menghubungkan aplikasi dengan database MySQL dan mengelola operasi data.
- **MySQL:** menyimpan akun, nasabah, jenis sampah, dan transaksi.
- **JWT:** mengautentikasi permintaan pada endpoint yang dilindungi.
- **bcrypt:** melakukan hashing password.
- **Validator:** memeriksa format dan aturan data masukan.
- **Postman:** menguji endpoint dan respons API.
- **Git dan GitHub:** menyimpan kode sumber serta riwayat perubahan.

---
Dokumen ini menjelaskan rancangan dan perilaku implementasi proyek. Hasil pengujian akhir harus disesuaikan dengan pengujian yang benar-benar dijalankan pada lingkungan lokal.
