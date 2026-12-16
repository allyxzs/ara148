package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func responderJSON(w http.ResponseWriter, status int, dados any) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, http.StatusNotFound,
				map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(paginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara148", "porta": portaPadrao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, demo())
	})
	mux.HandleFunc("/api/avaliar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed,
				map[string]string{"erro": "use POST"})
			return
		}
		var p Perfil
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := dec.Decode(&p); err != nil {
			responderJSON(w, http.StatusBadRequest,
				map[string]string{"erro": "corpo não é JSON válido"})
			return
		}
		a, err := avaliar(p)
		if err != nil {
			responderJSON(w, http.StatusBadRequest,
				map[string]string{"erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, a)
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 148 Saúde Preventiva em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
