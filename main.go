package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Binary Search Iteratif, Kompleksitas Waktu: O(log n), Ruang: O(1)
func binarySearchIteratif(data []string, target string) int {
	low := 0
	high := len(data) - 1

	for low <= high {
		mid := (low + high) / 2
		if data[mid] == target {
			return mid
		} else if data[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

// Binary Search Rekursif, Kompleksitas Waktu: O(log n), Ruang: O(log n)
func binarySearchRekursif(data []string, target string, low int, high int) int {
	if low > high {
		return -1
	}

	mid := (low + high) / 2
	if data[mid] == target {
		return mid
	} else if data[mid] < target {
		return binarySearchRekursif(data, target, mid+1, high)
	} else {
		return binarySearchRekursif(data, target, low, mid-1)
	}
}

// 2. MEMBACA DATASET CSV & MENGUKUR RUNNING TIME
var daftarJudul []string

func bacaCSV(namaFile string) ([]string, error) {
	file, err := os.Open(namaFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}

	kolomJudul := -1
	for i, namaKolom := range header {
		bersih := strings.ToLower(strings.TrimSpace(namaKolom))
		if bersih == "title" || bersih == "judul" {
			kolomJudul = i
			break
		}
	}
	if kolomJudul == -1 {
		return nil, fmt.Errorf("kolom 'title' atau 'Judul' tidak ditemukan")
	}

	var hasil []string
	for {
		baris, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil || kolomJudul >= len(baris) {
			continue
		}
		judul := strings.ToLower(strings.TrimSpace(baris[kolomJudul]))
		if judul != "" {
			hasil = append(hasil, judul)
		}
	}

	// Urutkan data sekali di awal (syarat Binary Search)
	sort.Strings(hasil)
	return hasil, nil
}

type HasilUji struct {
	N           int
	AdaIteratif bool
	AdaRekursif bool
	IteratifNs  float64
	RekursifNs  float64
}

func ukurRunningTime(n int, algoritma string) HasilUji {
	subData := daftarJudul[:n]
	target := "zzzzz_judul_tidak_ditemukan" // Kasus terburuk (worst case)
	ulang := 10000                          // Diulang agar waktu terbaca akurat

	hasil := HasilUji{N: n}

	if algoritma == "iteratif" || algoritma == "keduanya" {
		mulai := time.Now()
		for i := 0; i < ulang; i++ {
			_ = binarySearchIteratif(subData, target)
		}
		durasi := time.Since(mulai)
		hasil.AdaIteratif = true
		hasil.IteratifNs = float64(durasi.Nanoseconds()) / float64(ulang)
	}

	if algoritma == "rekursif" || algoritma == "keduanya" {
		mulai := time.Now()
		for i := 0; i < ulang; i++ {
			_ = binarySearchRekursif(subData, target, 0, len(subData)-1)
		}
		durasi := time.Since(mulai)
		hasil.AdaRekursif = true
		hasil.RekursifNs = float64(durasi.Nanoseconds()) / float64(ulang)
	}

	return hasil
}

type DataHalaman struct {
	TotalData    int
	Algoritma    string
	InputN       string
	Hasil        []HasilUji
	LabelJSON    template.JS
	IteratifJSON template.JS
	RekursifJSON template.JS
	TampilIter   bool
	TampilRek    bool
	PesanErr     string
}

var tmpl = template.Must(template.New("index").Parse(halamanHTML))

func handleHalaman(w http.ResponseWriter, r *http.Request) {
	data := DataHalaman{
		TotalData: len(daftarJudul),
		Algoritma: "keduanya",
		InputN:    "1, 10, 20, 50, 100, 500, 1000, 5000, 10000",
	}

	if r.Method == http.MethodPost {
		data.Algoritma = r.FormValue("algoritma")
		data.InputN = strings.TrimSpace(r.FormValue("input_n"))

		if data.Algoritma != "iteratif" && data.Algoritma != "rekursif" && data.Algoritma != "keduanya" {
			data.Algoritma = "keduanya"
		}

		bagian := strings.Split(data.InputN, ",")
		var ukuranN []int
		for _, teks := range bagian {
			teks = strings.TrimSpace(teks)
			if teks == "" {
				continue
			}
			n, err := strconv.Atoi(teks)
			if err != nil || n <= 0 || n > len(daftarJudul) {
				data.PesanErr = fmt.Sprintf("Input '%s' tidak valid. Masukkan angka 1 sampai %d.", teks, len(daftarJudul))
				break
			}
			ukuranN = append(ukuranN, n)
		}

		if data.PesanErr == "" && len(ukuranN) == 0 {
			data.PesanErr = "Masukkan minimal satu ukuran input n."
		}

		if data.PesanErr == "" {
			sort.Ints(ukuranN)
			var labels []int
			var iterVals []float64
			var rekVals []float64

			for _, n := range ukuranN {
				h := ukurRunningTime(n, data.Algoritma)
				data.Hasil = append(data.Hasil, h)
				labels = append(labels, h.N)
				if h.AdaIteratif {
					data.TampilIter = true
					iterVals = append(iterVals, h.IteratifNs)
				}
				if h.AdaRekursif {
					data.TampilRek = true
					rekVals = append(rekVals, h.RekursifNs)
				}
			}

			bLabel, _ := json.Marshal(labels)
			bIter, _ := json.Marshal(iterVals)
			bRek, _ := json.Marshal(rekVals)
			data.LabelJSON = template.JS(bLabel)
			data.IteratifJSON = template.JS(bIter)
			data.RekursifJSON = template.JS(bRek)
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = tmpl.Execute(w, data)
}

func main() {
	var err error
	daftarJudul, err = bacaCSV("indonesian-news-title.csv")
	if err != nil {
		log.Fatalf("Gagal membaca CSV: %v", err)
	}
	fmt.Printf("Dataset berhasil dimuat: %d judul berita.\n", len(daftarJudul))
	fmt.Println("Buka aplikasi di: http://localhost:8080")

	http.HandleFunc("/", handleHalaman)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

const halamanHTML = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Pengujian Binary Search Iteratif vs Rekursif</title>
  <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
  <style>
    body {
      font-family: Arial, sans-serif;
      background: #f5f7fa;
      color: #1f2937;
      margin: 0;
      padding: 24px 16px;
    }
    .container {
      max-width: 860px;
      margin: 0 auto;
      background: #ffffff;
      padding: 24px;
      border-radius: 10px;
      border: 1px solid #d1d5db;
    }
    h1 { font-size: 22px; margin: 0 0 6px; }
    p.info { color: #4b5563; font-size: 14px; margin: 0 0 20px; }
    .form-group { margin-bottom: 14px; }
    label.judul { display: block; font-weight: bold; font-size: 14px; margin-bottom: 6px; }
    .radio-group label { margin-right: 16px; font-size: 14px; cursor: pointer; }
    input[type="text"] {
      width: 100%;
      box-sizing: border-box;
      padding: 9px 10px;
      border: 1px solid #9ca3af;
      border-radius: 6px;
      font-size: 14px;
    }
    button {
      background: #2563eb;
      color: white;
      border: none;
      padding: 10px 20px;
      border-radius: 6px;
      font-size: 14px;
      font-weight: bold;
      cursor: pointer;
    }
    button:hover { background: #1d4ed8; }
    .error {
      background: #fee2e2;
      color: #991b1b;
      padding: 10px 12px;
      border-radius: 6px;
      margin-top: 12px;
      font-size: 14px;
    }
    h2 { font-size: 17px; margin: 26px 0 10px; }
    .chart-box {
      position: relative;
      height: 340px;
      width: 100%;
    }
    table {
      width: 100%;
      border-collapse: collapse;
      font-size: 14px;
    }
    th, td {
      border: 1px solid #d1d5db;
      padding: 8px 12px;
      text-align: right;
    }
    th { background: #f3f4f6; text-align: center; }
    td:first-child { text-align: center; font-weight: bold; }
    .biru { color: #2563eb; font-weight: bold; }
    .merah { color: #dc2626; font-weight: bold; }
  </style>
</head>
<body>
  <div class="container">
    <h1>Perbandingan Running Time: Binary Search Iteratif vs Rekursif</h1>
    <p class="info">Dataset: indonesian-news-title.csv (Total: {{.TotalData}} judul terurut). Kompleksitas: O(log n)</p>

    <form method="POST" action="/">
      <div class="form-group">
        <label class="judul">Pilih Algoritma:</label>
        <div class="radio-group">
          <label><input type="radio" name="algoritma" value="iteratif" {{if eq .Algoritma "iteratif"}}checked{{end}} /> Iteratif</label>
          <label><input type="radio" name="algoritma" value="rekursif" {{if eq .Algoritma "rekursif"}}checked{{end}} /> Rekursif</label>
          <label><input type="radio" name="algoritma" value="keduanya" {{if eq .Algoritma "keduanya"}}checked{{end}} /> Bandingkan Keduanya</label>
        </div>
      </div>

      <div class="form-group">
        <label class="judul" for="input_n">Ukuran Input (n), pisahkan dengan koma:</label>
        <input type="text" id="input_n" name="input_n" value="{{.InputN}}" />
      </div>

      <button type="submit">Jalankan Pengujian</button>
    </form>

    {{if .PesanErr}}
      <div class="error">{{.PesanErr}}</div>
    {{end}}

    {{if .Hasil}}
      <h2>Grafik Perbandingan Running Time</h2>
      <div class="chart-box">
        <canvas id="grafik"></canvas>
      </div>

      <h2>Tabel Perbandingan Running Time</h2>
      <table>
        <thead>
          <tr>
            <th>Ukuran Input (n)</th>
            <th>Iteratif (ns)</th>
            <th>Rekursif (ns)</th>
          </tr>
        </thead>
        <tbody>
          {{range .Hasil}}
          <tr>
            <td>{{.N}}</td>
            <td class="biru">{{if .AdaIteratif}}{{printf "%.1f" .IteratifNs}}{{else}}-{{end}}</td>
            <td class="merah">{{if .AdaRekursif}}{{printf "%.1f" .RekursifNs}}{{else}}-{{end}}</td>
          </tr>
          {{end}}
        </tbody>
      </table>

      <script>
        const labels = {{.LabelJSON}};
        const datasets = [];

        {{if .TampilIter}}
        datasets.push({
          label: 'Iteratif (ns)',
          data: {{.IteratifJSON}},
          borderColor: '#2563eb',
          backgroundColor: '#2563eb',
          borderWidth: 2,
          tension: 0.1
        });
        {{end}}

        {{if .TampilRek}}
        datasets.push({
          label: 'Rekursif (ns)',
          data: {{.RekursifJSON}},
          borderColor: '#dc2626',
          backgroundColor: '#dc2626',
          borderWidth: 2,
          tension: 0.1
        });
        {{end}}

        new Chart(document.getElementById('grafik'), {
          type: 'line',
          data: { labels: labels, datasets: datasets },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            scales: {
              x: { title: { display: true, text: 'Ukuran Input (n)' } },
              y: { beginAtZero: true, title: { display: true, text: 'Running Time (ns)' } }
            }
          }
        });
      </script>
    {{end}}
  </div>
</body>
</html>`
