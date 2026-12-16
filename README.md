# ARA 148 — Saúde Preventiva

![Demonstração do ARA 148](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: anéis de hábitos em lima e teal">

**Sono, movimento e exames em linguagem simples — feche os anéis dos
seus hábitos, sem sair da sua máquina.**

O ARA 148 é um painel educacional local em Go (só biblioteca padrão):
você informa sono, movimento, água, vegetais no prato e prevenção em
dia, e ele devolve cinco pilares pontuados de 0 a 100, o pilar mais
fraco, lembretes genéricos de exames por faixa etária e um plano de
7 dias focado nos dois pilares que mais precisam de atenção.

> 🌿 **Ressalva honesta:** conteúdo educacional, **não diagnostica nem
> prescreve**. Metas e lembretes são genéricos para adultos; o que vale
> para você, quem diz é um profissional de saúde que conhece seu
> histórico.

## O que ele faz

- **5 pilares de hábitos** — sono (7–9 h), movimento (150 min/semana),
  hidratação (~2 L/dia), vegetais (5 porções/dia) e prevenção (check-up,
  vacinas, nada de cigarro), cada um com meta, situação e dica prática.
- **Lembretes por idade** — pressão, vacinas do adulto, e a partir dos
  40/50/65 conversas típicas (glicemia, colesterol, colorretal…), com
  lembretes específicos opcionais (colo do útero 25–64, mamografia
  50–69, próstata 50+) sempre como “converse sobre”.
- **Plano da semana** — 7 micro-ações alternando os dois pilares mais
  fracos, para começar pequeno.
- **100% local e offline** — sem contas, sem nuvem, sem telemetria.

## Demonstração (valores conferidos)

A demo usa um perfil fictício fixo: 38 anos, 6,5 h de sono, 90 min de
movimento/semana, 1,2 L de água, 3 porções de vegetais, check-up há
14 meses, vacinas em dia e não fumante.

```console
$ ./bin/ara148 demo
```

Resultado: pontuação geral **70/100** (“bom caminho — um pilar por
vez”); sono **93**, movimento **60**, hidratação **60**, vegetais
**60**, prevenção **75**. Pilar mais fraco: **movimento** — o plano da
semana alterna movimento e hidratação.

![Interface: teal escuro com anéis de hábitos neon lima](assets/print.png)

![Gráfico dos pilares da demo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```bash
./bin/ara148 demo                        # perfil fictício offline
./bin/ara148 avaliar exemplo/perfil.json # pilares, lembretes e plano
./bin/ara148 grafico                     # regenera assets/grafico.svg
./bin/ara148 serve                       # http://127.0.0.1:1480
./bin/ara148 --version
```

O perfil é JSON: `idade`, `sexo_biologico` (opcional), `sono_horas`,
`movimento_minutos_semana`, `agua_litros_dia`, `porcoes_vegetais_dia`,
`ultimo_checkup_meses`, `vacinas_em_dia` e `nao_fuma`.

## Interface web

`./bin/ara148 serve` sobe o dashboard em **http://127.0.0.1:1480**
(somente localhost): teal escuro com vidro e neon lima, anéis de
hábitos-herói que fecham conforme os pontos, sliders de checklist e
cartões de pilares, lembretes e plano da semana.

API JSON local:

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok": true, "agente": "ara148", "porta": 1480}` |
| `GET /api/demo` | a avaliação completa da demo (simulação local) |
| `POST /api/avaliar` | perfil em JSON → pilares, lembretes e plano |

## Testes

```bash
make test    # go vet + go test: pilares, lembretes, plano e servidor
make check   # testes + gráfico byte a byte + demo + exemplo
```

## Privacidade

Local e privado por construção: o perfil é lido do seu disco ou
preenchido na página local, a interface escuta só em `127.0.0.1` e
nenhum comando usa rede. Sem contas, sem telemetria, sem nuvem.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
