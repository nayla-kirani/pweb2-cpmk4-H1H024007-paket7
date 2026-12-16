# Hasil Pengujian API

Dokumentasi ini merangkum bukti pengujian manual REST API Bank Sampah Digital menggunakan Postman.

## Bukti yang dilampirkan

Berkas [postman-test-evidence.webp](./screenshots/postman-test-evidence.webp) berisi tangkapan layar asli dari pengujian yang dilakukan pada lingkungan lokal.

| Fitur / skenario | Hasil yang terlihat |
|---|---|
| Detail jenis sampah (GET) | 200 OK |
| Hapus jenis sampah (DELETE) | 204 No Content |
| Tambah transaksi deposit (POST) | 201 Created |
| Daftar transaksi deposit (GET) | 200 OK |
| Daftar transaksi withdrawal (GET) | 200 OK |
| Tambah withdrawal melebihi saldo | 422 Unprocessable Entity; transaksi ditolak |
| Riwayat mutasi nasabah (GET) | 200 OK |

## Catatan

- Bukti ini berasal dari screenshot pengujian Postman pada 16 Desember 2026.
- Skenario penarikan melebihi saldo harus mengembalikan HTTP 422 Unprocessable Entity dan transaksi tidak boleh tersimpan.
- Pengujian lanjutan setelah revisi perlu dijalankan kembali secara lokal untuk memastikan respons terbaru.
- Tangkapan layar komposit dipakai untuk memudahkan peninjauan; screenshot aslinya tetap tersimpan pada percakapan.
- Token autentikasi tidak dicantumkan dalam dokumentasi ini. Gunakan token lokal melalui environment Postman saat menguji endpoint yang memerlukan autentikasi.
- Pengujian pada alamat `localhost` hanya membuktikan hasil pada lingkungan pengembangan lokal, bukan bahwa API telah di-deploy ke server publik.
