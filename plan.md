# plan.md — monoforge v1

Hasil grilling atas `docs/PRD.md` (2026-12-02). Keputusan di sini **mengikat** dan mengisi celah PRD.
Cara pakai: kerjakan milestone berurutan; tiap task punya pemilik agent sesuai `AGENTS.md`. Centang `[x]` saat selesai.

---

## 📌 TODO user (jangan lupa)
- [x] **Taruh file AI agent untuk proyek hasil generate** ke `docs/ai-files/` dengan struktur ini:
  ```
  docs/ai-files/
  ├── CLAUDE.md
  ├── AGENTS.md
  └── .claude/agents/*.md
  ```
  Status 2026-12-03: **lengkap, dan sudah dipindah ke `templates/base/`** (`AGENTS.md.tmpl`, `CLAUDE.md.tmpl`, `.claude/agents/*.md.tmpl`). Folder `docs/ai-files/` sudah dihapus. `AGENTS.md` (sumber aturan, lintas tool), `CLAUDE.md` (import `@AGENTS.md` + cara kerja Claude Code), dan 8 agent (pm, qa-tdd, ui-ux-designer, frontend, backend, mobile, devsecops, ux-writer). Task "AI agent files" di Milestone 2 **tidak lagi blocked**.

---

## A. Keputusan desain (Q1–Q36)

### Identitas & CLI
| # | Keputusan |
|---|---|
| Q1 | Nama binary: **`monoforge`** |
| Q33 | Module Go: **`github.com/rizkyalviandra/monoforge`** |
| Q30 | Bentuk command: **`monoforge new [name] [flags]`** |
| Q32 | Library CLI: **cobra** |
| Q3 | Library TUI: **charmbracelet/huh** |
| Q31 | Flag parsial: TTY → prompt sisa field; non-TTY atau `--yes` → slot kosong = `none` |
| Q34 | Error UX: error informatif + contoh command valid (mis. `monoforge new app --api go --web react`) |

### Flags
`--name`, `--dir`, `--mobile`, `--api`, `--web`, `--module`, `--git` (opt-in), `--no-infra`, `--cloud` (Q41), `--force`, `--yes`

### Slot (nilai flag flat, 1:1 ke `templates/<layer>/<nama>`)
| Layer | Nilai | Catatan |
|---|---|---|
| mobile | `flutter` \| `react-native` \| `none` | RN = **Expo** (Q20). Flutter = hanya `lib/`, `test/`, `pubspec.yaml`, `analysis_options.yaml`; task `setup` menjalankan `flutter create . --platforms=android,ios` (Q21) |
| api | `go` \| `rails` \| `rust` \| `ts` \| `dotnet` \| `none` | go = **chi** (Q14), rails = **`--api` only** (Q16), rust = **Axum** (Q15), ts = **NestJS** (Q12), dotnet = **ASP.NET Core Minimal APIs, .NET 10 LTS** (Q37) |
| web | `react` \| `next` \| `vue` \| `nuxt` \| `svelte` \| `sveltekit` \| `none` | SPA (Vite) + meta-framework, arsitektur & task seragam (Q11, Q13) |

- **Q4**: semua slot `none` → **ditolak** (minimal 1 slot aktif).
- Total kombinasi valid: 3 × 6 × 7 − 1 = **125**. Total template slot: **13**.

