package main

// Núcleo do ARA 259 — Games em Comunidade.
// Clãs, guildas e eventos de jogadores, tudo local: membros por classe,
// party de raid equilibrada por presença/nível e calendário de eventos
// com prontidão calculada. Sem rede, só biblioteca padrão.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	versao = "1.0.0"
	agente = "ara259"
	porta  = 2590
)

// Composição ideal da raid de 10 (fictícia, ajustável no código).
var composicaoRaid = map[string]int{
	"tanque": 2, "curandeiro": 2, "suporte": 1, "dano": 5,
}

var ordemClasses = []string{"tanque", "curandeiro", "suporte", "dano"}

type Membro struct {
	Nick         string `json:"nick"`
	Classe       string `json:"classe"`
	Nivel        int    `json:"nivel"`
	Presencas    int    `json:"presencas"`
	TotalEventos int    `json:"total_eventos"`
}

type Evento struct {
	Titulo      string `json:"titulo"`
	Tipo        string `json:"tipo"`
	Data        string `json:"data"`
	Hora        string `json:"hora"`
	MinimoNivel int    `json:"minimo_nivel"`
	Vagas       int    `json:"vagas"`
}

type Entrada struct {
	Guilda  string   `json:"guilda"`
	Membros []Membro `json:"membros"`
	Eventos []Evento `json:"eventos"`
}

type MembroResumo struct {
	Nick     string  `json:"nick"`
	Classe   string  `json:"classe"`
	Nivel    int     `json:"nivel"`
	Presenca float64 `json:"presenca_percentual"`
	NaParty  bool    `json:"na_party"`
}

type EventoResumo struct {
	Evento
	Aptos  int  `json:"aptos"`
	Pronto bool `json:"pronto"`
}

type Analise struct {
	Guilda        string                    `json:"guilda"`
	PorClasse     map[string][]MembroResumo `json:"por_classe"`
	Party         []MembroResumo            `json:"party"`
	Reservas      []MembroResumo            `json:"reservas"`
	Eventos       []EventoResumo            `json:"eventos"`
	TotalMembros  int                       `json:"total_membros"`
	NivelMedio    float64                   `json:"nivel_medio"`
	PresencaMedia float64                   `json:"presenca_media_percentual"`
	Alertas       []string                  `json:"alertas"`
}

var reSegredo = regexp.MustCompile(`(?i)\b(token|senha|password|secret|api[_-]?key)\s*[:=]\s*\S+|\bBearer\s+\S+|\b[A-Fa-f0-9]{24,}\b`)

// mascarar esconde segredos que apareçam na entrada; nunca ecoa por inteiro.
func mascarar(texto string) string {
	return reSegredo.ReplaceAllStringFunc(texto, func(m string) string {
		if i := strings.IndexAny(m, "=:"); i >= 0 {
			return m[:i] + "=••••"
		}
		return "••••"
	})
}

func presenca(m Membro) float64 {
	if m.TotalEventos <= 0 {
		return 0
	}
	return float64(m.Presencas) * 100 / float64(m.TotalEventos)
}

func analisar(e Entrada) (Analise, error) {
	for _, m := range e.Membros {
		if _, ok := composicaoRaid[m.Classe]; !ok {
			return Analise{}, fmt.Errorf("classe inválida: %q (use tanque, curandeiro, suporte ou dano)", m.Classe)
		}
		if m.Presencas < 0 || m.TotalEventos < 0 || m.Presencas > m.TotalEventos {
			return Analise{}, fmt.Errorf("presenças inválidas para %s", m.Nick)
		}
		if m.Nivel < 0 {
			return Analise{}, fmt.Errorf("nível inválido para %s", m.Nick)
		}
	}
	a := Analise{
		Guilda:    mascarar(e.Guilda),
		PorClasse: map[string][]MembroResumo{},
		Alertas:   []string{},
	}
	if a.Guilda == "" {
		a.Guilda = "Guilda sem nome"
	}
	ordenados := append([]Membro(nil), e.Membros...)
	sort.Slice(ordenados, func(i, j int) bool {
		if presenca(ordenados[i]) != presenca(ordenados[j]) {
			return presenca(ordenados[i]) > presenca(ordenados[j])
		}
		if ordenados[i].Nivel != ordenados[j].Nivel {
			return ordenados[i].Nivel > ordenados[j].Nivel
		}
		return ordenados[i].Nick < ordenados[j].Nick
	})
	naParty := map[string]bool{}
	for _, classe := range ordemClasses {
		vagas := composicaoRaid[classe]
		daClasse := []Membro{}
		for _, m := range ordenados {
			if m.Classe == classe {
				daClasse = append(daClasse, m)
			}
		}
		for i, m := range daClasse {
			resumo := MembroResumo{Nick: mascarar(m.Nick), Classe: classe,
				Nivel: m.Nivel, Presenca: presenca(m), NaParty: i < vagas}
			a.PorClasse[classe] = append(a.PorClasse[classe], resumo)
			if i < vagas {
				a.Party = append(a.Party, resumo)
				naParty[m.Nick] = true
			} else {
				a.Reservas = append(a.Reservas, resumo)
			}
		}
		if len(daClasse) < vagas {
			a.Alertas = append(a.Alertas, fmt.Sprintf(
				"faltam %d jogador(es) de %s para fechar a raid de 10", vagas-len(daClasse), classe))
		} else if len(daClasse) == vagas {
			a.Alertas = append(a.Alertas, fmt.Sprintf("classe %s sem reserva", classe))
		}
	}
	if a.Party == nil {
		a.Party = []MembroResumo{}
	}
	if a.Reservas == nil {
		a.Reservas = []MembroResumo{}
	}
	eventos := append([]Evento(nil), e.Eventos...)
	sort.Slice(eventos, func(i, j int) bool {
		if eventos[i].Data != eventos[j].Data {
			return eventos[i].Data < eventos[j].Data
		}
		return eventos[i].Hora < eventos[j].Hora
	})
	for _, ev := range eventos {
		aptos := 0
		for _, m := range e.Membros {
			if m.Nivel >= ev.MinimoNivel && presenca(m) >= 50 {
				aptos++
			}
		}
		vagas := ev.Vagas
		if vagas <= 0 {
			vagas = 10
		}
		pronto := aptos >= vagas
		a.Eventos = append(a.Eventos, EventoResumo{
			Evento: Evento{Titulo: mascarar(ev.Titulo), Tipo: mascarar(ev.Tipo),
				Data: ev.Data, Hora: ev.Hora, MinimoNivel: ev.MinimoNivel, Vagas: vagas},
			Aptos: aptos, Pronto: pronto,
		})
		if !pronto {
			a.Alertas = append(a.Alertas, fmt.Sprintf(
				"evento %q com %d aptos para %d vagas (nível %d+, presença 50%%+)",
				mascarar(ev.Titulo), aptos, vagas, ev.MinimoNivel))
		}
	}
	if a.Eventos == nil {
		a.Eventos = []EventoResumo{}
	}
	a.TotalMembros = len(e.Membros)
	if a.TotalMembros > 0 {
		somaNivel, somaPresenca := 0, 0.0
		for _, m := range e.Membros {
			somaNivel += m.Nivel
			somaPresenca += presenca(m)
			if presenca(m) < 30 {
				a.Alertas = append(a.Alertas, fmt.Sprintf(
					"%s anda sumido(a): presença de %.1f%% nos eventos", mascarar(m.Nick), presenca(m)))
			}
		}
		a.NivelMedio = float64(somaNivel) / float64(a.TotalMembros)
		a.PresencaMedia = somaPresenca / float64(a.TotalMembros)
	}
	return a, nil
}

