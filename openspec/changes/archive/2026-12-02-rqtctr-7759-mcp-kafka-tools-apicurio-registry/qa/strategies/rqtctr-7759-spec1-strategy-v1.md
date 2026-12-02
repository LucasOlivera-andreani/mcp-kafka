# Test Strategy — SPEC-1: schema-registry-queries

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento padre | RQTCTR-7759 — MCP Kafka: tools de consulta de Apicurio Registry |
| Spec | SPEC-1 — schema-registry-queries |
| Nivel | SPEC |
| Versión de spec referenciada | v1 (delta ADDED) |
| Estado de resolución | Parcialmente resuelto |
| Estado de habilitación | Habilitada con observaciones |

Archivo `rqtctr-7759-spec1-strategy-v1.md`. Composición vigente: Strategy Global v1.

---

## Hallazgos de Discovery con impacto en la spec

| finding_id | Clasificación | AC / flujo / tipo de prueba afectado | Restricción aplicable | Alcance disponible |
|---|---|---|---|---|
| DISC-01 | NB-PARCIAL | SPEC-1-AC18 a AC25 (compatibilidad) | El formato real de `/compatibility` y `/config` en el Apicurio de los clusters reales no está verificado; la respuesta se interpreta de forma tolerante. | Todo se ejecuta en local contra Apicurio `ccompat/v7` y un registry simulado. |
| DISC-03 | NB-DOC | SPEC-1-AC5 | El filtro por `topic` es por coincidencia parcial. | Cobertura completa; el aviso se verifica en el resultado. |

---

## §1 — Actores identificados (LOCAL)

| Actor | Descripción | Acceso |
|---|---|---|
| Agente / cliente MCP | Consulta esquemas para diagnosticar errores de serialización. | Stdio |
| Apicurio Registry | Sistema consultado, solo lectura. | HTTP ccompat/v7 |

---

## §2 — ACs, escenarios y flujos de la spec

| AC | Escenario local previsto | Flujo | Consideraciones de cobertura |
|---|---|---|---|
| SPEC-1-AC1 | ES_SPEC1_001 | negativo | Sin cluster; sin consulta de red |
| SPEC-1-AC2 | ES_SPEC1_002 | negativo | Cluster desconocido |
| SPEC-1-AC3 | ES_SPEC1_003 | negativo | Cluster sin URL de registry |
| SPEC-1-AC4 | ES_SPEC1_004 | happy_path | Listado completo |
| SPEC-1-AC5 | ES_SPEC1_005 | alternativo | Coincidencia parcial; DISC-03 |
| SPEC-1-AC6 | ES_SPEC1_006 | alternativo | Registry vacío / sin coincidencias |
| SPEC-1-AC7 | ES_SPEC1_007 | happy_path | Última versión por topic |
| SPEC-1-AC8 | ES_SPEC1_008 | alternativo | Clave y valor |
| SPEC-1-AC9 | ES_SPEC1_009 | alternativo | Versión explícita |
| SPEC-1-AC10 | ES_SPEC1_010 | negativo | Topic sin subject |
| SPEC-1-AC11 | ES_SPEC1_011 | negativo | Versión inexistente |
| SPEC-1-AC12 | ES_SPEC1_012 | negativo | Entradas inválidas (valores límite) |
| SPEC-1-AC13 | ES_SPEC1_013 | happy_path | Versiones con ids |
| SPEC-1-AC14 | ES_SPEC1_014 | negativo | Subject inexistente |
| SPEC-1-AC15 | ES_SPEC1_015 | happy_path | Id existente |
| SPEC-1-AC16 | ES_SPEC1_016 | negativo | Id inexistente; pista de cluster equivocado |
| SPEC-1-AC17 | ES_SPEC1_017 | negativo | Id 0, negativo, no numérico |
| SPEC-1-AC18 | ES_SPEC1_018 | happy_path | Compatible; DISC-01 |
| SPEC-1-AC19 | ES_SPEC1_019 | negativo | Incompatible con motivos; DISC-01 |
| SPEC-1-AC20 | ES_SPEC1_020 | negativo | JSON inválido y Avro inválido |
| SPEC-1-AC21 | ES_SPEC1_021 | alternativo | No registra versiones |
| SPEC-1-AC22 | ES_SPEC1_022 | negativo | Subject o versión inexistente |
| SPEC-1-AC23 | ES_SPEC1_023 | happy_path | Nivel global; DISC-01 |
| SPEC-1-AC24 | ES_SPEC1_024 | alternativo | Subject con nivel propio; DISC-01 |
| SPEC-1-AC25 | ES_SPEC1_025 | alternativo | Subject sin nivel propio; DISC-01 |
| SPEC-1-AC26 | ES_SPEC1_026 | happy_path | Registry sin cambios |
| SPEC-1-AC27 | ES_SPEC1_027 | happy_path | Log de invocaciones |
| SPEC-1-AC28 | ES_SPEC1_028 | negativo | Registry caído; resto de clusters operan |
| SPEC-1-AC29 | ES_SPEC1_029 | negativo | Respuesta mayor al máximo |
| SPEC-1-AC30 | ES_SPEC1_030 | negativo | Estado inesperado (500) |
| SPEC-1-AC31 | ES_SPEC1_031 | negativo | Esquema no Avro |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario / caso local | Flujo | Tipos de prueba |
|---|---|---|
| ES_SPEC1_001 a ES_SPEC1_003 | negativo | Funcional |
| ES_SPEC1_004 a ES_SPEC1_006 | happy_path / alternativo | Funcional, Integración API |
| ES_SPEC1_007 | happy_path | Funcional, Integración API, Concurrencia |
| ES_SPEC1_008 a ES_SPEC1_017 | mixto | Funcional, Integración API |
| ES_SPEC1_018 a ES_SPEC1_025 | mixto | Funcional, Integración API |
| ES_SPEC1_026 | happy_path | Funcional, Integración API |
| ES_SPEC1_027 | happy_path | Funcional |
| ES_SPEC1_028 a ES_SPEC1_031 | negativo | Funcional, Integración API |

