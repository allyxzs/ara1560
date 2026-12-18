<p align="center"><img src="assets/demo.gif" alt="ARA 1560 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1560 logo" width="120"></p>

# ARA 1560 — Planificador de Obligaciones del MEI

**El calendario de tu microtienda: DAS, declaración anual y tope de ingresos — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1560/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1560 convierte los datos que aportas sobre un MEI (microemprendedor individual brasileño) en un calendario de obligaciones: vencimientos mensuales del DAS (día 20) con estado pagado/atrasado, el informe mensual de ingresos, el plazo de la declaración anual DASN-SIMEI (31 de mayo), recordatorios laborales si hay empleado, y el uso del tope de ingresos con proyección de fin de año. Los importes y el tope son valores que TÚ aportas (la demo usa cifras ilustrativas), porque los valores oficiales cambian: confirma siempre los valores actuales en canales oficiales.

- Calendario con toldo de tienda de las próximas obligaciones, con sellos de estado
- Barra de uso del tope de ingresos y proyección de fin de año desde tus ingresos mensuales
- Control de DAS pagado/atrasado desde los meses que marcas como pagados
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinista, gráfico SVG del propio código

## Interfaz

![ARA 1560](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1560 demo
./bin/ara1560 plan exemplo/mei.json
./bin/ara1560 grafico assets/grafico.svg
./bin/ara1560 serve   # http://127.0.0.1:15600
make check
```

## Demo determinista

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

## Entrada de ejemplo

[`exemplo/mei.json`](exemplo/mei.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1560","porta":15600}` — verificación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/plan` | análisis principal (cuerpo JSON como el ejemplo) |

## Pruebas

```bash
make check
```

Las pruebas cubren el núcleo, errores, gráfico determinista, la página trilingüe (mismo conjunto de claves i18n en EN/PT/ES, selector, preferencia guardada, inglés predeterminado) y los tres README enlazándose.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:15600`, sin red externa, sin CDN, sin telemetría, sin cuenta. Tus datos quedan en tus archivos y en este proceso.

## Límites honestos

Límites jurídicos/fiscales honestos: organizador local de planificación a partir de datos e importes que aportas. NO es asesoría fiscal ni jurídica, no declara nada, no paga el DAS y no sustituye a un contador, un abogado ni a organismos oficiales (Receita Federal, Portal do Empreendedor, fiscos estatal/municipal). Los vencimientos pueden cambiar en feriados/fines de semana y las reglas, importes y topes cambian; verifica todo en fuentes oficiales antes de actuar.

## Licencia

MIT — ver [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