### Komponen yang di-generate
| # | Keputusan |
|---|---|
| Q2 | Orchestrator: **Taskfile** (root `Taskfile.yml` meng-include Taskfile tiap slot aktif; task wajib: `dev`, `test`, `lint`, `build`, + `setup` bila perlu) |
| Q8 | JS package manager: **pnpm** workspace (`node-linker=hoisted` untuk RN) |
| Q5 | `packages/contracts` **selalu** di-generate, juga saat `api=none` |
| Q10 | Contracts = **OpenAPI 3.1** `openapi.yaml`; task gen hanya untuk konsumen aktif: `openapi-typescript` (web/RN/ts), ~~`openapi-generator` dart-dio~~ **`swagger_parser`** (Flutter; diubah 2026-12-03 atas keputusan user: Dart murni tanpa Java, `http_client: dio` + `serializer: plain` tanpa build_runner) |
| Q18 | `infra/docker-compose.yml` = **Postgres + Redis** + `.env.example` di root; dimatikan via `--no-infra` |
| Q19 | `git init` **opt-in** via `--git` (TUI menanyakan); git tidak ada → warning, bukan gagal |
| Q27 | Tidak ada file CI di proyek hasil generate (backlog v2) |
| Q41 | Terraform opt-in (2026-12-15): `--cloud aws \| azure \| digitalocean \| gcp \| none` (default `none`; `gcp` ditambah 2026-12-15: Cloud SQL + Memorystore for Valkey di VPC privat baru, Valkey tanpa password karena hanya mendukung IAM; `azure` ditambah 2026-12-15: PostgreSQL flexible server + Azure Managed Redis di VNet privat, Redis asli karena Azure tidak punya Valkey dan Azure Cache for Redis sedang dipensiunkan) → `infra/terraform/` dari `templates/terraform/<cloud>` (di luar `templates/infra/` supaya provider lain tidak ikut ter-copy). Hanya DB + cache (padanan managed dari compose), tanpa compute. State lokal, `random_password` + output `sensitive`. `--cloud` + `--no-infra` → ditolak. provider lain mengikuti pola folder yang sama |

### Engine & template
| # | Keputusan |
|---|---|
| Q17 | Template **statis, di-embed** (`embed.FS`), tanpa memanggil scaffolder eksternal |
| Q25 | Hanya file **`.tmpl`** yang di-render, dengan delimiter **`[[ ]]`**; suffix `.tmpl` dibuang. File lain di-copy apa adanya. Cek placeholder tersisa = cari `[[` pada hasil render `.tmpl` |
| Q22 | `--name` wajib kebab-case `^[a-z][a-z0-9-]{0,63}$`; template funcs menurunkan `snake_case` (Dart/Rust/Ruby), `PascalCase` (modul Rails), dll |
| Q23 | `--module` untuk go.mod `apps/api`, default `example.com/<name>/apps/api` (diubah 2026-12-03: path tanpa titik membuat gofumpt/goimports gagal di `task lint`) |
| Q24 | Versi dependency di template **pin exact** + **Renovate** di repo monoforge |

### Keamanan file
| # | Keputusan |
|---|---|
| Q6 | Dir tujuan tidak ada/kosong → lanjut; berisi → error, kecuali `--force` (hanya menimpa file yang bentrok, file lain dibiarkan) |
| Q7 | Render ke **staging dir** di parent yang sama → `os.Rename` (atomik) ke tujuan |
| Q9 | `--force` ke dir berisi: render ke staging dulu (error render = tujuan tak tersentuh), lalu pindah per file. Atomik per file, bukan per tree — dokumentasikan trade-off ini |

### QA & rilis
| # | Keputusan |
|---|---|
| Q26 | `go test`: generate **ke-125 kombinasi** ke `t.TempDir()`, cek struktur + tidak ada placeholder. CI matrix terpisah: build/test nyata **per template slot (13 job)** |
| Q28/Q29 | goreleaser → **GitHub Releases** sebagai backend; distribusi via **Homebrew tap** (`rizkyalviandra/homebrew-tap`) + **Scoop bucket** (`rizkyalviandra/scoop-bucket`) |
| Target | `darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64`, `windows/amd64` |

### Standar lint & arsitektur per template (tambahan 2026-12-02)
Semua template wajib memakai lint ketat dan arsitektur sesuai praktik standar industri (Google, Uber, Shopify, Vercel, Meta, Very Good Ventures). Aturannya:
- `task lint` lulus dengan **nol warning** (warning diperlakukan sebagai error) tepat setelah generate.
- Semua konfigurasi lint ada di dalam template (pin exact, mengikuti Q24), bukan bergantung ke config global milik user.
- Struktur awal **feature-based**, dengan batas layer yang jelas, dan langsung berisi 1 contoh fitur (`health`/`example`) sebagai pola yang bisa ditiru.

