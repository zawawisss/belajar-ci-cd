# Metode Belajar (disepakati 14 Nov 2026)

Berlaku untuk semua sesi. Jangan diganti tanpa permintaan eksplisit.

1. **Materi selalu kode utuh di chat** yang sudah pasti jalan. Bukan spec, bukan potongan.
2. **User yang mengetik** di folder sendiri (`gin/`, `gin2/`, dst). Asisten tidak pernah
   membuat atau mengubah berkas latihan user.
3. **Satu pesan = satu tugas kecil**: jalankan kode → ubah **satu** baris → tebak akibatnya
   → jalankan → jelaskan 2 kalimat.
4. **Penjelasan maksimal 5 baris**, hanya tentang baris yang sedang diubah. Tanpa teori tambahan.
5. Kalau error: user kirim pesan error + nomor baris. Asisten menunjuk baris yang salah,
   bukan menulis ulang seluruh berkas.
6. **Stack selalu Gin** (sesuai `kurikulum-go-backend.md`). `net/http` polos tidak dipakai lagi.
7. **Blok per blok, bukan satu berkas penuh.** Berkas baru atau berkas yang berubah dikirim
   sepotong (kira-kira 5–15 baris), user mengetik potongan itu, kirim hasil, baru potongan
   berikutnya beserta penjelasannya. Jangan pernah menyuruh menulis ulang satu berkas utuh.
8. Kalau sebuah perubahan butuh beberapa berkas, tetap satu berkas per pesan, dan beri tahu
   lebih dulu bahwa build akan merah sampai berkas berikutnya selesai.

## Aturan pendukung

- Rahasia: materi tidak menyebut nama perusahaan, nama proyek internal, atau alamat server.
- Satu langkah per pesan; tidak ada checklist panjang.
- Folder latihan lama (`06/`, `08/`, `09/`, `11/`) tidak disentuh.
- `gin-dasar/main.go` = kode referensi asisten; `gin/main.go` = hasil ketikan user.
