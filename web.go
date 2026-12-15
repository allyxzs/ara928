package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func Servir(porta int) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{
			"ok": true, "agente": "ara928", "versao": versao, "porta": portaPadrao,
		})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, Demo())
	})
	mux.HandleFunc("GET /api/ambientes", func(w http.ResponseWriter, r *http.Request) {
		lista := []map[string]any{}
		for _, nome := range nomesAmbientes() {
			amb := ambientes[nome]
			lista = append(lista, map[string]any{
				"nome": amb.Nome, "descricao": amb.Descricao, "ideal": amb.Ideal,
			})
		}
		escreverJSON(w, map[string]any{"ambientes": lista, "tracos": nomesTracos})
	})
	mux.HandleFunc("POST /api/evoluir", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Ambiente  string `json:"ambiente"`
			Populacao int    `json:"populacao"`
			Geracoes  int    `json:"geracoes"`
			Seed      int64  `json:"seed"`
		}
		pedido.Ambiente, pedido.Populacao, pedido.Geracoes, pedido.Seed = "floresta", 60, 40, 42
		if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
			erroJSON(w, "corpo JSON inválido")
			return
		}
		res, err := Evoluir(pedido.Ambiente, pedido.Populacao, pedido.Geracoes, pedido.Seed)
		if err != nil {
			erroJSON(w, err.Error())
			return
		}
		escreverJSON(w, res)
	})
	fmt.Printf("ARA 928 — Vida Artificial em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), mux)
}

func escreverJSON(w http.ResponseWriter, valor any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, mensagem string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"erro": mensagem})
}
