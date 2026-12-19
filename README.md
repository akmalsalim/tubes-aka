# Perbandingan Perkalian Matriks: Standar $O(n^3)$ vs Strassen $O(n^{\log_2 7})$

Program web berbasis Go ini membandingkan kinerja dan kompleksitas algoritma **Perkalian Matriks Standar (Iteratif)** melawan **Algoritma Strassen (Divide & Conquer)** pada studi kasus proyeksi distribusi penduduk multi-periode ($P_k = P_0 \times M^k$) menggunakan data **Arus Migrasi Risen Antar Provinsi BPS Tahun 2022**.

---

## Alur Kerja Program

1. **Pemilihan Preset & Parameter (`web/index.html` → `main.go`)**
   Pengguna memilih preset data BPS 2022 (wilayah asli 5–34 provinsi maupun skala disagregasi 128, 256, 512 zona), menentukan jumlah periode proyeksi ($k$), dan memilih batas *base case* (`Threshold` Strassen), lalu menekan tombol **Hitung**.
2. **Pra-pemrosesan Matriks (`matrix.go`)**
   - **Normalisasi Markov (`NormalizeMarkov`)**: Matriks jumlah jiwa migrasi (baris = asal, kolom = tujuan) diubah menjadi matriks probabilitas transisi $M$ dengan jumlah tiap baris = `1.0`, sekaligus menghasilkan vektor populasi awal $P_0$.
   - **Zero-Padding (`PadToPowerOfTwo`)**: Jika ukuran matriks $n$ bukan pangkat 2 (misalnya $34 \times 34$), matriks otomatis diperluas dengan nilai nol ke ukuran $2^k \times 2^k$ terdekat ($64 \times 64$) agar bisa dibelah secara simetris oleh Strassen.
3. **Eksekusi & Pengukuran Waktu Murni (`MatrixPower`)**
   Matriks dipangkatkan sebanyak $k$ periode ($k - 1$ kali perkalian berulang untuk menghasilkan $M^k$) menggunakan **kedua algoritma secara terpisah** (`StandardMultiply` dan `StrassenMultiply`). Timer hanya mengukur fase perkalian matriks (dengan kalibrasi otomatis untuk matriks kecil agar presisi sub-milidetik tetap terbaca).
4. **Evaluasi & Penyajian Hasil (`main.go` → `web/app.js`)**
   - **Verifikasi Akurasi (`MaxAbsDiff`)**: Membandingkan hasil $M^k$ Standar dan Strassen pada blok asli $n \times n$ untuk memastikan selisih numerik $< 10^{-9}$.
   - **Graf Perbandingan**: Menampilkan kurva waktu eksekusi Standar vs Strassen (mode *Skalabilitas $n$* dari $8 \times 8$ hingga $512 \times 512$ dan mode *Per Periode $M^k$*).
   - **Tabel Populasi (`ProjectPopulation`)**: Menghitung dan menampilkan proyeksi $P_k = P_0 \times M^k$, selisih jiwa, perubahan persentase, serta total populasi yang terkonservasi.

---

## Perbandingan Perkalian Standar vs Strassen

### 1. Perkalian Standar (`StandardMultiply`)
Menghitung langsung setiap elemen hasil $C[i][j] = \sum_{k=0}^{n-1} A[i][k] \cdot B[k][j]$ menggunakan **3 *nested loop*** (`i`, `j`, `k`).
- **Operasi Dasar:** Perkalian skalar `a[i][k] * b[k][j]`.
- **Kompleksitas Waktu:** $C(n) = \sum_i \sum_j \sum_k 1 = n^3 \implies \Theta(n^3)$.
- **Karakteristik:** Tidak memiliki *overhead* rekursi maupun alokasi submatriks tambahan, sehingga sangat cepat pada matriks berukuran kecil ($n \le 64$).

### 2. Algoritma Strassen (`StrassenMultiply`)
Menggunakan strategi **Divide & Conquer** pada matriks berukuran $2^k \times 2^k$:
- **Divide:** Membelah matriks $A$ dan $B$ menjadi masing-masing 4 kuadran berukuran $(n/2) \times (n/2)$.
- **Conquer:** Menghitung hanya **7 perkalian rekursif** ($P_1 \dots P_7$) alih-alih 8 seperti *Divide & Conquer* biasa, dibantu `addMatrix` dan `subMatrix` rekursif ($O(n^2)$).
- **Combine:** Menyusun 4 kuadran hasil ($C_{11} \dots C_{22}$) dari kombinasi $P_1 \dots P_7$ lalu menggabungkannya kembali menjadi matriks $n \times n$.
- **Kompleksitas Waktu:** $T(n) = 7\,T(n/2) + c\,n^2 \implies \Theta(n^{\log_2 7}) \approx \Theta(n^{2.807})$.
- **Peran Threshold (*Hybrid Strassen*):** Jika rekursi dijalankan sampai $n = 1$ (*Pure Strassen*), *overhead* pemanggilan rekursif ($7^{\log_2 n}$ daun) membuat waktu eksekusi jauh lebih lambat. Dengan *base case threshold* (misalnya `threshold = 64`), submatriks berukuran $\le 64$ langsung diselesaikan oleh `StandardMultiply` sehingga keunggulan asimtotik Strassen terlihat nyata pada matriks besar.

### Ringkasan Perbandingan

| Aspek | Perkalian Standar | Algoritma Strassen |
| :--- | :--- | :--- |
| **Pendekatan** | Iteratif (3 *nested loop*) | Rekursif (*Divide, Conquer, Combine*) |
| **Kompleksitas Waktu** | $\Theta(n^3)$ | $\Theta(n^{\log_2 7}) \approx \Theta(n^{2.807})$ |
| **Syarat Dimensi** | Bebas ($n \times n$) | Pangkat 2 ($2^k \times 2^k$, butuh *zero-padding*) |
| **Overhead** | Minimal (tanpa rekursi) | Tinggi per level (18 tambah/kurang + pembelahan kuadran) |
| **Keunggulan Ukuran** | Lebih cepat pada $n$ kecil ($\le 64$) | Lebih cepat pada $n$ besar ($256, 512$) dengan mode *Hybrid* |
| **Akurasi Numerik** | Referensi dasar | Identik ($\text{MaxAbsDiff} \sim 10^{-16} < 10^{-9}$) |

---

## Cara Menjalankan

```bash
go run .
```

Buka browser dan kunjungi **http://localhost:8080**.