| Slot | Lint & format | Arsitektur | Test |
|---|---|---|---|
| api/go (chi) | golangci-lint v2 (staticcheck, revive, gosec, errcheck, gocritic, errorlint, ...), gofumpt + goimports | Hexagonal: `cmd/api`, `internal/{domain,service,transport/http,repository}`, `internal/platform/{config,log}`, mengikuti Uber Go Style Guide | `go test -race`, table-driven |
| api/rails (`--api`) | RuboCop + rubocop-rails/-rspec/-performance, Brakeman | Controller tipis, `app/services` (service objects), serializers, mengikuti Shopify-style conventions | RSpec + FactoryBot |
| api/rust (Axum) | `clippy -D warnings` (+pedantic), rustfmt, cargo-deny | `routes/handlers → services → domain → repository`, error dengan `thiserror` | `cargo test` + integration test di `tests/` |
| api/dotnet (ASP.NET Core) | .NET analyzers `AnalysisLevel=latest-recommended`, `TreatWarningsAsErrors`, `Nullable=enable`, `EnforceCodeStyleInBuild`, `dotnet format --verify-no-changes`, `.editorconfig` | Clean Architecture: `src/{Api,Application,Domain,Infrastructure}`, endpoint Minimal API per fitur, EF Core + Npgsql, mengikuti Microsoft eShop reference | xUnit + `WebApplicationFactory` integration test, Testcontainers Postgres |
| api/ts (NestJS) | ESLint flat + typescript-eslint `strictTypeChecked`, Prettier, TS `strict` | Modul per fitur, DTO + class-validator, pemisahan domain/application/infrastructure | Jest + e2e supertest |
| web/react, vue, svelte (Vite) | ESLint flat + typescript-eslint strict + plugin framework (react-hooks, jsx-a11y / eslint-plugin-vue / eslint-plugin-svelte), Prettier | `src/{app,features/<fitur>,shared}` (pola Bulletproof React, diterapkan setara di Vue/Svelte) | Vitest + Testing Library, Playwright |
| web/next, nuxt, sveltekit | Sama seperti baris di atas + config resmi framework (`next/core-web-vitals`, `@nuxt/eslint`, svelte-check) | Routing tipis, logika di `features/` dan `shared/` | Vitest + Playwright |
| mobile/react-native (Expo) | eslint-config-expo + typescript-eslint strict, Prettier | expo-router + `src/{features,shared}` | Jest + RN Testing Library |
| mobile/flutter | very_good_analysis | Feature-first dengan layer `data/domain/presentation` | `flutter test` |
| contracts | Spectral (OpenAPI lint) | `openapi.yaml` + `components/` yang dipecah | — |
| root | EditorConfig, lefthook (pre-commit menjalankan lint slot yang file-nya berubah) | — | — |

| # | Keputusan |
|---|---|
| Q35 | State management Flutter: **bloc** (flutter_bloc + bloc_test) |
| Q36 | Lint/format JS/TS: **ESLint (flat config) + Prettier** di semua template JS/TS |
| Q38 | AI files (2026-12-03): hanya agent untuk slot aktif yang di-generate (`backend`⇐api, `frontend`⇐web, `mobile`⇐mobile, `ui-ux-designer`⇐web atau mobile; `pm`, `ux-writer`, `qa-tdd`, `devsecops` selalu). Daftar Claude skills/plugin difilter per stack aktif (mis. plugin Flutter hanya untuk flutter, `vercel:react-best-practices` hanya react/next, `supabase`/`vercel:auth` hanya kalau tanpa api). Rujukan antar-agent ikut slot aktif. Mekanisme engine: `.tmpl` yang render kosong tidak ditulis |
| Q39 | Contract satu file (2026-12-03): schema ditulis inline di `components.schemas` (bukan file terpisah). `$ref` ke file eksternal membuat swagger_parser membungkus model (`Health(HealthValue)`); schema bernama juga memberi nama tipe yang rapi untuk openapi-typescript |
| Q40 | Crate Rust di `apps/api` bernama tetap `api` (bukan `<nama>-api`, 2026-12-03): `Cargo.toml`/`Cargo.lock` tidak perlu template, sehingga TOML valid untuk Renovate dan `cargo` bisa meng-update lockfile. Crate `publish = false`, jadi namanya hanya internal |
| Q37 | Slot api `dotnet` (2026-12-03): **ASP.NET Core Minimal APIs di .NET 10 LTS**, Central Package Management (`Directory.Packages.props`) untuk pin exact |

### File AI agent di proyek hasil generate (tambahan 2026-12-02)
- Proyek hasil generate **wajib** punya `.claude/agents/*.md`, `CLAUDE.md`, dan `AGENTS.md` di root.
- **Isi file disediakan oleh user** (belum diterima). Status: **blocked**.
- Lokasinya `templates/base/ai/` (atau dipecah per slot kalau isinya spesifik ke stack tertentu).
- File yang perlu nama proyek atau daftar slot aktif dijadikan `.tmpl` (delimiter `[[ ]]`, Q25). Sisanya di-copy apa adanya.
- Keputusan ditunda sampai file diterima: apakah agent untuk slot yang tidak aktif ikut di-copy, atau hanya agent yang slot-nya aktif?

