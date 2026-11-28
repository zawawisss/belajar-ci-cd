# Materi Golang — Backend (untuk pekerjaan)

Terakhir diperbarui: 14 Nov 2026
Posisi terakhir: 17 Nov 2026 — `gin/` memakai fx + zap + middleware token + RabbitMQ (publish, consume, ack/nack, DLQ, shutdown).
Berikutnya: OpenTelemetry (trace id di log), lalu Redis lock.
Cara belajar yang berlaku: **kode utuh di chat → user mengetik → ubah satu baris → tebak → jelaskan**. Rincian: [metode-belajar.md](metode-belajar.md).
Kurikulum backend Go yang dipakai bersama catatan ini: lihat [kurikulum-go-backend.md](kurikulum-go-backend.md).

## A. Sudah dilewati (tercatat)

1. Dasar bahasa dan proyek awal (folder `awal`).
2. Goroutine — selesai.
3. Channel — selesai.
4. Select + timeout + ticker (tangga 5, berkas `07/07.go`) — selesai 7 Nov 2026. Pola: goroutine mengirim sesudah jeda, main memilih antara channel pesan dan batas waktu.
5. Proyek arsip (Gin + MySQL, port 8089) — langkah 1–9 selesai. Lima rute CRUD terdaftar: GetDokumen, GetAll, CreateDocument, UpdateDocument, DeleteDocument. Validasi request terbukti jalan (POST tanpa ID dibalas 400).
6. Context dan pembatalan (tangga 6) — selesai 14 Nov 2026. Berkas `06/context.go`: `cariDokumen` (cepat 100 ms / lambat 2 dtk, menghormati `ctx.Done()`), `GET /document/{id}` (200; 504 saat timeout 1 dtk), `GET /batal` (200, `context.Canceled`).
7. Error handling (tangga 8) — selesai 14 Nov 2026. Berkas `08/08.go`: sentinel `ErrTidakDitemukan`, pembungkusan `%w` dua lapis (`ambilDokumen` → `layananAmbil`), `errors.Is` memetakan error ke 404/500 di handler. Uji: `/document/ada` → 200, `/document/lain` → 404. `errors.As` + tipe kustom ditunda.
8. Praktik Gin + MySQL — 15 Nov 2026, folder `gin/`. Response envelope `{code,message,data,error}`, endpoint POST (`/document`, `/document/detail`), interface `DocumentRepository` + `mysqlRepository` (`database/sql`, bukan ORM), `Semua`/`cariID`/`Simpan`, `sql.ErrNoRows` → 404, validator `binding:"required"` → 400, DSN dari `.env` (`MYSQL_URL`). Duplikat 1062 sengaja dibiarkan 500 (keputusan sadar).
9. Transaksi — 15 Nov 2026, folder `gin/`, `simpanDenganLog`: `BeginTx` → insert `dokumen` → insert `log_dokumen` → `Commit`, dengan `defer tx.Rollback()`. Uji id `901` berhasil dua tabel terisi; uji id `902` dengan `aksi` kelewat panjang (error 1406) dibalas 500 dan **nol baris** di kedua tabel — bukti all-or-nothing.
10. Pagination — 15 Nov 2026, `GET /document?page=&take=`: `strconv.Atoi` + `DefaultQuery` (page default 1, take default 10, take maksimal 100 → 400 kalau salah), repository `Semua(page, take)` memakai `limit ? offset ?` dengan `offset = (page-1)*take`. Uji: `take=1` → 1 baris, `page=2&take=2` → baris ketiga saja (data hanya 3 baris), `take=abc` → 400.
11. Testing handler tanpa DB — 15 Nov 2026, `gin/service_test.go`: `repo` diubah menjadi tipe interface `DocumentRepository` supaya bisa diisi `fakeRepository`; `httptest.NewRecorder` + `gin.New()` + `r.ServeHTTP`; tes 200, 400 (`take=abc`), dan 404 (`ErrTidakDitemukan` → `errors.Is`). Pelajaran: tes yang tidak pernah bisa gagal tidak membuktikan apa-apa (diuji dengan sengaja mengganti 200 → 201 sampai FAIL).
12. Middleware — 15 Nov 2026, `gin/middleware.go`: `writeTime` (ukur `time.Since` sesudah `c.Next()`, jadi status akhir sudah diketahui), `requestID` (`c.GetHeader` → kalau kosong buat dari `UnixNano` base36, simpan ke `c.Set`, kembalikan lewat header respons), `mustToken` (token dari env `TOKEN_MIDDLEWARE`, `c.Abort()` + `sendError` 401). Urutan `r.Use(requestID(), writeTime())` penting: pembuat id harus jalan lebih dulu. Bukti `c.Abort()` perlu: tanpa itu `return` hanya keluar dari middleware, Gin lanjut ke handler sehingga body jadi dua JSON bertumpuk. Dikunci dengan tes 401 yang memeriksa body persis + `t.Setenv("TOKEN_MIDDLEWARE", "rahasia")`. Temuan penting: env token kosong membuat `"" != ""` lolos, jadi ditambah `token == ""` sebagai penolakan.
13. fx (dependency injection) — 15 Nov 2026, `gin/app.go`: constructor `newLogger`, `newRepository`, `newHandler`, `newRouter`, `newServer`; `handler` menyimpan `repo` sebagai field (variabel global `repo` dihapus); `main` hanya `godotenv.Load` + `fx.New(fx.Provide(...), fx.Invoke(func(*http.Server){}))`. `newServer` memakai `fx.Lifecycle`: `OnStart` menjalankan `ListenAndServe` di goroutine, `OnStop` memanggil `srv.Shutdown`. Uji: tiga endpoint tetap 200, Ctrl+C mencetak `HOOK OnStop ... ran successfully` (graceful shutdown).