---

## §2c — Tipos de prueba aplicables (PRIORIZACIÓN)

| Tipo | Prioridad | Por qué aplica |
|---|---|---|
| Funcional | Requerido | Contrato de cada tool y sus errores. |
| Visual / Usabilidad | No aplica | Sin interfaz; el servidor responde por stdio. |
| Integración API | Requerido | Consulta HTTP real al Apicurio local y a un registry simulado. |
| Integración BBDD | No aplica | El servidor no accede a bases de datos; el registry es de solo lectura. |
| Performance | No aplica | Sin umbral definido en Discovery. |
| Regresión | Recomendado | Las 11 tools existentes se cubren por `TestRegisterToolsReadOnly` y la suite vigente. |
| Smoke | Recomendado | Consulta al registry del cluster `test` real (DISC-01). |
| Concurrencia | Requerido | El pool crea clientes de registry bajo demanda con mutex. |

---

## §3 — Tipos de prueba (PLANIFICACIÓN)

| Tipo de prueba | Ambiente (ref. §4c Global) | Prioridad del ambiente | Disponibilidad | Condiciones de datos requeridas |
|---|---|---|---|---|
| Funcional | Local con registry simulado | Requerido local | Disponible | Subjects `orders-value`, `orders-key`, `payments-value` |
| Integración API | Local con Apicurio `ccompat/v7` | Requerido local | Disponible | Esquema Avro sembrado |
| Concurrencia | Local, pool con registries simulados | Requerido local | Disponible | Invocaciones paralelas al mismo cluster |
| Regresión | Local | Opcional | Disponible | Suite vigente |
| Smoke | Cluster `test` real | Opcional | Pendiente de provisión (VPN) | Acceso del usuario |

---

## Habilitación SPEC (sin duplicar cierre GLOBAL)

| Control | Estado | Referencia |
|---|---|---|
| Ningún `finding_id` bloqueante vigente sin aceptación expresa | ✅ | discovery.md |
| `finding_id` bloqueantes globales pertinentes resueltos o aceptados | ✅ | Strategy Global v1 |
| AC locales cubiertos por escenarios planificados | ✅ | §2 |
| Pendientes aceptados con restricción registrada | ✅ | DISC-01, DISC-03 |