---

## B. Rencana eksekusi

### Milestone 0 — Bootstrap (~15 menit)
- [x] `git init`, `go mod init github.com/rizkyalviandra/monoforge`, `.gitignore`, `.golangci.yml` — **orchestrator**
- [x] Update `docs/PRD.md`: kunci nama `monoforge`, Taskfile, daftar slot web baru — **cli-architect**

### Milestone 1 — Core Domain & Engine (~1–2 hari)
- [x] `internal/domain`: `Config`, enum slot, validasi nama (Q22), aturan min 1 slot (Q4), validasi `--module` — **cli-architect**
- [x] `internal/fsutil`: cek konflik dir (Q6), staging + rename (Q7), pindah per file untuk `--force` (Q9), validasi karakter ilegal lintas OS — **cli-core-dev**
- [x] `internal/generator`: pemilihan template per slot, render `.tmpl` delimiter `[[ ]]`, copy file non-tmpl, template funcs (snake/pascal) — **cli-core-dev**
- [x] Test table-driven, coverage ≥95% `internal/` — **cross-platform-qa** (TDD: test ditulis duluan bersama tiap task di atas)

### Milestone 2 — Baseline Templates (~2–4 hari)
- [x] `templates/base`: root `Taskfile.yml`, `pnpm-workspace.yaml` (+ `allowBuilds` untuk pnpm 12), `package.json`, `.env.example`, `.gitignore`, README — **template-curator**
- [x] `templates/contracts`: `openapi.yaml` dengan `components.schemas` inline (Health, Problem RFC 9457; satu file karena `$ref` file eksternal membuat swagger_parser menghasilkan model pembungkus) + Taskfile gen kondisional per konsumen (openapi-typescript; dart-dio menyusul bersama `mobile/flutter`) — **template-curator**
- [x] `templates/infra`: docker-compose `postgres:18.7-alpine3.24` + `redis:8.12.0-alpine3.23`, bind `127.0.0.1`, healthcheck — **template-curator**
- [x] Minimal satu per layer dulu: ~~`api/go`~~ ✅, ~~`web/react`~~ ✅, ~~`mobile/flutter`~~ ✅ — **template-curator**
  > Fase 1 (2026-12-03): `api/go` lengkap (chi v5.5.0, golangci-lint v2 strict, hexagonal, contoh health, test). Penyesuaian nama: `internal/transport/httpapi` (bukan `transport/http`, agar tidak bentrok dengan `net/http`) dan `internal/platform/logging` (bukan `log`). Slot lain masih stub dengan `Taskfile.yml` no-op supaya `task` root valid untuk ke-125 kombinasi.
  > Fase 2 (2026-12-03): `web/react` lengkap (React 19.3, Vite 8, TS 6.0 strict, TanStack Query, openapi-fetch, ESLint 9 strictTypeChecked + react-hooks + jsx-a11y strict, Prettier, Vitest 5, Playwright). Versi dipilih demi kompatibilitas peer: TypeScript 6.0.x (typescript-eslint belum mendukung TS 7) dan ESLint 9.x (jsx-a11y belum mendukung ESLint 10). Dev server mem-proxy `/api` ke API.
- [x] Batch web: `web/{next,vue,nuxt,svelte,sveltekit}` — **template-curator**
  > Fase 3 (2026-12-03): semua slot web nyata dengan arsitektur & task seragam (TanStack Query + openapi-fetch, i18n keys, token CSS, fitur `health`, Vitest + Testing Library, Playwright). Next 16 (App Router, `src/proxy.ts`), Vue 3.5 (`vue-tsc`, vuejs-accessibility), Nuxt 4 (`app/`, `@nuxt/eslint` strict type-aware, server route proxy, telemetry off), Svelte 5 (svelte-check `--fail-on-warnings` untuk a11y), SvelteKit 3 (config di `vite.config.ts`, `#lib` subpath imports, `$app/env`, adapter-node, `hooks.server.ts` proxy). Proxy `/api` di meta-framework dibaca saat runtime (`API_URL`), bukan di-bake saat build. Jalur tipe contracts per stack: Nuxt `app/shared/api`, SvelteKit `src/lib/shared/api`, lainnya `src/shared/api`. pnpm `allowBuilds`: `vue-demi` (vue/nuxt) dan `esbuild` (nuxt) diblokir dengan alasan tertulis.
