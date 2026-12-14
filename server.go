package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]any{"ok": false, "erro": msg})
}

func metodoNaoPermitido(w http.ResponseWriter, permitido string) {
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "método não permitido; use "+permitido)
}

// novoMux monta as rotas. Separado de servir() para os testes com httptest.
func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, http.StatusNotFound, "rota não encontrada: "+r.URL.Path)
			return
		}
		if r.Method != http.MethodGet {
			metodoNaoPermitido(w, "GET")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, paginaQuadro)
	})
	mux.HandleFunc("/api/saude", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			metodoNaoPermitido(w, "GET")
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "492 Treino", "versao": versao, "porta": 4920,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			metodoNaoPermitido(w, "GET")
			return
		}
		entrada := DemoEntrada()
		a, err := Analisar(entrada)
		if err != nil {
			erroJSON(w, http.StatusInternalServerError, err.Error())
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "registros": entrada.Registros, "analise": a,
		})
	})
	mux.HandleFunc("/api/analise", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			metodoNaoPermitido(w, "POST")
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			erroJSON(w, http.StatusBadRequest, "não consegui ler o corpo")
			return
		}
		var e Entrada
		if err := json.Unmarshal(corpo, &e); err != nil {
			var lista []Registro
			if err2 := json.Unmarshal(corpo, &lista); err2 != nil {
				erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
				return
			}
			e.Registros = lista
		}
		a, err := Analisar(e)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "analise": a})
	})
	return mux
}

func servir() {
	endereco := "127.0.0.1:4920"
	fmt.Printf("492 Treino no quadro: http://%s  (só nesta máquina; Ctrl+C para apagar o giz)\n", endereco)
	srv := &http.Server{Addr: endereco, Handler: novoMux()}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "erro ao servir:", err)
		os.Exit(1)
	}
}
