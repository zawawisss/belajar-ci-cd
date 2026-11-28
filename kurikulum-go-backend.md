# Kurikulum Go Backend (Layanan Berlapis)

Disusun 14 Nov 2026. Materi ini sengaja umum: tidak memuat nama perusahaan, nama proyek,
alamat server, atau isi kode internal. Semua rujukan di bawah bersifat publik.

## Stack yang menjadi target

Layanan backend Go berarsitektur berlapis umumnya memakai kombinasi ini:

- HTTP: **Gin** + `go-playground/validator`.
- Data: **`database/sql`** dengan driver MySQL (query mentah, bukan ORM).
- Perakitan komponen: **`go.uber.org/fx`** (dependency injection).
- Logging: **`go.uber.org/zap`**.
- Observability: **OpenTelemetry** (trace, metric, propagasi).
- Pesan asinkron: **RabbitMQ** (`amqp091-go`).
- Cache dan lock: **Redis** (`go-redis`, `redsync`).
- Testing: **`testify`**, `sqlmock`, `miniredis`, `httptest`.

Yang **tidak** masuk kurikulum ini: ServeMux manual (`net/http` polos), GORM/sqlx,
JWT (dikerjakan service lain), gRPC.

## Level 0 — Fondasi (prasyarat)

struct, method, interface, pointer, error, goroutine/channel/select/context, JSON.
Kalau salah satu masih ragu, ulangi dulu bagian itu.

## Level 1 — HTTP dengan Gin

- Engine, route group, path param, query param.
- `ShouldBindJSON` + tag `binding:"required"`.
- Validasi dan pemetaan error validasi → 400.
- Response helper dengan format tetap (code, message, data).
- Middleware: CORS, request logger, recover, body limit, timeout.

Bisa: menulis handler CRUD dengan status konsisten (200/201/400/404/500).

