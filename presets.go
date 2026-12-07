package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// Dataset menyimpan nama wilayah dan matriks migrasi asal-tujuan dari data BPS 2022.
type Dataset struct {
	ID        string
	Name      string
	Regions   []string
	RawMatrix Matrix
}

// PresetInfo adalah ringkasan preset untuk dropdown pilihan preset di halaman web.
type PresetInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Size       int    `json:"size"`
	PaddedSize int    `json:"paddedSize"`
	Category   string `json:"category"` // "bps" atau "scale"
}

const defaultPresetID = "bps-nasional"

var (
	idxSumatera       = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	idxJawa           = []int{10, 11, 12, 13, 14, 15}
	idxBaliNusra      = []int{16, 17, 18}
	idxKalimantan     = []int{19, 20, 21, 22, 23}
	idxSulawesi       = []int{24, 25, 26, 27, 28, 29}
	idxMalukuPapua    = []int{30, 31, 32, 33}
	idxSumateraJawa   = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	idxBaliNusraTimur = []int{16, 17, 18, 30, 31, 32, 33}
)

func listPresets() []PresetInfo {
	return []PresetInfo{
		{ID: "bps-nasional", Name: "Nasional — 34 Provinsi (BPS 2022)", Size: 34, PaddedSize: 64, Category: "bps"},
		{ID: "bps-jawa", Name: "Pulau Jawa (6 Provinsi)", Size: 6, PaddedSize: 8, Category: "bps"},
		{ID: "bps-sumatera", Name: "Pulau Sumatera (10 Provinsi)", Size: 10, PaddedSize: 16, Category: "bps"},
		{ID: "bps-jawa-sumatera", Name: "Sumatera & Jawa (16 Provinsi)", Size: 16, PaddedSize: 16, Category: "bps"},
		{ID: "bps-kalimantan", Name: "Pulau Kalimantan (5 Provinsi)", Size: 5, PaddedSize: 8, Category: "bps"},
		{ID: "bps-sulawesi", Name: "Pulau Sulawesi (6 Provinsi)", Size: 6, PaddedSize: 8, Category: "bps"},
		{ID: "bps-timur", Name: "Bali, Nusra, Maluku & Papua (7 Provinsi)", Size: 7, PaddedSize: 8, Category: "bps"},
		{ID: "bps-6-pulau", Name: "Agregasi 6 Wilayah Pulau Besar", Size: 6, PaddedSize: 8, Category: "bps"},
		{ID: "bps-scale-128", Name: "Skala 128 Zona (Disagregasi BPS 2022)", Size: 128, PaddedSize: 128, Category: "scale"},
		{ID: "bps-scale-256", Name: "Skala 256 Zona (Disagregasi BPS 2022)", Size: 256, PaddedSize: 256, Category: "scale"},
		{ID: "bps-scale-512", Name: "Skala 512 Zona (Disagregasi BPS 2022)", Size: 512, PaddedSize: 512, Category: "scale"},
	}
}

func getPreset(id string) (*Dataset, error) {
	switch id {
	case "", "bps-nasional":
		return buildNasionalBPS2022(), nil
	case "bps-jawa":
		return buildProvinceSubset("bps-jawa", "Pulau Jawa (6 Provinsi)", idxJawa), nil
	case "bps-sumatera":
		return buildProvinceSubset("bps-sumatera", "Pulau Sumatera (10 Provinsi)", idxSumatera), nil
	case "bps-jawa-sumatera":
		return buildProvinceSubset("bps-jawa-sumatera", "Sumatera & Jawa (16 Provinsi)", idxSumateraJawa), nil
	case "bps-kalimantan":
		return buildProvinceSubset("bps-kalimantan", "Pulau Kalimantan (5 Provinsi)", idxKalimantan), nil
	case "bps-sulawesi":
		return buildProvinceSubset("bps-sulawesi", "Pulau Sulawesi (6 Provinsi)", idxSulawesi), nil
	case "bps-timur":
		return buildProvinceSubset("bps-timur", "Bali, Nusra, Maluku & Papua (7 Provinsi)", idxBaliNusraTimur), nil
	case "bps-6-pulau":
		return buildSixIslandsBPS2022(), nil
	case "bps-scale-128":
		return disaggregateBPS2022(128), nil
	case "bps-scale-256":
		return disaggregateBPS2022(256), nil
	case "bps-scale-512":
		return disaggregateBPS2022(512), nil
	default:
		return nil, fmt.Errorf("preset '%s' tidak ditemukan", id)
	}
}

func buildNasionalBPS2022() *Dataset {
	n := len(bps2022Provinces)
	regions := make([]string, n)
	copy(regions, bps2022Provinces)

	raw := NewMatrix(n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			raw[i][j] = bps2022OriginDest[i][j]
		}
	}
	return &Dataset{
		ID:        "bps-nasional",
		Name:      "Nasional — 34 Provinsi (BPS 2022)",
		Regions:   regions,
		RawMatrix: raw,
	}
}

