package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoEPagina(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara259" || health["porta"] != float64(2590) {
		t.Fatalf("health inesperado: %v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var a Analise
	json.NewDecoder(resp.Body).Decode(&a)
	resp.Body.Close()
	if len(a.Party) != 10 {
		t.Fatalf("demo com party de %d", len(a.Party))
	}
	resp, err = http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 8192)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	if !strings.Contains(string(corpo[:n]), "Games em Comunidade") {
		t.Fatal("página sem o título")
	}
}

func TestPostMontar(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	entrada, _ := json.Marshal(demoEntrada())
	resp, err := http.Post(srv.URL+"/api/montar", "application/json", strings.NewReader(string(entrada)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var a Analise
	if err := json.NewDecoder(resp.Body).Decode(&a); err != nil {
		t.Fatal(err)
	}
	if a.TotalMembros != 14 || len(a.Eventos) != 3 {
		t.Fatalf("análise inesperada: %d membros, %d eventos", a.TotalMembros, len(a.Eventos))
	}
	resp2, err := http.Post(srv.URL+"/api/montar", "application/json", strings.NewReader("{quebrado"))
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusBadRequest {
		t.Fatalf("JSON quebrado deveria dar 400, deu %d", resp2.StatusCode)
	}
}
