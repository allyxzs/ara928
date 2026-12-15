package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// Sobe o servidor de verdade numa porta própria do teste.
func TestServidorHealthEEvoluir(t *testing.T) {
	go func() { _ = Servir(19280) }()
	base := "http://127.0.0.1:19280"
	var resp *http.Response
	var err error
	for i := 0; i < 50; i++ {
		resp, err = http.Get(base + "/api/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			break
		}
	}
	if err != nil || resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health não respondeu: %v", err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if health["agente"] != "ara928" || health["ok"] != true {
		t.Errorf("health inesperado: %v", health)
	}

	resp, err = http.Post(base+"/api/evoluir", "application/json",
		strings.NewReader(`{"ambiente":"deserto","populacao":30,"geracoes":10,"seed":7}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var res Resultado
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.Ambiente != "deserto" || len(res.Historico) != 11 || res.Campeao.Fitness <= 0 {
		t.Errorf("resultado inesperado: %+v", res)
	}

	// Página inicial é o terrário.
	resp2, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	buf := make([]byte, 8192)
	n, _ := resp2.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "terrário") {
		t.Error("página inicial sem o terrário")
	}
}