func buildProvinceSubset(id, name string, indices []int) *Dataset {
	n := len(indices)
	regions := make([]string, n)
	raw := NewMatrix(n)
	for i, src := range indices {
		regions[i] = bps2022Provinces[src]
		for j, dst := range indices {
			raw[i][j] = bps2022OriginDest[src][dst]
		}
	}
	return &Dataset{ID: id, Name: name, Regions: regions, RawMatrix: raw}
}

func buildSixIslandsBPS2022() *Dataset {
	groups := []struct {
		name    string
		indices []int
	}{
		{"Sumatera", idxSumatera},
		{"Jawa", idxJawa},
		{"Bali & Nusa Tenggara", idxBaliNusra},
		{"Kalimantan", idxKalimantan},
		{"Sulawesi", idxSulawesi},
		{"Maluku & Papua", idxMalukuPapua},
	}

	n := len(groups)
	regions := make([]string, n)
	raw := NewMatrix(n)
	for i, gi := range groups {
		regions[i] = gi.name
		for j, gj := range groups {
			var sum float64
			for _, src := range gi.indices {
				for _, dst := range gj.indices {
					sum += bps2022OriginDest[src][dst]
				}
			}
			raw[i][j] = sum
		}
	}
	return &Dataset{
		ID:        "bps-6-pulau",
		Name:      "Agregasi 6 Wilayah Pulau Besar",
		Regions:   regions,
		RawMatrix: raw,
	}
}

// disaggregateBPS2022 memecah 34 provinsi BPS 2022 secara proporsional ke targetN zona
// (128, 256, atau 512) untuk pengujian skalabilitas sambil menjaga total nasional 11.557.321 jiwa.
func disaggregateBPS2022(targetN int) *Dataset {
	const numProv = 34
	if targetN <= numProv {
		return buildNasionalBPS2022()
	}

	provPop := make([]float64, numProv)
	var totalPop float64
	for i := 0; i < numProv; i++ {
		for j := 0; j < numProv; j++ {
			provPop[i] += bps2022OriginDest[i][j]
		}
		totalPop += provPop[i]
	}

	zoneCounts := make([]int, numProv)
	type remItem struct {
		prov int
		rem  float64
	}
	remainders := make([]remItem, numProv)
	remaining := targetN - numProv
	used := 0
	for i := 0; i < numProv; i++ {
		zoneCounts[i] = 1
		exact := (provPop[i] / totalPop) * float64(remaining)
		extra := int(math.Floor(exact))
		zoneCounts[i] += extra
		used += extra
		remainders[i] = remItem{prov: i, rem: exact - float64(extra)}
	}
	sort.Slice(remainders, func(a, b int) bool {
		if remainders[a].rem == remainders[b].rem {
			return remainders[a].prov < remainders[b].prov
		}
		return remainders[a].rem > remainders[b].rem
	})
	for k := 0; k < remaining-used; k++ {
		zoneCounts[remainders[k].prov]++
	}

	rng := rand.New(rand.NewSource(int64(2022000 + targetN)))
	regions := make([]string, targetN)
	zoneStart := make([]int, numProv)
	zoneWeight := make([][]float64, numProv)

	cursor := 0
	for p := 0; p < numProv; p++ {
		zoneStart[p] = cursor
		cnt := zoneCounts[p]
		weights := make([]float64, cnt)
		var wSum float64
		for z := 0; z < cnt; z++ {
			if cnt == 1 {
				regions[cursor] = bps2022Provinces[p]
				weights[z] = 1.0
			} else {
				regions[cursor] = fmt.Sprintf("%s — Zona %d", bps2022Provinces[p], z+1)
				weights[z] = 0.75 + rng.Float64()*0.50
			}
			wSum += weights[z]
			cursor++
		}
		for z := 0; z < cnt; z++ {
			weights[z] /= wSum
		}
		zoneWeight[p] = weights
	}

	raw := NewMatrix(targetN)
	for p := 0; p < numProv; p++ {
		cntP, startP := zoneCounts[p], zoneStart[p]
		for q := 0; q < numProv; q++ {
			flow := bps2022OriginDest[p][q]
			if flow == 0 {
				continue
			}
			cntQ, startQ := zoneCounts[q], zoneStart[q]

			if p == q {
				for zi := 0; zi < cntP; zi++ {
					rowFlow := flow * zoneWeight[p][zi]
					if cntP == 1 {
						raw[startP][startP] = rowFlow
						continue
					}
					raw[startP+zi][startP+zi] = rowFlow * 0.78
					otherFlow := rowFlow * 0.22
					otherSum := 1.0 - zoneWeight[p][zi]
					for zj := 0; zj < cntP; zj++ {
						if zi != zj {
							raw[startP+zi][startP+zj] = otherFlow * (zoneWeight[p][zj] / otherSum)
						}
					}
				}
			} else {
				for zi := 0; zi < cntP; zi++ {
					for zj := 0; zj < cntQ; zj++ {
						raw[startP+zi][startQ+zj] = flow * zoneWeight[p][zi] * zoneWeight[q][zj]
					}
				}
			}
		}
	}

	return &Dataset{
		ID:        fmt.Sprintf("bps-scale-%d", targetN),
		Name:      fmt.Sprintf("Skala %d Zona (Disagregasi BPS 2022)", targetN),
		Regions:   regions,
		RawMatrix: raw,
	}
}