14. RabbitMQ — 17 Nov 2026, folder `gin/`. Berkas `rabbit.go`: `newRabbitConn` (`amqp.Dial` dari env `RMQ_URL`, `OnStop` menutup koneksi), `newRabbitChannel` (`QueueDeclare` durable untuk `dokumen.created.dlq` lalu `dokumen.created` dengan `x-dead-letter-exchange` + `x-dead-letter-routing-key`). `service.go`: sesudah `simpanDenganLog` commit, `json.Marshal` lalu `PublishWithContext(context.Background(), "", "dokumen.created", ...)` dengan `DeliveryMode: Persistent` (bukan `c.Request.Context()` supaya publish tidak batal saat client putus). `consumer.go`: `newConsumer` didaftarkan lewat `fx.Invoke` (bukan `fx.Provide` — provider wajib mengembalikan satu tipe non-error), `ch.Consume(..., autoAck=false)`, loop `for m := range msgs` di goroutine, `Ack` bila `prosesEvent` sukses, `Nack(false,false)` bila gagal. Bukti: `publish=2 ack=2 ready=0`; pesan rusak (`{"judul":"tanpa id"}`) pindah ke `dokumen.created.dlq` dengan header `x-death.reason = rejected`. Catatan penting: queue yang sudah ada dengan argumen berbeda menolak `QueueDeclare` (`406 PRECONDITION_FAILED`) dan harus dihapus dulu; menghapus queue saat consumer hidup membuat consumer batal dan queue tidak dibuat ulang sampai app restart.

## B. Sedang berjalan

(tidak ada — RabbitMQ sudah tercatat di bagian A nomor 14)

## C. Berikutnya — inti backend Go untuk pekerjaan

9. Struct dan JSON: marshal/unmarshal, tag `json`, membedakan field wajib dan opsional, validasi format input. Kriteria paham: request body yang salah format selalu berhenti sebagai 400, bukan 500.
10. database/sql lanjutan: prepared statement, transaksi (mulai–commit–rollback), `sql.ErrNoRows` menjadi 404, pagination dengan LIMIT/OFFSET. Kriteria paham: operasi multi-tabel yang gagal di tengah tidak meninggalkan data setengah jadi.
11. Middleware Gin: logging, recovery dari panic, autentikasi; urutan eksekusi middleware. Kriteria paham: bisa menelusuri urutan sebuah request dari masuk sampai respons. Catatan: kerangka middleware auth + request ID (stdlib) sudah ditulis di `11/11middleware.go`, belum dirangkai/diuji.
12. Autentikasi dan otorisasi: hash kata sandi, token JWT (klaim, kedaluwarsa, verifikasi di middleware), beda 401 dan 403. Kriteria paham: endpoint privat menolak request tanpa token yang sah sebelum menyentuh logika bisnis.
13. Pola konkurensi untuk kerja nyata: worker pool, `errgroup`, `Mutex`/`RWMutex`, menjalankan test dengan `-race`, goroutine yang tidak bocor karena selalu punya jalan keluar lewat context. Kriteria paham: bisa menjelaskan kapan memakai channel dan kapan memakai mutex.
14. RabbitMQ tuntas: publish/consume, ack/nack, percobaan ulang dan dead-letter, pola antrean tugas latar. Kriteria paham: pesan yang gagal diproses tidak hilang dan tidak mengunci antrean.
15. Testing: unit test table-driven, `httptest` untuk handler, memisahkan logika dari database asli supaya bisa diuji. Kriteria paham: handler utama punya test yang jalan tanpa server dan tanpa MySQL.
16. Logging dan konfigurasi: log terstruktur (level, konteks request), konfigurasi dari environment, pemisahan konfigurasi antar lingkungan. Kriteria paham: tidak ada kredensial tertulis di kode.
17. Ketahanan server: timeout baca/tulis, graceful shutdown saat sinyal berhenti, batas ukuran body. Kriteria paham: server berhenti tanpa memutus request yang sedang berjalan.
18. Build dan rilis: `go build`, `go vet`, pemeriksaan statis dasar, menjalankan hasil build sebagai service. Kriteria paham: satu perintah menghasilkan biner yang siap dijalankan di mesin lain.

## D. Sisa pekerjaan proyek arsip

- Uji end-to-end kelima rute secara penuh (belum terkonfirmasi).
- Pastikan respons 404 untuk ID yang tidak ada.
