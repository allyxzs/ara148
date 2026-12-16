package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requisitar(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, rota, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestPaginaAneisSemCDN(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"ARA 148", "Saúde Preventiva", "aneis",
		"não diagnostica nem prescreve", "/api/avaliar"} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(corpo, "https://") || strings.Contains(corpo, "http://") {
		t.Fatal("página com URL externa (CDN?)")
	}
}

func TestHealthEDemo(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/api/health", "")
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara148" ||
		health["porta"] != float64(1480) {
		t.Fatalf("health inesperado: %v", health)
	}
	rec = requisitar(t, http.MethodGet, "/api/demo", "")
	var d Avaliacao
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.PontuacaoGeral != 70 {
		t.Fatalf("demo geral = %d", d.PontuacaoGeral)
	}
}

func TestPostAvaliarEErros(t *testing.T) {
	rec := requisitar(t, http.MethodPost, "/api/avaliar",
		`{"idade":60,"sexo_biologico":"feminino","sono_horas":7.5,`+
			`"movimento_minutos_semana":150,"agua_litros_dia":2,`+
			`"porcoes_vegetais_dia":5,"ultimo_checkup_meses":6,`+
			`"vacinas_em_dia":true,"nao_fuma":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "mamografia") {
		t.Fatal("lembrete de mamografia ausente aos 60")
	}
	rec = requisitar(t, http.MethodPost, "/api/avaliar", `{"idade":9}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("idade inválida deveria dar 400, deu %d", rec.Code)
	}
	rec = requisitar(t, http.MethodGet, "/api/avaliar", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET no POST deveria dar 405, deu %d", rec.Code)
	}
	rec = requisitar(t, http.MethodGet, "/nada", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida deveria dar 404, deu %d", rec.Code)
	}
}