- [x] Batch API: `api/{ts,rust,rails}` — **template-curator**
  > Fase 4 (2026-12-03): kontrak sama dengan `api/go` (`/healthz`, 404 problem+json, `API_PORT`/`LOG_LEVEL`, log JSON, request id). **ts**: NestJS 12 (ESM-only; Jest dijalankan dengan `--experimental-vm-modules` seperti starter resmi), ESLint `strictTypeChecked` (bukan oxlint bawaan Nest 12, sesuai Q-lint), Nest CLI (`@parcel/watcher` diblokir di `allowBuilds`). **rust**: Axum 0.8, clippy pedantic `-D warnings`, rustfmt, `Cargo.lock` di-template (nama crate), MSRV 1.85, `cargo-deny` di task terpisah `api:deny` (tidak di `lint` karena butuh `cargo install`). **rails**: Rails 8.1 `--api` tanpa Active Record (gem `pg` butuh libpq native; cara menambah ada di README), RuboCop (+rails/rspec/rspec_rails/performance/factory_bot), Brakeman, bundler-audit (`api:audit`), RSpec, `Gemfile.lock` multi-platform, `api:build` = `zeitwerk:check` produksi. `master.key`/credentials tidak di-template.
- [x] `mobile/react-native` — **template-curator**
  > Fase 5 (2026-12-03): Expo SDK 58 (RN 0.88, React 19.3.0 dipin sesuai `bundledNativeModules.json`), expo-router (`app/` tipis), `src/{features,shared}`, TanStack Query + openapi-fetch, i18n keys, token tema, Jest (jest-expo) + RN Testing Library 14, ESLint (`eslint-config-expo/flat` + `strictTypeChecked`). `task mobile:build` = `expo export` Android+iOS (bundle JS tanpa toolchain native). `src/types/expo.d.ts` me-referensikan `expo/types` karena `expo-env.d.ts` bawaan Expo di-gitignore. Test client memakai `gcTime: Infinity` (tanpa itu Jest tertahan 5 menit oleh timer GC). `@parcel/watcher` diblokir juga untuk RN.
- [x] `mobile/flutter` — **template-curator**
  > Fase 6 (2026-12-03): Flutter 3.47 / Dart 3.13, feature-first `data/domain/presentation`, flutter_bloc (Cubit + sealed state), equatable, ARB l10n (`flutter gen-l10n`, output di-gitignore), token tema, very_good_analysis 11.0.0 (11.1 butuh Dart 3.14) dengan `--fatal-infos`, bloc_test + mocktail. Client Dart+Dio dari swagger_parser 2.4 (`task contracts:gen` → `task mobile:gen`). `task mobile:setup` menjalankan `flutter create .` hanya jika `android/`/`ios/` belum ada; template menyertakan README, `analysis_options.yaml`, `.gitignore` dan `test/widget_test.dart` sendiri karena `flutter create` hanya mengisi file yang belum ada. Konstruktor memakai sintaks `new(...)` Dart 3.13 (lint very_good_analysis 11). Urutan import `package:` bergantung pada nama paket project (`directives_ordering`), jadi inisialisasi pertama menjalankan `dart fix --apply --code=directives_ordering` (terbukti untuk nama `aaa-app` dan `zzz-app`). `pubspec.lock` ikut di-template.
