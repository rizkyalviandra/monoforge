# AGENTS.md — Monorepo CLI Generator (Go)

## 1. Arsitektur & Prinsip Utama

- **Clean Architecture & Feature/Domain-Based:** Pisahkan domain/kontrak (`internal/domain`), logika generasi & rendering (`internal/generator`), utilitas filesystem lintas OS (`internal/fsutil`), dan antarmuka CLI/TUI (`internal/cli`).
- **Pemisahan Engine & Template:** Kode Go tidak boleh men-hardcode isi file template aplikasi (`go.mod`, `package.json`, `pubspec.yaml`, `Gemfile`, `Cargo.toml`). Seluruh template berada di bawah `templates/` dan di-embed/dibaca lewat abstraksi filesystem.
- **Konsep 1 Slot per Layer:** Setiap hasil generasi monorepo menargetkan satu slot aktif per layer (`apps/api`, `apps/web`, `apps/mobile`) ditambah `packages/contracts` dan `infra`.

## 2. Aturan Lintas OS (Linux, macOS, Windows)

- Selalu gunakan `path/filepath` untuk operasi path sistem file lokal; gunakan `/` hanya untuk path virtual di dalam template/FS embed (`io/fs`).
- Jangan bergantung pada shell Unix (`sh`, `bash`, `chmod +x` mentah) untuk manipulasi file dasar; gunakan API Go standar (`os`, `io/fs`). Jika butuh eksekusi command eksternal, tangani error dan perbedaan binary/ekstensi antar OS dengan eksplisit.
- Hindari karakter ilegal pada nama folder/file lintas OS (`< > : " / \ | ? *`).

## 3. TDD & Kualitas Kode

- Terapkan **Test-Driven Development (TDD)** dengan target cakupan minimal **95%** pada package `internal/` (khususnya `domain`, `generator`, dan `fsutil`).
- Gunakan **table-driven tests** dan selalu gunakan `t.TempDir()` untuk pengujian filesystem; dilarang menyisakan artefak generasi di direktori kerja repo.
- Jalankan `go test ./...`, `go vet ./...`, dan `golangci-lint run` sebelum menyatakan tugas selesai.

## 4. Batasan Scope Antar Sub-Agent

- `cli-architect`: Mengelola kontrak domain, skema konfigurasi, dan dokumentasi arsitektur di `docs/` serta `internal/domain/`.
- `cli-core-dev`: Mengelola `cmd/`, `internal/cli/`, `internal/generator/`, dan `internal/fsutil/`; tidak mengubah blueprint stack di `templates/` kecuali menyesuaikan placeholder kontrak.
- `template-curator`: Mengelola `templates/` (`base`, `api/*`, `web/*`, `mobile/*`, `contracts/*`); tidak mengubah logika inti CLI di `cmd/` atau `internal/generator/`.
- `cross-platform-qa`: Mengelola `**/*_test.go` dan `testdata/`; memastikan seluruh kombinasi slot dan skenario lintas OS teruji.
- `release-devops`: Mengelola `.goreleaser.yml`, konfigurasi CI/CD, dan skrip distribusi/smoke-test binary.
