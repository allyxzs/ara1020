package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestAnalyzeDemo(t *testing.T) {
	rep, err := analyze(demoInput())
	if err != nil || len(rep.Stations) != 4 || rep.WorstStation == "" {
		t.Fatalf("demo: %+v %v", rep, err)
	}
	if rep.Stations[0].AQI < rep.Stations[3].AQI {
		t.Fatal("not sorted desc")
	}
}
func TestCategoriesAndAlerts(t *testing.T) {
	if category(40) != "Good" || category(132) != "Unhealthy for sensitive groups" || category(320) != "Hazardous" {
		t.Fatal("categories")
	}
	rep, _ := analyze(Input{Stations: []StationIn{{"X", 60, 10, 10, 10}}})
	if len(rep.Alerts) != 1 || !strings.Contains(rep.Alerts[0], "X") {
		t.Fatalf("alerts %v", rep.Alerts)
	}
}
func TestInvalid(t *testing.T) {
	if _, err := analyze(Input{}); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := analyze(Input{Stations: []StationIn{{"X", -1, 0, 0, 0}}}); err == nil {
		t.Fatal("negative should fail")
	}
}
func TestSubIndex(t *testing.T) {
	if subIndex(12, bpPM25) != 50 || subIndex(35.4, bpPM25) != 100 || subIndex(0, bpPM25) != 0 {
		t.Fatal("breakpoints")
	}
}
func TestHealthAndDemoAPI(t *testing.T) {
	for _, p := range []string{"/api/health", "/api/demo"} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code != 200 {
			t.Fatalf("%s %d", p, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/monitor", strings.NewReader(`{"stations":[{"name":"A","pm25":20,"pm10":30,"o3":40,"no2":20}]}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"aqi"`) {
		t.Fatalf("post %d %s", rec.Code, rec.Body.String())
	}
}
func TestTrilingual(t *testing.T) {
	for _, s := range []string{"localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `"en":`, `"pt":`, `"es":`} {
		if !strings.Contains(pagina, s) {
			t.Fatalf("missing %s", s)
		}
	}
	// same i18n keys in en/pt/es
	start := strings.Index(pagina, "const I18N=") + len("const I18N=")
	end := strings.Index(pagina[start:], ";\n")
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(pagina[start:start+end]), &dict); err != nil {
		t.Fatal(err)
	}
	for k := range dict["en"] {
		if _, ok := dict["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := dict["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	if len(dict["en"]) != len(dict["pt"]) || len(dict["en"]) != len(dict["es"]) {
		t.Fatal("key counts differ")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
			t.Fatalf("readme %s %v", f, err)
		}
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "ARA 1020") {
		t.Fatal("grafico")
	}
}
