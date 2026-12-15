# PRD: Monorepo CLI Generator (`monoforge` CLI)

> Keputusan desain yang mengikat (Q1–Q36) ada di `plan.md`. Nama binary: **`monoforge`**, module Go: `github.com/rizkyalviandra/monoforge`, command: `monoforge new [name] [flags]`.

## 1. Ringkasan Eksekutif & Tujuan Produk

Produk ini adalah **CLI Generator lintas platform (Linux, macOS, Windows)** berbasis **Go** yang menghasilkan struktur proyek monorepo secara otomatis berdasarkan pilihan stack pengguna untuk **1 slot Mobile**, **1 slot API**, dan **1 slot Web**, lengkap dengan folder bersama (`packages/contracts`) dan orkestrasi infrastruktur lokal (`infra/`).

Berbeda dengan template statis yang membundel semua kemungkinan stack sekaligus atau scaffolder khusus satu bahasa, CLI ini berfokus pada **arsitektur slot yang konsisten dan mudah diganti**—sehingga pengguna bisa memulai proyek baru dengan cepat menggunakan kombinasi stack yang dipilih saat inisialisasi, tanpa menyisakan _boilerplate_ atau _dependency_ dari framework yang tidak dipakai.

---

## 2. Masalah & Latar Belakang

- **Boilerplate berulang antar proyek:** Setiap memulai proyek baru dengan kombinasi stack berbeda (misalnya Flutter + Go + SvelteKit, atau React Native + Rails + React), menyusun ulang struktur folder, task runner, dan konfigurasi environment memakan waktu dan rawan inkonsistensi.
- **Template statis terlalu gemuk atau terlalu kaku:** Menyimpan semua stack dalam satu repo membuat repo kotor oleh file yang tidak terpakai, sedangkan membuat satu repo per kombinasi membuat pemeliharaan menjadi berlipat.
- **Keterbatasan tool berbasis satu ekosistem:** Tool khusus JS/TS sering kali tidak menangani ekosistem non-JS (seperti Go, Rust, Ruby on Rails, atau Flutter/Dart) secara seragam dalam satu alur kerja root.

---

## 3. Target Pengguna & Persona

1. **Solo Engineer / Indie Builder:** Membutuhkan _scaffolding_ cepat yang terstruktur rapi untuk proyek personal, produk komersial, atau aplikasi klien dengan pola 1 slot per layer.
2. **Fullstack / Polyglot Developer:** Sering berpindah antar ekosistem (Go, Rails, Rust, .NET, TypeScript, React, Vue, Svelte, Flutter, React Native) dan ingin menjaga konvensi folder serta perintah di root tetap seragam.
3. **Tim Engineering / Kreator Template:** Ingin mendistribusikan standar struktur monorepo yang konsisten kepada anggota tim atau komunitas lewat satu binary lintas OS.

---

## 4. Cakupan Fungsional (Scope)

### 4.1 Pilihan Slot Monorepo (1 Aktif per Layer)

Setiap proyek hasil generasi menyediakan satu slot aktif per layer:

- **Slot Mobile (`apps/mobile`):** `flutter` | `react-native` (Expo) | `none`
- **Slot API (`apps/api`):** `go` (chi) | `rails` (`--api`) | `rust` (Axum) | `ts` (NestJS) | `dotnet` (ASP.NET Core) | `none`
- **Slot Web (`apps/web`):** `react` | `next` | `vue` | `nuxt` | `svelte` | `sveltekit` | `none`

Minimal satu slot harus aktif (semua `none` ditolak). Total kombinasi valid: 3 × 6 × 7 − 1 = **125**.

### 4.2 Komponen Dasar yang Di-generate

- **Root & Task Orchestrator:** Konfigurasi workspace & task seragam (`dev`, `test`, `lint`, `build`) di root dan tiap slot aktif berbasis **Taskfile** (root `Taskfile.yml` meng-include Taskfile tiap slot aktif; JS memakai **pnpm** workspace).
- **Shared Contracts (`packages/contracts`):** Wadah definisi kontrak API (seperti OpenAPI/schema) serta skrip/task generasi SDK atau tipe untuk konsumen web/mobile.
- **Infrastruktur Lokal (`infra/docker-compose.yml`):** Definisi layanan pendukung lokal (seperti database dan cache) yang terpisah dari kode aplikasi.
- **Infrastruktur Cloud (`infra/terraform/`, opt-in):** Konfigurasi Terraform untuk padanan _managed_ dari layanan lokal (Postgres + Redis) pada satu cloud pilihan via `--cloud`:
  - `aws`: RDS PostgreSQL + ElastiCache for Valkey
  - `azure`: PostgreSQL flexible server + Azure Managed Redis (VNet privat)
  - `digitalocean`: Managed PostgreSQL + Managed Valkey
  - `gcp`: Cloud SQL for PostgreSQL + Memorystore for Valkey (VPC privat)
  - `none` (default): tidak ada Terraform

  Cakupannya hanya data layer (database + cache), bukan compute untuk aplikasi. State default lokal (contoh backend remote disertakan sebagai komentar), password dibuat lewat `random_password` dengan output `sensitive`, tanpa secret yang di-hardcode. `--cloud` tidak boleh digabung dengan `--no-infra`. Provider lain bisa ditambah dengan pola folder yang sama.

### 4.3 Mode Eksekusi CLI & Lintas OS

