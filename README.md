# ARA 259 — Games em Comunidade

![Demonstração do ARA 259](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: controle de videogame em roxo neon">

**Clãs, guildas e eventos de jogadores — a party da raid montada por quem aparece, não só por quem tem nível.**

O ARA 259 organiza a sua guilda: lê um JSON com membros e eventos,
agrupa **membros por classe** (tanque, curandeiro, suporte, dano),
monta a **party de raid de 10** (2/2/1/5) priorizando presença e nível,
e mostra o **calendário de raids** com quantos estão aptos para cada
evento. Em Go, só biblioteca padrão: nada sai da sua máquina, nenhum
login de jogo é pedido, e segredos na entrada são mascarados (`••••`).
A guilda e as raids do exemplo são fictícias.

## O que ele faz

- **Party equilibrada** — composição 2 tanque, 2 curandeiro, 1 suporte,
  5 dano; escolha por presença nos eventos, desempate por nível e nick.
  Quem sobra vira reserva, na ordem.
- **Prontidão por evento** — aptos = nível mínimo atingido **e** presença
  de pelo menos 50%; evento sem gente suficiente vira alerta.
- **Alertas de guilda** — classe faltando ou sem reserva, membro sumido
  (presença abaixo de 30%).
- **Página local** roxa neon arcade: colunas por classe com a party em
  destaque, calendário de raids, números grandes e pílulas.

## Demonstração (valores conferidos)

```console
$ ./bin/ara259 demo
ARA 259 · Games em Comunidade — Guilda Pixel & Café (fictícia)
14 membros · nível médio 56.6 · presença média 73.6%

Party da raid (2 tanque, 2 curandeiro, 1 suporte, 5 dano):
  tanque     Tankilda       nível 60 · presença 100.0%
  ...
Calendário de eventos:
  2026-12-17 19:30 — Treino de iniciantes (treino, nível 40+): 12 aptos/10 vagas · pronto
  2026-12-18 20:00 — Raid da Masmorra Roxa (raid, nível 55+): 11 aptos/10 vagas · pronto
  2026-12-21 20:00 — Raid final da temporada (raid, nível 58+): 7 aptos/10 vagas · faltando gente
```

Demo 100% offline, dados fictícios fixos (referência 2026-12-16).

![Interface: membros por classe em roxo neon arcade](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```bash
./bin/ara259 demo                       # demo fictícia offline
./bin/ara259 montar exemplo/guilda.json # sua guilda (mesmo formato)
./bin/ara259 grafico assets/grafico.svg # regenera o gráfico
./bin/ara259 serve                      # http://127.0.0.1:2590
./bin/ara259 --version
make check                              # vet + testes + diff do gráfico
```

Formato do JSON: `guilda`, `membros[]` (`nick`, `classe`
tanque/curandeiro/suporte/dano, `nivel`, `presencas`, `total_eventos`)
e `eventos[]` (`titulo`, `tipo`, `data`, `hora`, `minimo_nivel`,
`vagas`). Veja `exemplo/guilda.json`.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara259","porta":2590}`
- `GET /api/demo` → análise da demo em JSON
- `POST /api/montar` → corpo JSON no formato acima, devolve party,
  reservas, membros por classe, eventos com prontidão e alertas

O servidor escuta **somente em 127.0.0.1:2590**. Sem telemetria, sem CDN,
sem conexão com servidor de jogo nenhum.

## Testes

```bash
go vet ./... && go test ./... -count=1
```

Cobrem composição da party, prontidão do calendário, classe inválida,
alertas, mascaramento, determinismo e o servidor (health, demo, POST,
página e JSON quebrado).

## Privacidade

Tudo roda na sua máquina. Nicks do exemplo são fictícios; nunca coloque
senha de conta de jogo em arquivo nenhum — este agente não precisa dela
para nada.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
