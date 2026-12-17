package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 10200

type StationIn struct {
	Name string  `json:"name"`
	PM25 float64 `json:"pm25"`
	PM10 float64 `json:"pm10"`
	O3   float64 `json:"o3"`
	NO2  float64 `json:"no2"`
}
type Input struct {
	Stations []StationIn `json:"stations"`
}
type Station struct {
	Name     string  `json:"name"`
	AQI      int     `json:"aqi"`
	Category string  `json:"category"`
	Dominant string  `json:"dominant"`
	PM25     float64 `json:"pm25"`
	PM10     float64 `json:"pm10"`
	O3       float64 `json:"o3"`
	NO2      float64 `json:"no2"`
}
type Report struct {
	Date         string    `json:"date"`
	Stations     []Station `json:"stations"`
	Alerts       []string  `json:"alerts"`
	WorstStation string    `json:"worst_station"`
	AverageAQI   float64   `json:"average_aqi"`
}

// subIndex: simplified EPA-style piecewise linear breakpoints.
func subIndex(v float64, bp [][2]float64) int {
	if v <= 0 {
		return 0
	}
	for i := 1; i < len(bp); i++ {
		if v <= bp[i][0] {
			lo, hi := bp[i-1], bp[i]
			return int(math.Round(lo[1] + (v-lo[0])*(hi[1]-lo[1])/(hi[0]-lo[0])))
		}
	}
	return 500
}

var (
	bpPM25 = [][2]float64{{0, 0}, {12, 50}, {35.4, 100}, {55.4, 150}, {150.4, 200}, {250.4, 300}, {500.4, 500}}
	bpPM10 = [][2]float64{{0, 0}, {54, 50}, {154, 100}, {254, 150}, {354, 200}, {424, 300}, {604, 500}}
	bpO3   = [][2]float64{{0, 0}, {54, 50}, {70, 100}, {85, 150}, {105, 200}, {200, 300}, {604, 500}}
	bpNO2  = [][2]float64{{0, 0}, {53, 50}, {100, 100}, {360, 150}, {649, 200}, {1249, 300}, {2049, 500}}
)

func category(aqi int) string {
	switch {
	case aqi <= 50:
		return "Good"
	case aqi <= 100:
		return "Moderate"
	case aqi <= 150:
		return "Unhealthy for sensitive groups"
	case aqi <= 200:
		return "Unhealthy"
	case aqi <= 300:
		return "Very unhealthy"
	default:
		return "Hazardous"
	}
}

func analyze(in Input) (Report, error) {
	if len(in.Stations) == 0 {
		return Report{}, fmt.Errorf("stations must not be empty")
	}
	rep := Report{Date: "2026-12-17", Alerts: []string{}}
	total := 0
	for _, s := range in.Stations {
		if strings.TrimSpace(s.Name) == "" || s.PM25 < 0 || s.PM10 < 0 || s.O3 < 0 || s.NO2 < 0 {
			return Report{}, fmt.Errorf("invalid station %q", s.Name)
		}
		subs := []struct {
			name string
			aqi  int
		}{{"PM2.5", subIndex(s.PM25, bpPM25)}, {"PM10", subIndex(s.PM10, bpPM10)}, {"O3", subIndex(s.O3, bpO3)}, {"NO2", subIndex(s.NO2, bpNO2)}}
		best := subs[0]
		for _, x := range subs[1:] {
			if x.aqi > best.aqi {
				best = x
			}
		}
		st := Station{Name: s.Name, AQI: best.aqi, Category: category(best.aqi), Dominant: best.name, PM25: s.PM25, PM10: s.PM10, O3: s.O3, NO2: s.NO2}
		rep.Stations = append(rep.Stations, st)
		total += best.aqi
		if best.aqi >= 101 {
			rep.Alerts = append(rep.Alerts, fmt.Sprintf("%s AQI %d (%s, dominant %s)", s.Name, best.aqi, st.Category, best.name))
		}
	}
	sort.Slice(rep.Stations, func(i, j int) bool { return rep.Stations[i].AQI > rep.Stations[j].AQI })
	rep.WorstStation = rep.Stations[0].Name
	rep.AverageAQI = math.Round(float64(total)/float64(len(rep.Stations))*10) / 10
	if len(rep.Alerts) == 0 {
		rep.Alerts = []string{"No station above AQI 100."}
	}
	return rep, nil
}

func demoInput() Input {
	return Input{Stations: []StationIn{
		{"Riverside", 18.2, 42, 61, 38}, {"Downtown", 47.5, 88, 74, 92},
		{"Hillcrest", 9.4, 21, 88, 17}, {"Portside", 71.0, 132, 55, 64},
	}}
}

func graficoSVG() string {
	rep, _ := analyze(demoInput())
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 420" font-family="sans-serif">` + "\n")
	b.WriteString(`<rect width="800" height="420" fill="#070b14"/><text x="40" y="48" font-size="26" font-weight="bold" fill="#e8eef7">ARA 1020 — AQI by station</text>` + "\n")
	for i, s := range rep.Stations {
		y := 90 + i*76
		w := s.AQI * 560 / 200
		if w > 560 {
			w = 560
		}
		fmt.Fprintf(&b, `<text x="40" y="%d" font-size="17" fill="#a9b7c9">%s</text><rect x="40" y="%d" width="560" height="22" rx="11" fill="#ffffff22"/><rect x="40" y="%d" width="%d" height="22" rx="11" fill="#67e8f9"/><text x="620" y="%d" font-size="22" font-weight="bold" fill="#67e8f9">%d</text>`+"\n", y, s.Name, y+10, y+10, w, y+28, s.AQI)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "agente": "ara1020", "porta": portaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		rep, _ := analyze(demoInput())
		writeJSON(w, rep)
	})
	mux.HandleFunc("/api/monitor", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		var in Input
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		rep, err := analyze(in)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, rep)
	})
	return mux
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1020 " + versao)
	case "--help", "help":
		fmt.Println("ARA 1020 Air Quality Monitor\nUsage: ara1020 demo|monitor <file.json>|grafico [path]|serve|--version")
	case "demo":
		rep, _ := analyze(demoInput())
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(rep)
	case "monitor":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1020 monitor <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		rep, err := analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(rep)
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(path)
	case "serve":
		fmt.Printf("ARA 1020 at http://127.0.0.1:%d\n", portaPadrao)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", portaPadrao), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command: "+cmd)
		os.Exit(2)
	}
}