- [x] Sisa slot: `api/dotnet` — **template-curator**
  > Fase 7 (2026-12-04): .NET 10 LTS (SDK 10.0.404 di `global.json`, `rollForward: latestFeature`), ASP.NET Core Minimal APIs, Clean Architecture `src/{Api,Application,Domain,Infrastructure}` + `tests/Api.Tests`, solusi `Api.slnx`. Kontrak sama dengan api lain (`/healthz`, 404/405 problem+json `about:blank` via `UseStatusCodePages`, `API_PORT`/`LOG_LEVEL` divalidasi saat start, log JSON console, `X-Request-Id`, timeout 30 dtk). `Directory.Build.props`: `Nullable`, `TreatWarningsAsErrors`, `AnalysisLevel=latest-recommended`, `EnforceCodeStyleInBuild` (NU1901–1904 audit tetap warning; `task api:audit` terpisah). Central Package Management pin exact; nama project tetap (`Api`, `Domain`, ...) seperti Q40 sehingga csproj/props bukan `.tmpl` dan dibaca Renovate nuget. Paket ASP.NET/Extensions dibatasi `<11`, SDK tidak di-update otomatis. xUnit v3 3.2 (bukan 4.x) + `WebApplicationFactory`. `GenerateDocumentationFile=true` (+`NoWarn CS1591`) wajib agar IDE0005 jalan saat build. Diverifikasi 2026-12-04 pada proyek hasil render: `dotnet build` 0 warning, `dotnet format --verify-no-changes` bersih, 16 test lulus, binary publish melayani `/healthz`, 404/405 problem+json, dan menolak `API_PORT=abc` (exit 1); pelanggaran yang ditanam (using tak terpakai) gagal build dengan IDE0005. Catatan: verifikasi memakai SDK 11.0.100 (analyzer lebih baru) dengan override `rollForward`, karena SDK 10 belum terpasang. EF Core + Npgsql dan Testcontainers **belum** dipasang (sama seperti Rails tanpa Active Record); caranya ada di README template.
- [x] Setiap template slot memenuhi tabel "Standar lint & arsitektur" (config lint, struktur feature-based, contoh fitur) — **template-curator**
  > Audit 2026-12-04: 11/13 slot sudah sesuai (lint ketat dengan `--max-warnings=0`/`-D warnings`/`--fatal-infos`/`TreatWarningsAsErrors`, struktur feature-based, fitur `health`, test sesuai tabel; CI Templates 13/13 lulus). Dua gap diperbaiki: **rails** belum punya layer serializer → `app/serializers/health_serializer.rb`, service mengembalikan `Data` (bukan Hash); **ts** belum punya pola DTO + class-validator → `ValidationPipe` global via `APP_PIPE` (whitelist, forbidNonWhitelisted, transform), 400 jadi problem+json dengan `detail`, contoh DTO di `test/validation.e2e-spec.ts` (fitur health tidak punya input). Keduanya diverifikasi lokal (rubocop, brakeman, rspec 6/6, zeitwerk; tsc, eslint, prettier, jest 5/5, build). Penyimpangan yang disengaja dan sudah tercatat: nama `transport/httpapi` + `platform/logging` (api/go), contracts satu file (Q39, bukan `components/` terpisah), cargo-deny di task `api:deny` (bukan `lint`), EF Core/Active Record belum dipasang. Temuan di luar tabel: ts-jest memunculkan warning TS151002 saat test api/ts; diperbaiki 2026-12-04 dengan `isolatedModules: true` di `tsconfig.json` (ts-jest jadi transpile per file, cek tipe tetap lewat `tsc` di `task lint`).
- [x] Root: `.editorconfig`, `lefthook.yml`, `.spectral.yaml` di contracts — **template-curator**
- [x] Contract test otomatis di ke-5 stack API (2026-12-04) — **template-curator** + **cross-platform-qa**
  > Respons di test rute divalidasi ke `packages/contracts/openapi.yaml`: status dan content type wajib terdokumentasi (kode persis, `NXX`, lalu `default`), body divalidasi sebagai JSON Schema 2020-12 dengan `components.schemas` dipindah ke `$defs`; rute di luar kontrak wajib `application/problem+json` sesuai `Problem`. go: `internal/contracttest` (santhosh-tekuri/jsonschema v6, go.yaml.in/yaml v3); rails: matcher `match_contract` (json_schemer 2.5); rust: `tests/contract/mod.rs` (jsonschema 0.64 tanpa default features, serde-saphyr), `deny.toml` menambah MIT-0 dan Zlib; ts: `test/contract.ts` (Ajv 2020, yaml); dotnet: `tests/Api.Tests/Contract.cs` (JsonSchema.Net 9.7, Yaml2JsonNode). Diverifikasi lokal per stack (test + lint) dan diuji balik: enum `Health` diubah → test merah dengan pesan field yang salah. `Gemfile.lock` di-update dengan `bundle lock` (bukan `bundle install`, yang membuang platform `ruby`).
