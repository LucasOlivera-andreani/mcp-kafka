# Test Strategy — SPEC-1: cluster-catalog

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento padre | RQTCTR-7757 — MCP Kafka: catálogo de clusters |
| Spec | SPEC-1 — cluster-catalog |
| Nivel | SPEC |
| Versión de spec referenciada | v1 (delta ADDED) |
| Estado de resolución | Parcialmente resuelto |
| Estado de habilitación | Habilitada con observaciones |

Archivo `rqtctr-7757-spec1-strategy-v1.md`. Composición vigente: Strategy Global v1.

---

## Hallazgos de Discovery con impacto en la spec

| finding_id | Clasificación | AC / flujo / tipo de prueba afectado | Restricción aplicable | Alcance disponible |
|---|---|---|---|---|
| DISC-01 | B-TEC | SPEC-1-AC2 | Los hosts de qa, prod-aks y prod-cce no se validan contra clusters reales. | Se verifica que figuran con `verified=false`; el resto se ejecuta en local. |
| DISC-06 | RIESGO | SPEC-1-AC10, AC12, AC13, AC23 | Revisión de seguridad pendiente. | `error_guessing` sobre datos inválidos y credenciales en local. |
| DISC-08 | RIESGO | SPEC-1-AC6, AC7, AC8 | Sin `-race`. | Ejecuciones repetidas de uso concurrente en local. |

---

## §1 — Actores identificados (LOCAL)

| Actor | Descripción | Acceso |
|---|---|---|
| Agente / cliente MCP | Invoca tools declarando el cluster. | Stdio |
| Desarrollador / QA | Administra el catálogo. | Archivo de catálogo local |

---

## §2 — ACs, escenarios y flujos de la spec

| AC | Escenario local previsto | Flujo | Consideraciones de cobertura |
|---|---|---|---|
| SPEC-1-AC1 | ES_SPEC1_001 | happy_path | Cuatro defaults sin archivo |
| SPEC-1-AC2 | ES_SPEC1_002 | alternativo | `verified=false` |
| SPEC-1-AC3 | ES_SPEC1_003 | negativo | Texto exacto del error |
| SPEC-1-AC4 | ES_SPEC1_004 | negativo | Texto exacto del error |
| SPEC-1-AC5 | ES_SPEC1_005 | happy_path | Cluster local |
| SPEC-1-AC6 | ES_SPEC1_006 | happy_path | Sin conexiones al arrancar |
| SPEC-1-AC7 | ES_SPEC1_007 | alternativo | Un solo cliente reutilizado |
| SPEC-1-AC8 | ES_SPEC1_008 | negativo | Aislamiento entre clusters |
| SPEC-1-AC9 | ES_SPEC1_009 | happy_path | Origen default/usuario |
| SPEC-1-AC10 | ES_SPEC1_010 | happy_path | Alta y uso inmediato |
| SPEC-1-AC11 | ES_SPEC1_011 | negativo | Nombre duplicado |
| SPEC-1-AC12 | ES_SPEC1_012 | negativo | Particiones inválidas |
| SPEC-1-AC13 | ES_SPEC1_013 | alternativo | Cierra cliente cacheado |
| SPEC-1-AC14 | ES_SPEC1_014 | alternativo | Override de default |
| SPEC-1-AC15 | ES_SPEC1_015 | negativo | Nombre inexistente |
| SPEC-1-AC16 | ES_SPEC1_016 | happy_path | Baja de usuario |
| SPEC-1-AC17 | ES_SPEC1_017 | alternativo | Restaura default |
| SPEC-1-AC18 | ES_SPEC1_018 | negativo | Default no eliminable |
| SPEC-1-AC19 | ES_SPEC1_019 | alternativo | `--clusters-file` |
| SPEC-1-AC20 | ES_SPEC1_020 | negativo | Archivo corrupto |
| SPEC-1-AC21 | ES_SPEC1_021 | negativo | Escritura atómica |
| SPEC-1-AC22 | ES_SPEC1_022 | happy_path | Logs `catalog.*` |
| SPEC-1-AC23 | ES_SPEC1_023 | negativo | Sin credenciales |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario / caso local | Flujo | Tipos de prueba |
|---|---|---|
| ES_SPEC1_001, 002, 009 | happy_path / alternativo | Funcional, Regresión |
| ES_SPEC1_003, 004, 011, 012, 015, 018, 020, 023 | negativo | Funcional |
| ES_SPEC1_005, 010, 013, 014, 016, 017 | mixto | Funcional, Integración API |
| ES_SPEC1_006, 007, 008 | mixto | Funcional, Concurrencia |
| ES_SPEC1_019, 021 | alternativo / negativo | Funcional, Integración BBDD |
| ES_SPEC1_022 | happy_path | Funcional |

---

## §2c — Tipos de prueba aplicables (PRIORIZACIÓN)

| Tipo | Prioridad | Por qué aplica |
|---|---|---|
| Funcional | Requerido | Comportamiento del catálogo y de las tools. |
| Visual / Usabilidad | No aplica | Servidor MCP sin interfaz; los textos de error se verifican en Funcional. |
| Integración API | Requerido | Las tools se invocan por MCP contra Kafka local. |
| Integración BBDD | Recomendado | El archivo JSON hace de almacenamiento persistente. |
| Performance | No aplica | Sin umbral definido; la reutilización se verifica funcionalmente. |
| Regresión | Requerido | Las 7 tools existentes cambian de firma. |
| Smoke | Recomendado | Arranque y listado de defaults. |
| Concurrencia | Recomendado | Caché de clientes (DISC-08), en local con ejecuciones repetidas. |

---

## §3 — Tipos de prueba (PLANIFICACIÓN)

| Tipo de prueba | Ambiente (ref. §4c Global) | Prioridad del ambiente | Disponibilidad | Condiciones de datos requeridas |
|---|---|---|---|---|
| Funcional | Local con Kafka del docker-compose | Requerido local | Disponible | Archivo de catálogo temporal por prueba |
| Integración API | Local con Kafka y Apicurio | Requerido local | Disponible | Topic con mensajes |
| Integración BBDD | Archivo de catálogo temporal | Requerido local | Pendiente de provisión | Archivos válidos, corruptos y de solo lectura |
| Regresión | Local con Kafka | Requerido local | Disponible | Topics y grupos existentes |
| Smoke | Cluster `test` real | Opcional | Pendiente de provisión (DISC-01) | Acceso del usuario |
| Concurrencia | Local con Kafka y puerto caído | Requerido local | Pendiente de provisión | Dos clusters, uno sin servicio |

---

## Habilitación SPEC (sin duplicar cierre GLOBAL)

| Control | Estado | Referencia |
|---|---|---|
| Ningún `finding_id` bloqueante vigente sin aceptación expresa | ✅ | discovery.md (DISC-01 aceptado) |
| `finding_id` bloqueantes globales pertinentes resueltos o aceptados | ✅ | Strategy Global v1 |
| AC locales cubiertos por escenarios planificados | ✅ | §2 |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |
