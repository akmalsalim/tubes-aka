# Komparasi Perkalian Matriks: Standard O(n³) vs Strassen O(n^log₂7)

Aplikasi web minimalis (Go + HTML/CSS/JS murni) untuk membandingkan algoritma **Standard Iterative** $O(n^3)$ melawan **Strassen Divide & Conquer** $O(n^{\log_2 7}) \approx O(n^{2.807})$ pada studi kasus proyeksi distribusi penduduk multi-periode ($P_k = P_0 \times M^k$) berbasis data **Arus Migrasi Risen Antar Provinsi BPS Tahun 2022 (34 Provinsi)**.

---

## Struktur Proyek

```text
tubes-aka/
├── go.mod           # Modul Go (tanpa dependensi eksternal)
├── main.go          # HTTP server & endpoint API (/api/presets, /api/simulate, /api/benchmark)
├── matrix.go        # Standard O(n³), Strassen O(n^log₂7), Normalisasi Markov, Padding 2^k, M^k
├── data_bps.go      # Matriks resmi 34×34 Arus Migrasi Risen Antar Provinsi BPS Tahun 2022
├── presets.go       # Daftar preset wilayah BPS 2022 & disagregasi skala 128/256/512
└── web/
    ├── index.html   # Antarmuka tradisional (Pilihan Preset, Graf Perbandingan, Tabel Populasi)
    ├── style.css    # CSS murni tanpa framework
    └── app.js       # Script frontend sederhana
```

---

## Preset Data BPS 2022

- **Data Asli BPS 2022:**
  - Nasional — 34 Provinsi ($34 \times 34 \to 64 \times 64$)
  - Pulau Jawa (6 Provinsi), Pulau Sumatera (10 Provinsi), Sumatera & Jawa (16 Provinsi)
  - Pulau Kalimantan (5 Provinsi), Pulau Sulawesi (6 Provinsi), Bali, Nusra, Maluku & Papua (7 Provinsi)
  - Agregasi 6 Wilayah Pulau Besar
- **Skala Besar (Disagregasi 34 Provinsi BPS 2022):**
  - Skala 128 Zona, Skala 256 Zona, dan Skala 512 Zona (mengkonservasi total nasional 11.557.321 jiwa untuk melihat titik *crossover* Strassen).

---

## Cara Menjalankan

```bash
go run .
```

Buka browser dan kunjungi: **http://localhost:8080**
