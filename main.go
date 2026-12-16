package main

// CLI do ARA 259 — Games em Comunidade.

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const ajuda = `ARA 259 · Games em Comunidade
Uso:
  ara259 demo                        demo fictícia offline
  ara259 montar exemplo/guilda.json  party + calendário da sua guilda
  ara259 grafico [caminho.svg]       gráfico da demo (determinístico)
  ara259 serve [--port N]            página em http://127.0.0.1:2590
  ara259 --version
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Print(ajuda)
		return
	}
	switch args[0] {
	case "-h", "--help", "ajuda":
		fmt.Print(ajuda)
	case "--version":
		fmt.Printf("ara259 %s\n", versao)
	case "demo":
		fmt.Print(formatar(demo()))
	case "montar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara259 montar <arquivo.json>")
			os.Exit(2)
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		var entrada Entrada
		if err := json.Unmarshal(conteudo, &entrada); err != nil {
			fmt.Fprintln(os.Stderr, "erro: JSON inválido:", err)
			os.Exit(1)
		}
		analise, err := analisar(entrada)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Print(formatar(analise))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG(demo())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", destino)
	case "serve":
		p := porta
		for i, a := range args {
			if a == "--port" && i+1 < len(args) {
				if n, err := strconv.Atoi(args[i+1]); err == nil {
					p = n
				}
			}
		}
		if err := servir(p); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n%s", args[0], ajuda)
		os.Exit(2)
	}
}
