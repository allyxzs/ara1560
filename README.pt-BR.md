<p align="center"><img src="assets/demo.gif" alt="ARA 1560 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1560 logo" width="120"></p>

# ARA 1560 — Planejador de Obrigações do MEI

**O calendário da sua microloja: DAS, declaração anual e teto de receita — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1560/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1560 transforma os dados que você fornece sobre um MEI (microempreendedor individual) em um calendário de obrigações: vencimentos mensais do DAS (dia 20) com status pago/atrasado, o relatório mensal de receitas, o prazo da declaração anual DASN-SIMEI (31 de maio), lembretes trabalhistas quando houver funcionário, e o uso do teto de receita com projeção de fim de ano. Valores e teto são números que VOCÊ fornece (a demo usa valores ilustrativos), porque valores e tetos oficiais mudam — confirme sempre os valores atuais nos canais oficiais.

- Calendário com toldo de loja das próximas obrigações, com carimbos de status
- Barra de uso do teto de receita e projeção de fim de ano a partir das suas receitas mensais
- Controle de DAS pago/atrasado a partir dos meses que você marca como pagos
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1560](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1560 demo
./bin/ara1560 plan exemplo/mei.json
./bin/ara1560 grafico assets/grafico.svg
./bin/ara1560 serve   # http://127.0.0.1:15600
make check
```

## Demo determinística

```text
ARA 1560 — MEI Obligations Planner (demo, 2026-12-18)
- das 2026-10                        paid         2026-10-20 · R$ 75.90
- das 2026-11                        overdue      2026-11-20 · R$ 75.90
- das 2026-12                        due_soon     2026-12-20 · R$ 75.90
- report 2026-11                     due_soon     2026-12-20
- das 2027-01                        upcoming     2027-01-20 · R$ 75.90
- das 2027-02                        upcoming     2027-02-20 · R$ 75.90
- dasn 2026                          upcoming     2027-05-31
Loja Verde da Ana (fictional) · revenue YTD R$ 61910.00 of cap R$ 81000.00 (76.4%) · projected R$ 67538.18 · 1 overdue · next 2026-12-20
k_cap: 76.4%
k_ytd: R$ 61910
k_overdue: 1
k_next: 2026-12-20
```

## Entrada de exemplo

[`exemplo/mei.json`](exemplo/mei.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1560","porta":15600}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/plan` | análise principal (corpo JSON como o exemplo) |

## Testes

```bash
make check
```

Os testes cobrem o núcleo, erros, gráfico determinístico, a página trilíngue (mesmo conjunto de chaves i18n em EN/PT/ES, seletor, preferência salva, inglês padrão) e os três READMEs se linkando.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:15600`, sem rede externa, sem CDN, sem telemetria, sem conta. Seus dados ficam nos seus arquivos e neste processo.

## Limites honestos

Limites jurídicos/fiscais honestos: organizador local de planejamento a partir de dados e valores que você fornece. NÃO é consultoria fiscal ou jurídica, não declara nada, não paga DAS e não substitui contador, advogado nem órgãos oficiais (Receita Federal, Portal do Empreendedor, fiscos estadual/municipal). Vencimentos podem mudar em feriados/fins de semana e regras, valores e tetos mudam; verifique tudo nas fontes oficiais antes de agir.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
