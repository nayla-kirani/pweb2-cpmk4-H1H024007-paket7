# Bukti Pengujian Postman — Bank Sampah Digital

Folder ini berisi 9 tangkapan layar asli Postman dari pengujian lokal pada 16 Desember 2026.

| File | Skenario | Hasil yang terlihat |
|---|---|---|
| `01-waste-types-get-detail.webp` | GET /api/v1/waste-types/12 — 200 OK | Screenshot asli tersedia |
| `02-waste-types-delete.webp` | DELETE /api/v1/waste-types/12 — 204 No Content | Screenshot asli tersedia |
| `03-withdrawals-get-list.webp` | GET /api/v1/withdrawals — 200 OK | Screenshot asli tersedia |
| `04-withdrawals-post-insufficient-balance.webp` | POST /api/v1/withdrawals — 422 Unprocessable Entity (saldo tidak mencukupi) | Screenshot asli tersedia |
| `05-withdrawals-get-list-result.webp` | GET /api/v1/withdrawals — 200 OK | Screenshot asli tersedia |
| `06-customers-get-mutations-before-send.webp` | GET /api/v1/customers/{{customerId}}/mutations — request setup, belum dikirim; bukan bukti hasil | Screenshot asli tersedia |
| `07-customers-get-mutations-result.webp` | GET /api/v1/customers/2/mutations — 200 OK | Screenshot asli tersedia |
| `08-deposits-post-create.webp` | POST /api/v1/deposits — 201 Created | Screenshot asli tersedia |
| `09-customers-get-mutations-ledger.webp` | GET /api/v1/customers/2/mutations — 200 OK; menampilkan deposit dan withdrawal | Screenshot asli tersedia |

## Catatan verifikasi

- File `06-customers-get-mutations-before-send.webp` hanya memperlihatkan request yang belum dikirim (belum ada response). Jangan dihitung sebagai bukti pengujian berhasil.
- Screenshot lainnya memperlihatkan response/status sesuai keterangan pada nama file dan tabel.
- Token autentikasi tidak dimasukkan ke dokumentasi.
- Endpoint `localhost` membuktikan pengujian di lingkungan lokal, bukan deployment publik.
