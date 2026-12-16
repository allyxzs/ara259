package main

// Gráfico SVG determinístico: membros por classe (demo).

import (
	"fmt"
	"html"
	"strings"
)

func graficoSVG(a Analise) string {
	cores := map[string]string{
		"tanque": "#a855f7", "curandeiro": "#e879f9",
		"suporte": "#818cf8", "dano": "#f472b6",
	}
	maximo := 1
	for _, classe := range ordemClasses {
		if n := len(a.PorClasse[classe]); n > maximo {
			maximo = n
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="720" height="300" viewBox="0 0 720 300" role="img">` + "\n")
	b.WriteString(`<rect width="720" height="300" fill="#12041f"/>` + "\n")
	b.WriteString(`<text x="28" y="42" fill="#f5efff" font-family="sans-serif" font-size="22" font-weight="bold">ARA 259 · Membros por classe (demo)</text>` + "\n")
	for i, classe := range ordemClasses {
		y := 72 + i*52
		valor := len(a.PorClasse[classe])
		largura := 380 * valor / maximo
		fmt.Fprintf(&b, `<text x="28" y="%d" fill="#f5efff" font-family="sans-serif" font-size="16">%s</text>`+"\n", y+19, html.EscapeString(classe))
		fmt.Fprintf(&b, `<rect x="180" y="%d" width="%d" height="26" rx="13" fill="%s"/>`+"\n", y, largura, cores[classe])
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#f0abfc" font-family="sans-serif" font-size="16">%d</text>`+"\n", 190+largura, y+19, valor)
	}
	fmt.Fprintf(&b, `<text x="28" y="286" fill="#c4b5e0" font-family="sans-serif" font-size="15">Party da raid: %d jogadores · %d reservas</text>`+"\n", len(a.Party), len(a.Reservas))
	b.WriteString("</svg>\n")
	return b.String()
}