- **Interactive Mode (TUI / Prompt):** Memandu pengguna memilih nama proyek, lokasi output, serta slot `mobile`, `api`, dan `web` secara visual.
- **Non-Interactive Mode (Flags):** Mendukung otomatisasi via flag/argumen (`--name`, `--dir`, `--mobile`, `--api`, `--web`, `--module`, `--git`, `--no-infra`, `--cloud`, `--force`, `--yes`) untuk skrip atau CI.
- **Kompatibilitas Lintas OS:** Berjalan andal sebagai _single binary_ pada **Linux**, **macOS**, dan **Windows**, dengan penanganan _path_ (`path/filepath`), izin file, dan validasi nama direktori yang aman di tiap OS.
- **Post-Generation Hooks (Opsional):** Inisialisasi Git (`git init`) dan ringkasan langkah lanjutan setelah proyek selesai dibuat.

### 4.4 Di Luar Cakupan (Out of Scope — v1)

- Menjalankan banyak aplikasi sekaligus dalam satu slot yang sama (misalnya React dan Vue bersamaan di `apps/web`).
- Provisioning compute untuk aplikasi (VPS, Kubernetes, container service, serverless) dan menjalankan `terraform apply` dari CLI. Terraform yang di-generate terbatas pada database + cache (lihat 4.2) dan dijalankan sendiri oleh pengguna.
- Manajemen secret produksi.
- Menjadi package manager pengganti `go mod`, `bun`/`pnpm`/`npm`, `bundler`, `cargo`, atau `pub`.

---

## 5. Arsitektur Teknis & Prinsip Desain

- **Bahasa & Distribusi:** Go, dikompilasi menjadi _single binary_ lintas arsitektur (`darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64`, `windows/amd64`).
- **Struktur Kode CLI (Clean Architecture):**
- `cmd/`: Entry point CLI dan definisi subcommand.
- `internal/domain/`: Model konfigurasi (`Config`), enum slot, dan aturan validasi.
- `internal/generator/`: Orkestrasi pemilihan template, _rendering_ placeholder (`text/template`), dan penulisan file.
- `internal/fsutil/`: Abstraksi operasi filesystem lintas OS dan pengecekan konflik direktori.
- `internal/cli/`: Layer interaksi terminal (flag parser & TUI/prompt).

- **Pemisahan Engine & Template:** Isi blueprint aplikasi disimpan terpisah di direktori `templates/` (di-embed via `embed.FS` atau dimuat dari sumber template) agar penambahan opsi slot baru tidak merombak logika inti generator.
- **Kualitas & Pengujian:** Mengikuti standar **Clean Architecture**, **TDD** dengan target cakupan minimal **95%** pada package `internal/`, _table-driven tests_, dan isolasi filesystem menggunakan `t.TempDir()`.

---

## 6. Alur Pengguna Utama (User Flow)

1. Pengguna menjalankan perintah CLI di terminal pada direktori kerja tujuan.
2. Pengguna memilih opsi lewat prompt interaktif atau menyertakan flag stack (`mobile`, `api`, `web`) dan nama proyek.
3. CLI memvalidasi nama proyek, ketersediaan direktori tujuan, serta kombinasi slot yang dipilih.
4. Generator menyusun struktur root, `packages/contracts`, `infra/` (jika diaktifkan, termasuk `infra/terraform/` bila `--cloud` dipilih), dan slot `apps/api`, `apps/web`, serta `apps/mobile` sesuai pilihan.
5. Generator me-render variabel template dan menjalankan _post-gen hook_ opsional.
6. CLI menampilkan ringkasan struktur yang terbentuk serta perintah awal untuk menjalankan proyek.

---

## 7. Kebutuhan Non-Fungsional & Kriteria Sukses

- **Kecepatan:** Proses generasi struktur dan _rendering_ file selesai dalam hitungan detik (di bawah 2–3 detik untuk generasi file lokal).
- **Keandalan & Keamanan File:** Tidak menimpa folder/file yang sudah ada secara diam-diam tanpa konfirmasi atau flag eksplisit; tidak menyisakan file parsial jika terjadi error di tengah proses.
- **Konsistensi Output:** Tidak ada placeholder template yang tertinggal (`{{...}}`) pada file hasil generate, dan setiap slot aktif memiliki definisi task standar yang konsisten.
- **Kriteria Sukses v1:**
- Binary berhasil di-build dan diuji di Linux, macOS, dan Windows.
- Seluruh kombinasi slot valid dapat di-generate tanpa error.
- Package inti `internal/` lulus `go test ./...`, `go vet ./...`, dan `golangci-lint run` dengan cakupan pengujian memenuhi target.

---

## 8. Tahapan Rilis (Milestone)

1. **Milestone 1 — Core Domain & Engine:** Menetapkan struct `Config`, validasi slot, utilitas filesystem lintas OS, dan _renderer_ template berbasis TDD.
2. **Milestone 2 — Baseline Templates:** Menyiapkan template `base`, `contracts`, `infra`, serta minimal satu opsi tiap slot (`api`, `web`, `mobile`) dengan task standar yang seragam.
3. **Milestone 3 — CLI & Interactive Prompt:** Menghubungkan flag CLI, prompt/TUI interaktif, _post-gen hooks_, dan pesan error yang informatif.
4. **Milestone 4 — Multi-OS Build & Release:** Mengonfigurasi _cross-compilation_ otomatis, _smoke test_ lintas OS, dan alur rilis binary.
5. **Milestone 5 — Terraform (`--cloud`):** Tipe `Cloud` di domain, template `templates/terraform/<cloud>` untuk `aws`, `azure`, `digitalocean` dan `gcp` (output ke `infra/terraform/`), flag + prompt TUI, task `infra:plan`/`infra:apply`, serta `terraform fmt -check` + `terraform validate` di CI (tanpa kredensial, tanpa `apply`).
