package main

import (
	"math"
	"time"
)

// Matrix merepresentasikan matriks persegi 2D berukuran n x n.
type Matrix [][]float64

type MultiplyFunc func(a, b Matrix) Matrix

type PowerResult struct {
	Matrix     Matrix
	DurationMs float64
	StepMs     []float64
	Multiplies int
}

// 1. NewMatrix mengalokasikan matriks persegi kosong berukuran n x n.
func NewMatrix(n int) Matrix {
	m := make(Matrix, n)
	for i := 0; i < n; i++ {
		m[i] = make([]float64, n)
	}
	return m
}

// 2. StandardMultiply melakukan perkalian matriks iteratif O(n^3) dengan 3 nested loop.
func StandardMultiply(a, b Matrix) Matrix {
	n := len(a)
	c := NewMatrix(n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			var sum float64
			for k := 0; k < n; k++ {
				sum += a[i][k] * b[k][j]
			}
			c[i][j] = sum
		}
	}
	return c
}

// 3. StrassenMultiply melakukan perkalian matriks Divide & Conquer Strassen O(n^log2(7)).
func StrassenMultiply(a, b Matrix, threshold int) Matrix {
	n := len(a)
	if threshold < 1 {
		threshold = 1
	}

	// Base case
	if n == 1 {
		c := NewMatrix(1)
		c[0][0] = a[0][0] * b[0][0]
		return c
	}
	if n <= threshold {
		return StandardMultiply(a, b)
	}

	// Divide: pecah A dan B menjadi 4 kuadran berukuran (n/2) x (n/2)
	half := n / 2
	a11, a12, a21, a22 := NewMatrix(half), NewMatrix(half), NewMatrix(half), NewMatrix(half)
	b11, b12, b21, b22 := NewMatrix(half), NewMatrix(half), NewMatrix(half), NewMatrix(half)
	for i := 0; i < half; i++ {
		copy(a11[i], a[i][:half])
		copy(a12[i], a[i][half:])
		copy(a21[i], a[i+half][:half])
		copy(a22[i], a[i+half][half:])
		copy(b11[i], b[i][:half])
		copy(b12[i], b[i][half:])
		copy(b21[i], b[i+half][:half])
		copy(b22[i], b[i+half][half:])
	}

	// Conquer: 7 perkalian rekursif Strassen (P1 .. P7)
	p1 := StrassenMultiply(addMatrix(a11, a22), addMatrix(b11, b22), threshold)
	p2 := StrassenMultiply(addMatrix(a21, a22), b11, threshold)
	p3 := StrassenMultiply(a11, subMatrix(b12, b22), threshold)
	p4 := StrassenMultiply(a22, subMatrix(b21, b11), threshold)
	p5 := StrassenMultiply(addMatrix(a11, a12), b22, threshold)
	p6 := StrassenMultiply(subMatrix(a21, a11), addMatrix(b11, b12), threshold)
	p7 := StrassenMultiply(subMatrix(a12, a22), addMatrix(b21, b22), threshold)

	// Combine: susun 4 kuadran hasil lalu gabungkan menjadi matriks n x n
	c11 := addMatrix(subMatrix(addMatrix(p1, p4), p5), p7)
	c12 := addMatrix(p3, p5)
	c21 := addMatrix(p2, p4)
	c22 := addMatrix(addMatrix(subMatrix(p1, p2), p3), p6)

	c := NewMatrix(n)
	for i := 0; i < half; i++ {
		copy(c[i][:half], c11[i])
		copy(c[i][half:], c12[i])
		copy(c[i+half][:half], c21[i])
		copy(c[i+half][half:], c22[i])
	}
	return c
}

// addMatrix menjumlahkan dua matriks berukuran 2^k x 2^k (C = A + B) secara rekursif (Divide & Conquer).
func addMatrix(a, b Matrix) Matrix {
	n := len(a)
	c := NewMatrix(n)
	if n == 0 {
		return c
	}
	var rec func(row, col, size int)
	rec = func(row, col, size int) {
		if size == 1 {
			c[row][col] = a[row][col] + b[row][col]
			return
		}
		half := size / 2
		rec(row, col, half)
		rec(row, col+half, half)
		rec(row+half, col, half)
		rec(row+half, col+half, half)
	}
	rec(0, 0, n)
	return c
}

// subMatrix mengurangkan dua matriks berukuran 2^k x 2^k (C = A - B) secara rekursif (Divide & Conquer).
func subMatrix(a, b Matrix) Matrix {
	n := len(a)
	c := NewMatrix(n)
	if n == 0 {
		return c
	}
	var rec func(row, col, size int)
	rec = func(row, col, size int) {
		if size == 1 {
			c[row][col] = a[row][col] - b[row][col]
			return
		}
		half := size / 2
		rec(row, col, half)
		rec(row, col+half, half)
		rec(row+half, col, half)
		rec(row+half, col+half, half)
	}
	rec(0, 0, n)
	return c
}

// 4. NormalizeMarkov mengubah matriks jumlah migrasi menjadi matriks transisi Markov (sum baris = 1)
// sekaligus mengembalikan vektor populasi awal P0.
func NormalizeMarkov(raw Matrix) (markov Matrix, initialPop []float64) {
	n := len(raw)
	markov = NewMatrix(n)
	initialPop = make([]float64, n)

	for i := 0; i < n; i++ {
		var rowSum float64
		for j := 0; j < n; j++ {
			if raw[i][j] > 0 {
				rowSum += raw[i][j]
			}
		}
		initialPop[i] = rowSum

		if rowSum == 0 {
			markov[i][i] = 1.0
		} else {
			for j := 0; j < n; j++ {
				if raw[i][j] > 0 {
					markov[i][j] = raw[i][j] / rowSum
				}
			}
		}
	}
	return markov, initialPop
}

// 5. PadToPowerOfTwo menambahkan zero-padding ke ukuran pangkat 2 terdekat (2^k x 2^k).
func PadToPowerOfTwo(m Matrix) (padded Matrix, origSize int, padSize int) {
	origSize = len(m)
	padSize = 1
	for padSize < origSize {
		padSize <<= 1
	}
	if padSize == origSize {
		return m, origSize, padSize
	}
	padded = NewMatrix(padSize)
	for i := 0; i < origSize; i++ {
		copy(padded[i][:origSize], m[i])
	}
	return padded, origSize, padSize
}

// 6. MatrixPower menghitung M^k secara berulang sekaligus mengukur durasi murni fase perkalian.
// Untuk mengukur 1x perkalian matriks (M x M) pada benchmark, cukup panggil dengan periods = 2.
func MatrixPower(m Matrix, periods int, multiply MultiplyFunc) PowerResult {
	if periods <= 1 {
		return PowerResult{Matrix: m, StepMs: []float64{0}}
	}

	run := func(stepAccum []int64) Matrix {
		res := m
		t0 := time.Now()
		for step := 1; step < periods; step++ {
			res = multiply(res, m)
			stepAccum[step] += time.Since(t0).Nanoseconds()
		}
		return res
	}

	stepAccum := make([]int64, periods)
	start := time.Now()
	result := run(stepAccum)
	elapsed := time.Since(start)
	runs := 1

	// Kalibrasi timer untuk matriks kecil (< 8ms) agar durasi sub-milidetik tetap presisi
	const minMeasure = 8 * time.Millisecond
	const maxRuns = 500
	if elapsed < minMeasure {
		stepAccum = make([]int64, periods)
		calStart := time.Now()
		runs = 0
		for time.Since(calStart) < minMeasure && runs < maxRuns {
			_ = run(stepAccum)
			runs++
		}
		elapsed = time.Since(calStart)
	}

	stepMs := make([]float64, periods)
	for s := 1; s < periods; s++ {
		stepMs[s] = (float64(stepAccum[s]) / 1e6) / float64(runs)
	}
	avgMs := stepMs[periods-1]
	if avgMs == 0 && elapsed > 0 {
		avgMs = (float64(elapsed.Nanoseconds()) / 1e6) / float64(runs)
		stepMs[periods-1] = avgMs
	}

	return PowerResult{
		Matrix:     result,
		DurationMs: avgMs,
		StepMs:     stepMs,
		Multiplies: periods - 1,
	}
}

// 7. ProjectPopulation menghitung vektor distribusi populasi akhir P_k = P_0 * M^k.
// Hanya membaca blok asli berukuran len(initialPop) sehingga area zero-padding otomatis diabaikan.
func ProjectPopulation(initialPop []float64, mk Matrix) []float64 {
	n := len(initialPop)
	projected := make([]float64, n)
	for j := 0; j < n; j++ {
		var sum float64
		for i := 0; i < n; i++ {
			sum += initialPop[i] * mk[i][j]
		}
		projected[j] = sum
	}
	return projected
}

// 8. MaxAbsDiff menghitung selisih absolut terbesar antara matriks Standard dan Strassen pada blok n x n.
func MaxAbsDiff(a, b Matrix, n int) float64 {
	var maxDiff float64
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if diff := math.Abs(a[i][j] - b[i][j]); diff > maxDiff {
				maxDiff = diff
			}
		}
	}
	return maxDiff
}