- [x] Perilaku API seragam di ke-5 stack (2026-12-04) — **template-curator**
  > **ts**: `RequestIdMiddleware` (`X-Request-Id` diteruskan/dibuat, dikembalikan, satu log JSON per request dengan `requestId`) dan 405 + `Allow` di `ProblemFilter` (metode dibaca dari router Express lewat `HttpAdapterHost`). **rails**: 405 + `Allow` di `ErrorsController` (`recognize_path` per metode, catch-all dikecualikan); `lib/api_config.rb` memvalidasi `API_PORT`/`LOG_LEVEL` saat boot (application.rb dan puma.rb), `abort` dengan pesan jelas (`Rails/Exit` dinonaktifkan per baris dengan alasan). Diverifikasi lokal: rails 16/16 spec + rubocop + brakeman + zeitwerk, boot dengan config salah exit 1; ts 18/18 test + tsc/eslint/prettier/build, server nyata mengembalikan 405 + `Allow: GET` dan log berisi `requestId`.
- [x] Masukkan `.claude/agents/`, `CLAUDE.md`, `AGENTS.md` ke `templates/base/` sebagai `.tmpl`, kondisional per slot (Q38) — **template-curator**
- [x] Test: tiap kombinasi menghasilkan `CLAUDE.md`, `AGENTS.md`, agent & skill slot aktif saja (`templates/embed_test.go`) — **cross-platform-qa**
- [x] Test: tiap kombinasi menghasilkan config lint slot aktif — **cross-platform-qa**
  > `TestLintConfigsFollowActiveSlots` (2026-12-03): 125 kombinasi; slot aktif punya tepat config lint stack-nya (tanpa config stack lain), slot nonaktif tidak punya `apps/<layer>`, `Taskfile.yml` dan `lefthook.yml` hanya me-lint layer aktif, `.spectral.yaml` selalu ada. Diuji balik dengan pelanggaran yang ditanam.
- [x] Test 125 kombinasi (struktur + tanpa placeholder): `TestRenderAllCombinations`, `TestNoLeftoverDelimiters` — **cross-platform-qa**
- [x] Renovate config — **release-devops**
  > `renovate.json` (2026-12-03), divalidasi `renovate-config-validator --strict` dan dry-run lokal Renovate 45 (16 manifest, 448 dependensi). Manager npm Renovate hanya membaca file berakhiran `json`, jadi `package.json.tmpl` dibaca lewat regex manager (nilai dependensi selalu pin exact). `go.mod.tmpl`, `pubspec.yaml.tmpl`, `docker-compose.yml.tmpl` lewat `managerFilePatterns`. Crate Rust dinamai tetap `api` (Q40) agar `Cargo.toml`/`Cargo.lock` jadi file biasa yang dibaca dan di-lock Renovate. Strategi: manifest npm/pub/compose pin exact; Cargo `bump` (requirement caret, dipin `Cargo.lock`); Bundler `update-lockfile` (Gemfile tetap `~>`). Batas versi: TypeScript <7, ESLint <10, very_good_analysis <11.1. Tidak di-update otomatis: versi yang dipatok Expo SDK, toolchain (Ruby, direktif `go`, SDK Dart/Flutter). Mayor `@types/node` menunggu approval di Dependency Dashboard (harus ikut runtime Node). Minor/patch template digabung satu PR mingguan per ekosistem; `minimumReleaseAge` 3 hari. Hasil lookup saat ini: 4 PR (template npm non-major, `@types/node` 26 via approval, postgres 19, huh v2 untuk monoforge).
- [x] Refresh lockfile template pada PR Renovate (`go.sum`, `pubspec.lock`): Renovate tidak bisa menjalankan `go`/`flutter` pada manifest `.tmpl` — job CI M4 me-render project, menjalankan `go mod tidy`/`flutter pub get`, lalu commit lockfile balik — **release-devops**
  > 2026-12-04: `scripts/refresh-lockfiles.sh [go] [flutter]` (render proyek, `go mod tidy` / `flutter pub get`, salin `go.sum`, `pubspec.lock`, dan `go.mod.tmpl` dengan placeholder `[[ .Module ]]` dikembalikan). Workflow `renovate-lockfiles.yml` jalan di PR `renovate/*` (bukan fork) yang mengubah manifest `.tmpl`, push commit sebagai `github-actions[bot]` (masuk `gitIgnoredAuthors` Renovate agar branch tetap dikelola Renovate), lalu `gh workflow run` CI + Templates karena push via `GITHUB_TOKEN` tidak memicu workflow. Diuji lokal: idempoten di `main`; bump chi mengubah `go.sum` dengan benar.