// demoEntrada: guilda fictícia fixa (referência 2026-12-16), nenhum nick real.
func demoEntrada() Entrada {
	m := func(nick, classe string, nivel, presencas int) Membro {
		return Membro{Nick: nick, Classe: classe, Nivel: nivel, Presencas: presencas, TotalEventos: 10}
	}
	return Entrada{
		Guilda: "Guilda Pixel & Café (fictícia)",
		Membros: []Membro{
			m("Tankilda", "tanque", 60, 10), m("Escudão", "tanque", 58, 8), m("MuralhaJr", "tanque", 55, 6),
			m("CuraTudo", "curandeiro", 60, 9), m("BandAid", "curandeiro", 57, 9), m("Poçãozinha", "curandeiro", 54, 5),
			m("Buffinho", "suporte", 59, 8), m("TotemZé", "suporte", 52, 4),
			m("CritMestre", "dano", 60, 10), m("FlechaCerta", "dano", 59, 9),
			m("MagiaNegra", "dano", 58, 8), m("AdagaVeloz", "dano", 57, 8),
			m("TiroLongo", "dano", 56, 7), m("NovatoLeo", "dano", 48, 2),
		},
		Eventos: []Evento{
			{Titulo: "Raid da Masmorra Roxa", Tipo: "raid", Data: "2026-12-18", Hora: "20:00", MinimoNivel: 55, Vagas: 10},
			{Titulo: "Treino de iniciantes", Tipo: "treino", Data: "2026-12-17", Hora: "19:30", MinimoNivel: 40, Vagas: 10},
			{Titulo: "Raid final da temporada", Tipo: "raid", Data: "2026-12-21", Hora: "20:00", MinimoNivel: 58, Vagas: 10},
		},
	}
}

func demo() Analise {
	a, err := analisar(demoEntrada())
	if err != nil {
		panic(err)
	}
	return a
}

func formatar(a Analise) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 259 · Games em Comunidade — %s\n", a.Guilda)
	fmt.Fprintf(&b, "%d membros · nível médio %.1f · presença média %.1f%%\n\nParty da raid (2 tanque, 2 curandeiro, 1 suporte, 5 dano):\n",
		a.TotalMembros, a.NivelMedio, a.PresencaMedia)
	for _, m := range a.Party {
		fmt.Fprintf(&b, "  %-10s %-14s nível %d · presença %.1f%%\n", m.Classe, m.Nick, m.Nivel, m.Presenca)
	}
	b.WriteString("\nReservas:\n")
	for _, m := range a.Reservas {
		fmt.Fprintf(&b, "  %-10s %-14s nível %d · presença %.1f%%\n", m.Classe, m.Nick, m.Nivel, m.Presenca)
	}
	b.WriteString("\nCalendário de eventos:\n")
	for _, ev := range a.Eventos {
		estado := "pronto"
		if !ev.Pronto {
			estado = "faltando gente"
		}
		fmt.Fprintf(&b, "  %s %s — %s (%s, nível %d+): %d aptos/%d vagas · %s\n",
			ev.Data, ev.Hora, ev.Titulo, ev.Tipo, ev.MinimoNivel, ev.Aptos, ev.Vagas, estado)
	}
	if len(a.Alertas) > 0 {
		b.WriteString("\nAlertas:\n")
		for _, alerta := range a.Alertas {
			fmt.Fprintf(&b, "  ! %s\n", alerta)
		}
	}
	return b.String()
}
