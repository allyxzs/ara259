package main

import (
	"strings"
	"testing"
)

func TestPartyEquilibradaPorPresenca(t *testing.T) {
	a := demo()
	if len(a.Party) != 10 || len(a.Reservas) != 4 {
		t.Fatalf("party=%d reservas=%d, esperado 10/4", len(a.Party), len(a.Reservas))
	}
	contagem := map[string]int{}
	for _, m := range a.Party {
		contagem[m.Classe]++
	}
	for classe, vagas := range composicaoRaid {
		if contagem[classe] != vagas {
			t.Fatalf("classe %s com %d na party, esperado %d", classe, contagem[classe], vagas)
		}
	}
	// NovatoLeo (presença 20%) fica de fora e gera alerta de sumido
	for _, m := range a.Party {
		if m.Nick == "NovatoLeo" {
			t.Fatal("NovatoLeo não deveria estar na party")
		}
	}
	achou := false
	for _, alerta := range a.Alertas {
		if strings.Contains(alerta, "NovatoLeo") {
			achou = true
		}
	}
	if !achou {
		t.Fatal("esperava alerta de presença baixa do NovatoLeo")
	}
}

func TestCalendarioEProntidao(t *testing.T) {
	a := demo()
	if a.Eventos[0].Data != "2026-12-17" {
		t.Fatalf("eventos fora de ordem: %s primeiro", a.Eventos[0].Data)
	}
	// raid nível 58+: aptos são poucos, não fecha 10 vagas
	ultimo := a.Eventos[len(a.Eventos)-1]
	if ultimo.Pronto {
		t.Fatalf("raid final não deveria estar pronta (%d aptos)", ultimo.Aptos)
	}
}

func TestClasseInvalidaEFaltaDeClasse(t *testing.T) {
	_, err := analisar(Entrada{Membros: []Membro{{Nick: "X", Classe: "bardo", Nivel: 1}}})
	if err == nil {
		t.Fatal("classe inválida deveria dar erro")
	}
	a, err := analisar(Entrada{Guilda: "Solo", Membros: []Membro{
		{Nick: "Sozinho", Classe: "dano", Nivel: 10, Presencas: 1, TotalEventos: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	achou := false
	for _, alerta := range a.Alertas {
		if strings.Contains(alerta, "tanque") {
			achou = true
		}
	}
	if !achou {
		t.Fatal("esperava alerta de falta de tanque")
	}
}

func TestMascaramento(t *testing.T) {
	if strings.Contains(mascarar("token=abc123segredo"), "abc123segredo") {
		t.Fatal("segredo vazou")
	}
	if !strings.Contains(mascarar("Bearer abcdefghij"), "••••") {
		t.Fatal("Bearer deveria ser mascarado")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if formatar(demo()) != formatar(demo()) {
		t.Fatal("demo não determinística")
	}
	g1, g2 := graficoSVG(demo()), graficoSVG(demo())
	if g1 != g2 || !strings.Contains(g1, "curandeiro") {
		t.Fatal("gráfico não determinístico ou incompleto")
	}
}
