# Belajar CI/CD di repo ini

Ringkasan: pipeline = **gate sebelum merge** (CI) + **promosi artifact** (CD).
Build sekali, deploy berkali-kali.

## File yang sudah disiapkan

| File | Fungsi |
|---|---|
| `Makefile` | satu pintu perintah: `make ci` = persis yang dijalankan GitHub Actions |
| `.github/workflows/ci.yml` | format → vet → test -race → build, tiap push/PR |
| `Dockerfile` | multi-stage: build static binary → image kecil non-root |
| `.github/workflows/release.yml` | build & push image ke GHCR, tag = git SHA |
| `.env.example` | daftar env var yang dibutuhkan (jangan commit `.env` asli) |

## Alur yang terjadi setelah push 

```
git push / buka PR
   └─ CI: gofmt check → go vet → go test -race → go build → upload coverage
         └─ gagal? PR tidak bisa di-merge (kalau branch protection aktif)

merge ke main
   └─ Release: docker build → push ghcr.io/<user>/<repo>:<git-sha>
```

## Langkah 1 — push ke GitHub

```bash
git add .
git commit -m "chore: setup CI/CD dasar"
gh repo create golang --private --source=. --push   # atau buat repo manual lalu:
# git remote add origin git@github.com:<user>/golang.git
# git push -u origin main
```

## Langkah 2 — aktifkan branch protection (wajib untuk CI yang "bergigi")

GitHub → Settings → Branches → Add rule untuk `main`:
- [x] Require a pull request before merging
- [x] Require status checks to pass → pilih job **Lint & Test**
- [x] Require branches to be up to date before merging

Sekarang coba buat PR dengan sengaja merusak test → merge terblokir.

## Langkah 3 — cek image

Setelah `Release` hijau: GitHub → Packages → image tampil.
Pull & jalankan:

```bash
docker pull ghcr.io/<user>/golang:latest
docker run --rm -p 8080:8080 \
  -e MYSQL_URL='user:pass@tcp(host:3306)/db' \
  -e RMQ_URL='amqp://guest:guest@host:5672/' \
  -e TOKEN_MIDDLEWARE='rahasia' \
  ghcr.io/<user>/golang:latest
```

## Latihan (urut, tiap latihan = 1 PR)

1. **Bikin CI merah**: ubah satu test jadi gagal, lihat PR terblokir, lalu perbaiki.
2. **Gofmt gate**: tulis kode tidak rapi, `make fmt-check` harus gagal.
3. **Cache**: tambah `go test` kedua, lihat waktu run turun karena cache setup-go.
4. **Matrix**: test dengan 2 versi Go (mis. `go: ['1.26', '1.27']`).
5. **Tag release**: `git tag v0.1.0 && git push --tags` → image dapat tag `0.1.0`.
6. **Secrets**: pindahkan kredensial DB ke GitHub Secrets, pakai `${{ secrets.X }}`.
7. **Integration test**: tambah `services: mysql` di job test, jalankan test DB nyata.
8. **Deploy staging**: job baru yang SSH ke VPS, jalankan image dengan SHA terbaru.

## Yang sengaja belum dibuat

- **Deploy (CD penuh)** — butuh target (VPS/Fly/K8s), itu tahap berikutnya.
- **Approval prod** — pakai `environment: production` + required reviewers.
- **Scan keamanan** — tambah `trivy` / `govulncheck` sebagai job baru.

## Perintah lokal

```bash
make help       # daftar perintah
make ci         # semua gate CI
make cover      # coverage.html
make docker     # build image lokal (butuh docker)
```
