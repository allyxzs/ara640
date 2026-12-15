package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, rota, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara640" || corpo["porta"] != float64(6400) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestPaginaTorre(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("página: %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"torre de controle", "QUADRO DE VOOS", "Marina", "pista", "/api/rotear"} {
		if !strings.Contains(html, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("faltou Cache-Control: no-store")
	}
}

func TestAPIDemoERotear(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total_emails":8`) {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
	corpo := `{"regras":[{"id":"r1","nome":"Faturas","palavras":["fatura"],"pessoa":"Marina","pasta":"Financeiro","prioridade":"media"}],` +
		`"emails":[{"id":"e1","remetente":"a@b.com","assunto":"Fatura aberta"}]}`
	rec = pedir(t, "POST", "/api/rotear", corpo)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"pessoa":"Marina"`) {
		t.Fatalf("rotear: %d %s", rec.Code, rec.Body.String())
	}
}

func TestAPIErros(t *testing.T) {
	if rec := pedir(t, "POST", "/api/rotear", "{quebrado"); rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON quebrado deveria dar 400: %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/rotear", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET em /api/rotear deveria dar 405: %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/nada", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida deveria dar 404: %d", rec.Code)
	}
}
