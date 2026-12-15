package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Servidor da torre de controle: só 127.0.0.1, corpo limitado,
// Cache-Control: no-store. Nenhuma rota acessa rede externa nem
// caixa postal — rotear aqui é só sobre o JSON enviado no corpo.

const maxCorpo = 1 << 20 // 1 MiB

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/rotear", apiRotear)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 640 — torre de controle no ar em http://127.0.0.1:%d (só nesta máquina; Ctrl+C encerra o turno)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"ok": false, "erro": msg})
}

func metodo(w http.ResponseWriter, r *http.Request, permitido string) bool {
	if r.Method == permitido {
		return true
	}
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "use "+permitido+" nesta rota")
	return false
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta torre")
		return
	}
	if !metodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML()))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara640", "porta": portaPadrao,
		"nome": "Roteador de E-mails", "versao": versao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	caixa := caixaDemo()
	rel, err := rotear(caixa)
	if err != nil {
		erroJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "caixa": caixa, "relatorio": rel})
}

func apiRotear(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	dados, err := io.ReadAll(io.LimitReader(r.Body, maxCorpo+1))
	if err != nil || len(dados) > maxCorpo {
		erroJSON(w, http.StatusBadRequest, "corpo inválido ou maior que 1 MiB")
		return
	}
	_, rel, err := rotearJSON(dados)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "relatorio": rel})
}
