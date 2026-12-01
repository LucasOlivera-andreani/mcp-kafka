# Test Strategy — SPEC-3: avro-schema-decoding

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento padre | RQTCTR-7755 — MCP Kafka: observabilidad de mensajes, consumer lag y esquemas Apicurio |
| Spec | SPEC-3 — `avro-schema-decoding` |
| Nivel | SPEC |
| Versión de spec referenciada | delta spec v1 (`specs/avro-schema-decoding/spec.md`) |
| Estado de resolución | Parcialmente resuelto |
| Estado de habilitación | Habilitada con observaciones |

Referencia global: `rqtctr-7755-strategy-global-v1.md`.

---

## Hallazgos de Discovery con impacto en la spec

| finding_id | Clasificación | AC / flujo / tipo de prueba afectado | Restricción aplicable | Alcance disponible |
|---|---|---|---|---|
| DISC-03 | B-TEC | SPEC-3-AC1, AC2, AC3 contra el registry real | Ruta ccompat (v6/v7) y URL por ambiente sin confirmar. | Pruebas contra el Apicurio local de test; las de QA quedan pendientes. |

---

## §1 — Actores identificados (LOCAL)

| Actor | Descripción | Acceso |
|---|---|---|
| Cliente MCP | Lee mensajes que deben decodificarse. | Lectura. |
| Apicurio Registry | Provee schemas sin autenticación. | HTTP abierto desde la máquina del dev. |

---

## §2 — ACs, escenarios y flujos de la spec

| AC | Escenario local previsto | Flujo | Consideraciones de cobertura |
|---|---|---|---|
| SPEC-3-AC1 | Mensaje Avro decodificado | happy_path | Schema con tipos primitivos y anidados. |
| SPEC-3-AC2 | Registry inaccesible | negativo | Los demás mensajes siguen devueltos. |
| SPEC-3-AC3 | Schema id desconocido | negativo | Id inexistente (valor límite alto). |
| SPEC-3-AC4 | Registry no configurado | alternativo | Advertencia. |
| SPEC-3-AC5 | Value sin byte mágico | alternativo | Texto plano y primer byte distinto de 0x00. |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario / caso local | Flujo | Tipos de prueba |
|---|---|---|
| SPEC-3-AC1 | happy_path | Funcional, Integración API, Smoke, Regresión |
| SPEC-3-AC2, AC3 | negativo | Funcional, Integración API |
| SPEC-3-AC4, AC5 | alternativo | Funcional, Regresión |

---

## §2c — Tipos de prueba aplicables (PRIORIZACIÓN)

| Tipo | Prioridad | Por qué aplica |
|---|---|---|
| Funcional | Requerido | Decodificación y degradación. |
| Visual / Usabilidad | No aplica | Sin interfaz de usuario. |
| Integración API | Requerido | Interacción HTTP real con Apicurio local. |
| Integración BBDD | No aplica | Sin base de datos propia. |
| Performance | No aplica | Sin requisito propio; la caché se evalúa dentro de la línea base de SPEC-1. |
| Regresión | Recomendado | Formato de cable ante cambios. |
| Smoke | Recomendado | Verificación en QA con un schema real. |
| Concurrencia | Recomendado | Lecturas paralelas piden el mismo schema; se prueba en local. |

---

## §3 — Tipos de prueba (PLANIFICACIÓN)

| Tipo de prueba | Ambiente (ref. §4c Global) | Prioridad del ambiente | Disponibilidad | Condiciones de datos requeridas |
|---|---|---|---|---|
| Funcional | Local con Kafka + Apicurio local | Requerido local | Pendiente de provisión (Apicurio) | Schemas registrados y mensajes Avro Confluent, texto y tombstone. |
| Integración API | Local con Kafka + Apicurio local | Requerido local | Pendiente de provisión | Idem; registry detenido para el caso de falla. |
| Regresión | Local | Requerido local | Pendiente de provisión | Idem. |
| Concurrencia | Local | Requerido local | Pendiente de provisión | Topic con varias particiones y un mismo schema. |
| Smoke | Cluster QA y Apicurio QA | Opcional (QA) | Pendiente de provisión | Mensaje real de QA con schema id conocido (valida S-01 y DISC-03). |

---

## Habilitación SPEC

| Control | Estado | Referencia |
|---|---|---|
| Ningún `finding_id` bloqueante vigente sin aceptación expresa | ✅ (DISC-03 aceptado) | discovery.md |
| `finding_id` bloqueantes globales pertinentes resueltos o aceptados | ✅ | Strategy Global |
| AC locales cubiertos por escenarios planificados | ✅ | §2 / scenarios-spec |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |
