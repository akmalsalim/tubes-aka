package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/presets", handlePresets)
	mux.HandleFunc("/api/simulate", handleSimulate)
	mux.HandleFunc("/api/benchmark", handleBenchmark)
	mux.Handle("/", http.FileServer(http.Dir("web")))

	fmt.Println("===============================================================")
	fmt.Println("  Standard O(n^3) vs Strassen O(n^log2(7)) - Data BPS 2022")
	fmt.Printf("  Server berjalan di http://localhost:%s\n", port)
	fmt.Println("===============================================================")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}

// =============================================================================
// Endpoint 1: GET /api/presets
// =============================================================================

func handlePresets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"defaultPresetId": defaultPresetID,
		"presets":         listPresets(),
	})
}

// =============================================================================
// Endpoint 2: POST /api/simulate (Proyeksi P_k & Perbandingan Preset Aktif)
// =============================================================================

type simulateReq struct {
	PresetID  string `json:"presetId"`
	Periods   int    `json:"periods"`
	Threshold int    `json:"threshold"`
}

type periodPoint struct {
	Period     int     `json:"period"`
	StandardMs float64 `json:"standardMs"`
	StrassenMs float64 `json:"strassenMs"`
}

type regionRow struct {
	Region        string  `json:"region"`
	InitialPop    float64 `json:"initialPop"`
	ProjectedPop  float64 `json:"projectedPop"`
	DeltaPop      float64 `json:"deltaPop"`
	ChangePercent float64 `json:"changePercent"`
}

func handleSimulate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Gunakan method POST")
		return
	}

	var req simulateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Format request tidak valid")
		return
	}
	if req.PresetID == "" {
		req.PresetID = defaultPresetID
	}
	if req.Periods == 0 {
		req.Periods = 5
	}
	if req.Threshold == 0 {
		req.Threshold = 64
	}
	if req.Periods < 1 || req.Periods > 50 {
		writeError(w, http.StatusBadRequest, "Periode (k) harus antara 1 sampai 50")
		return
	}
	if req.Threshold < 1 || req.Threshold > 512 {
		writeError(w, http.StatusBadRequest, "Threshold harus antara 1 sampai 512")
		return
	}

	ds, err := getPreset(req.PresetID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	markov, initialPop := NormalizeMarkov(ds.RawMatrix)
	padded, origSize, padSize := PadToPowerOfTwo(markov)

	if req.Threshold < 8 && padSize >= 256 {
		writeError(w, http.StatusBadRequest,
			fmt.Sprintf("Pure Strassen (threshold=%d) pada matriks %dx%d butuh jutaan panggilan rekursif. Gunakan threshold >= 16 (misal 32 atau 64) untuk ukuran >= 256.", req.Threshold, padSize, padSize))
		return
	}

	// Hitung M^k dengan kedua algoritma
	stdRes := MatrixPower(padded, req.Periods, StandardMultiply)
	strRes := MatrixPower(padded, req.Periods, func(a, b Matrix) Matrix {
		return StrassenMultiply(a, b, req.Threshold)
	})

	maxErr := MaxAbsDiff(stdRes.Matrix, strRes.Matrix, origSize)
	projectedPop := ProjectPopulation(initialPop, strRes.Matrix)

	rows := make([]regionRow, origSize)
	var totalInit, totalProj float64
	for i := 0; i < origSize; i++ {
		delta := projectedPop[i] - initialPop[i]
		pct := 0.0
		if initialPop[i] > 0 {
			pct = (delta / initialPop[i]) * 100
		}
		totalInit += initialPop[i]
		totalProj += projectedPop[i]
		rows[i] = regionRow{
			Region:        ds.Regions[i],
			InitialPop:    initialPop[i],
			ProjectedPop:  projectedPop[i],
			DeltaPop:      delta,
			ChangePercent: pct,
		}
	}

	curve := make([]periodPoint, req.Periods)
	for s := 0; s < req.Periods; s++ {
		curve[s] = periodPoint{
			Period:     s + 1,
			StandardMs: stdRes.StepMs[s],
			StrassenMs: strRes.StepMs[s],
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"presetName":   ds.Name,
		"originalSize": origSize,
		"paddedSize":   padSize,
		"periods":      req.Periods,
		"threshold":    req.Threshold,
		"standardMs":   stdRes.DurationMs,
		"strassenMs":   strRes.DurationMs,
		"maxAbsError":  maxErr,
		"totalInitial": totalInit,
		"totalProj":    totalProj,
		"periodCurve":  curve,
		"projections":  rows,
	})
}

// =============================================================================
// Endpoint 3: POST /api/benchmark (Graf Perbandingan Skalabilitas n = 8..512)
// =============================================================================

type benchmarkReq struct {
	Threshold int `json:"threshold"`
}

type benchmarkPoint struct {
	Label           string  `json:"label"`
	Size            int     `json:"size"`
	StandardMs      float64 `json:"standardMs"`
	StrassenMs      float64 `json:"strassenMs"`
	SkippedStrassen bool    `json:"skippedStrassen,omitempty"`
}

func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Gunakan method POST")
		return
	}

	req := benchmarkReq{Threshold: 64}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Threshold < 1 || req.Threshold > 512 {
		req.Threshold = 64
	}

	suite := []struct {
		id    string
		label string
	}{
		{"bps-jawa", "8×8 (Jawa)"},
		{"bps-jawa-sumatera", "16×16 (Sum-Jawa)"},
		{"bps-nasional", "64×64 (Nasional)"},
		{"bps-scale-128", "128×128"},
		{"bps-scale-256", "256×256"},
		{"bps-scale-512", "512×512"},
	}

	maxStrassen := 512
	notice := ""
	if req.Threshold < 8 {
		maxStrassen = 128
		notice = fmt.Sprintf("Pada threshold = %d (Pure Strassen), ukuran 256×256 dan 512×512 dilewati karena menghasilkan jutaan panggilan rekursif. Pilih threshold 32 atau 64 untuk melihat crossover.", req.Threshold)
	}

	points := make([]benchmarkPoint, 0, len(suite))
	for _, item := range suite {
		ds, _ := getPreset(item.id)
		markov, _ := NormalizeMarkov(ds.RawMatrix)
		padded, _, padSize := PadToPowerOfTwo(markov)

		stdRes := MatrixPower(padded, 2, StandardMultiply)
		pt := benchmarkPoint{
			Label:      item.label,
			Size:       padSize,
			StandardMs: stdRes.DurationMs,
		}
		if padSize > maxStrassen {
			pt.SkippedStrassen = true
		} else {
			strRes := MatrixPower(padded, 2, func(a, b Matrix) Matrix {
				return StrassenMultiply(a, b, req.Threshold)
			})
			pt.StrassenMs = strRes.DurationMs
		}
		points = append(points, pt)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"threshold": req.Threshold,
		"notice":    notice,
		"points":    points,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