Rujukan publik: [Gin docs](https://gin-gonic.com/docs/),
[validator](https://pkg.go.dev/github.com/go-playground/validator/v10).

## Level 2 — Arsitektur berlapis

`dto → transport (handler) → service → repository → entity`, komunikasi lewat interface.
Mock di lapisan repository/service supaya bisa diuji tanpa DB.

Bisa: memisahkan handler dari SQL; mengganti repository dengan mock; menambah method tanpa
mengubah lapisan lain.

## Level 3 — database/sql dan transaksi

- DSN MySQL, `parseTime`, timeout baca/tulis.
- Connection pool: `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`.
- `QueryRow` + `sql.ErrNoRows` → 404.
- `BeginTx` / `Commit` / `Rollback`; helper rollback-or-commit.
- Membedakan koneksi tulis dan koneksi baca.
- Migrasi SQL berversi.

Bisa: menulis ke dua tabel dalam satu transaksi, rollback saat gagal di tengah, dan
menguji jalur itu dengan `sqlmock`.

Rujukan publik: [database/sql](https://pkg.go.dev/database/sql),
[sqlmock](https://pkg.go.dev/github.com/DATA-DOG/go-sqlmock).

## Level 4 — Error dan response

- Sentinel error per domain + `%w` + `errors.Is` / `errors.As`.
- Wrapper pesan untuk user yang tetap mempertahankan rantai error.
- Pemetaan error → status HTTP di batas handler.
- Error dari service lain: bedakan error klien (4xx) dari kegagalan upstream (502).

Bisa: satu error domain berakhir sebagai status yang benar tanpa kehilangan konteks.

Rujukan publik: [errors](https://pkg.go.dev/errors),
[Go blog: Working with Errors](https://go.dev/blog/go1.13-errors).

## Level 5 — Dependency injection dengan fx

- `fx.Provide`, `fx.Invoke`, `fx.Module`.
- Lifecycle `OnStart`/`OnStop` (koneksi DB, consumer RabbitMQ).
- Urutan konstruksi dan kenapa graph harus valid sebelum start.

Bisa: menambah repository/service/handler baru hanya dengan mengubah modul fx.

Rujukan publik: [uber-go/fx](https://pkg.go.dev/go.uber.org/fx).

## Level 6 — Logging dan observability

- zap: field terstruktur, level, korelasi `trace_id`.
- OpenTelemetry: tracer, span, attribute, propagasi (`otelgin`, `otelsql`, header pesan).
- Metrics + exporter Prometheus.
- Membaca trace untuk melacak satu request antar-service.

Bisa: menambah span di service/repository dan menemukan request yang sama di log & trace.

Rujukan publik: [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/),
[zap](https://pkg.go.dev/go.uber.org/zap).

## Level 7 — RabbitMQ

- Exchange, queue, binding, routing key.
- Publish persistent + propagasi trace di header.
- Consume: prefetch, **ack manual**, **nack tanpa requeue → dead-letter**.
- Retry exchange + TTL, batas redelivery.
- Idempotensi consumer (pesan bisa datang dua kali).

Bisa: consumer yang gagal diproses tidak hilang, tidak mengunci antrean, dan berhenti
setelah batas percobaan.

Rujukan publik: [amqp091-go](https://pkg.go.dev/github.com/rabbitmq/amqp091-go),
[tutorial RabbitMQ](https://www.rabbitmq.com/tutorials).

## Level 8 — Redis dan lock

- `go-redis`: get/set, TTL, cache-aside.
- Distributed lock `redsync`.
- Test dengan `miniredis`.

Bisa: menjelaskan kapan butuh lock, dan membuktikan lock bekerja di test.

Rujukan publik: [go-redis](https://pkg.go.dev/github.com/redis/go-redis/v9),
[redsync](https://pkg.go.dev/github.com/go-redsync/redsync/v4).

## Level 9 — Testing

- `testify` assert/require, table-driven test.
- `httptest` + mode test Gin untuk handler tanpa server.
- `sqlmock` untuk repository tanpa MySQL.
- `miniredis` untuk Redis tanpa server.
- Mock interface.
- `go test -race`.

Bisa: menguji handler, service, dan repository tanpa menyalakan server/DB.

## Level 10 — Ketahanan dan operasi

- Timeout baca/tulis, `ReadHeaderTimeout`, `IdleTimeout`.
- Graceful shutdown dengan context.
- Batas ukuran body, TLS minimum, CORS, HSTS.
- Konfigurasi dari environment, tanpa kredensial di kode.
- Health endpoint, build, jalankan sebagai service.

Bisa: server berhenti tanpa memutus request yang sedang berjalan.

## Level 11 — Konkurensi praktis

- `sync.Mutex` melindungi resource yang dipakai bersama (mis. channel koneksi pesan).
- `sync.RWMutex` untuk state yang banyak dibaca.
- Worker/prefetch pada consumer.
- Context untuk membatalkan pekerjaan.

Bisa: menjelaskan kenapa sebuah field butuh mutex dan apa akibatnya bila dihapus.

## Urutan praktik (satu sesi = satu langkah kecil)

1. Bangun server Gin minimal: satu route, satu handler, satu response helper.
2. Tambah validasi input + pemetaan error ke status.
3. Pisahkan handler → service → repository lewat interface.
4. Ganti repository in-memory menjadi MySQL + test `sqlmock`.
5. Tambah transaksi dua tabel + rollback saat gagal.
6. Daftarkan komponen lewat fx, termasuk lifecycle DB.
7. Tambah log terstruktur + span OpenTelemetry di alur yang sama.
8. Tulis consumer RabbitMQ: ack saat sukses, nack → dead-letter saat gagal, retry berbatas.
9. Tambah Redis lock sederhana + test `miniredis`.
10. Rapikan test suite (`go test -race ./...`), lalu graceful shutdown + config env + build.

## Checklist "mahir" (tanpa melihat contoh)

- [ ] Menambah route Gin + validasi + response standar.
- [ ] Memisahkan logika ke service dan query ke repository lewat interface.
- [ ] Menulis query dengan prepared statement dan menangani `ErrNoRows`.
- [ ] Menulis transaksi dengan rollback yang benar.
- [ ] Memetakan error domain ke status HTTP dan pesan user.
- [ ] Mendaftarkan komponen baru di fx dan menjelaskan lifecycle.
- [ ] Menambah span/trace dan log yang bisa dikorelasikan.
- [ ] Menulis consumer RabbitMQ dengan retry dan dead-letter.
- [ ] Memakai Redis untuk cache/lock.
- [ ] Menulis test handler, service, dan repository tanpa server/DB asli.
- [ ] Menjalankan dan mematikan server dengan graceful shutdown.