### Milestone 3 — CLI & Interactive Prompt (~1–2 hari)
> Catatan: `templates/` saat ini berisi **stub** (README per slot) agar binary bisa di-embed & diuji. Milestone 2 mengganti isinya; `templates/embed_test.go` menjaga tiap slot punya folder template.
- [x] `cmd/monoforge` + cobra `new` subcommand + flags — **cli-core-dev**
- [x] `internal/cli`: form huh, deteksi TTY, `--yes`, flag parsial (Q31), pesan error + contoh (Q34) — **cli-core-dev**
- [x] Post-gen hook `--git` + ringkasan langkah lanjutan — **cli-core-dev**
- [x] Test CLI (flag parsing, non-TTY, error path) — **cross-platform-qa**

### Milestone 4 — Multi-OS Build & Release (~1 hari)
- [x] `.goreleaser.yml` 5 target + brew tap + scoop bucket — **release-devops**
  > 2026-12-04: goreleaser v2.20.3, `CGO_ENABLED=0`, `-trimpath`, `-X main.version`, arsip tar.gz (zip untuk Windows) berisi `LICENSE`, `LICENSE-templates`, README. Homebrew memakai `homebrew_casks` (bukan `brews` yang deprecated) di `Casks/` dengan `postflight_steps` menghapus quarantine (binary belum di-notarize). `goreleaser check` lulus, snapshot lokal menghasilkan 5 arsip + cask + manifest scoop. Butuh satu secret `PACKAGES_GITHUB_TOKEN` (fine-grained PAT, Contents read/write di kedua repo). Repo `homebrew-tap` dan `scoop-bucket` sudah dibuat (publik, 2026-12-04).
- [x] CI: `go test`/`go vet`/`golangci-lint` di Linux/macOS/Windows — **release-devops**
  > `.github/workflows/ci.yml`: matrix 3 OS (race detector kecuali Windows), gate coverage `internal/` ≥95% (saat ini 98.8%), golangci-lint v2.15.0, snapshot goreleaser yang arsipnya dipakai smoke test. Semua action di-pin SHA (Renovate meng-update lewat manager github-actions). Divalidasi actionlint.
- [x] CI matrix 13 job build nyata per template slot, masing-masing menjalankan `task lint test build` dengan nol warning — **release-devops**
  > `.github/workflows/templates.yml`: render proyek dengan satu slot aktif (`--no-infra`), lalu `task setup`, `lint`, `test`, `build`. Jalan saat `templates/`, `internal/`, `cmd/` berubah, plus jadwal mingguan untuk menangkap kerusakan upstream. Versi toolchain (Node 24, pnpm, Task, Ruby 3.4, Flutter 3.47.9, golangci-lint) ada di blok `env` workflow; .NET dari `global.json` template. Run pertama di GitHub (2026-12-04, `d1268e5`): **13/13 slot lulus**, termasuk `api/dotnet` dengan SDK 10 dari `global.json` (sebelumnya hanya diverifikasi lokal dengan SDK 11).
- [x] Smoke test binary hasil rilis tiap OS — **release-devops** + **cross-platform-qa**
  > `scripts/smoke.sh` (versi, 3 kombinasi meliputi semua layer, file wajib ada, tanpa placeholder `[[`, kombinasi all-none ditolak tanpa sisa dir) dan `scripts/smoke-archive.sh` (ekstrak arsip per target, cek isi arsip). CI: smoke snapshot di linux amd64/arm64, darwin arm64, windows amd64. Rilis (`release.yml`, tag `v*`): smoke ke-5 target dari aset GitHub Release. Lulus lokal untuk darwin/arm64; CI (`d565ded`) hijau 8/8 job: Go 3 OS, snapshot, smoke 4 target. Run pertama gagal di Windows karena checkout CRLF membuat template ter-embed ber-CRLF; diperbaiki dengan `.gitattributes` (`* text=auto eol=lf`). Smoke rilis 5 target belum jalan (menunggu tag `v*` pertama).

### Definition of Done (tiap task)
`go test ./...` · `go vet ./...` · `golangci-lint run` lulus, coverage `internal/` ≥95%, tanpa artefak di working dir repo.
