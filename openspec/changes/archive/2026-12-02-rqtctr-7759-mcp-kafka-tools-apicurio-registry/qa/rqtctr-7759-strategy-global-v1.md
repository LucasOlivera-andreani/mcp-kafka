# Test Strategy GLOBAL — MCP Kafka: tools de consulta de Apicurio Registry (subjects, esquemas, versiones y compatibilidad)

> **Versión:** v1 — archivo `rqtctr-7759-strategy-global-v1.md`. Composición vigente: Strategy Spec SPEC-1 v1, SPEC-2 v1; Scenarios Global v1.

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento | RQTCTR-7759 — MCP Kafka: tools de consulta de Apicurio Registry (subjects, esquemas, versiones y compatibilidad) |
| Nivel | GLOBAL |
| Specs de referencia | SPEC-1 `schema-registry-queries` v1 (Activa, nueva); SPEC-2 `kafka-connectivity` v1 (Activa, delta MODIFIED sobre la spec vigente) |
| Estado de resolución | Parcialmente resuelto (HABILITADO_CON_PENDIENTES_ACEPTADOS en Discovery) |
| Estado de habilitación | Habilitada con observaciones |

---

## Precondiciones de entrada y consumo de Discovery

Discovery cerró el 2026-12-02 con `HABILITADO_CON_PENDIENTES_ACEPTADOS` para la referencia RQTCTR-7759 (updated 2026-12-02T07:38:24.910-0300). No se reabren las decisiones del brainstorming (enfoque A, solo Avro, `cluster` obligatorio). La planificación no inventa el comportamiento real de los endpoints `/compatibility` y `/config` del Apicurio de los clusters ni umbrales de rendimiento.

---

## Hallazgos de Discovery con impacto transversal

| finding_id | Clasificación | Alcance afectado (specs / escenarios) | Restricción aplicable |
|---|---|---|---|
| DISC-01 | RIESGO | SPEC-1 (compatibilidad y configuración de compatibilidad: AC18 a AC25) | La conformidad con el Apicurio real no está confirmada: se prueba con el Apicurio local, con registry simulado para las variantes de respuesta y con `error_guessing`; no se declara verificada contra los clusters hasta probarlo en `test`. |
| DISC-02 | RIESGO | Contexto corporativo (todas las specs) | `overmind` y `atlas` sin consultar; skills `calidad` y `seguridad` PENDIENTES; no se definen umbrales ni controles corporativos. |
| DISC-03 | NB-PARCIAL | SPEC-1 (listado de subjects con filtro: AC5) | El filtro por topic es por coincidencia parcial; la prueba verifica que el falso positivo se informa en la descripción y que se devuelve el subject completo. |

---

## §1 — Actores identificados

| Actor | Descripción | Acceso |
|---|---|---|
| Agente / cliente MCP | Invoca las tools por stdio, declarando el cluster. | Tools del servidor. |
| Desarrollador / QA | Diagnostica errores de serialización con ayuda del agente. | Catálogo local, registries accesibles desde su máquina. |

---

## §2 — ACs, escenarios y flujos E2E (≥2 specs)

Cada `#### Scenario:` de las delta specs es un AC con ID `SPEC-N-ACk` (numeración en orden de aparición, detallada en cada Strategy Spec).

| AC / origen | ID y nombre de escenario E2E | Flujo | Tipo de flujo |
|---|---|---|---|
| SPEC-2-AC1 + SPEC-1-AC7 + SPEC-1-AC15 | SG-001 — Descubrir las tools y consultar el esquema de un topic y de un id | Listar las tools del servidor, obtener el esquema de un topic y el esquema de su `schema_id` | happy_path |
| SPEC-2-AC1 + SPEC-1-AC16 | SG-002 — Un id que no existe en el cluster elegido | Con las tools expuestas, consultar un id leído en otro cluster y obtener el error que nombra el cluster | negativo |
| SPEC-2-AC1 + SPEC-1-AC26 | SG-003 — Solo lectura de punta a punta | La lista de tools no incluye escritura de esquemas y, tras ejecutar todas las tools de registry, el registry no cambia | alternativo |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario (ID §2) | Flujo | Tipos de prueba |
|---|---|---|
| SG-001 | happy_path | Funcional, Integración API, Smoke |
| SG-002 | negativo | Funcional, Integración API |
| SG-003 | alternativo | Funcional, Integración API, Regresión |

---

## §3 — Detalle de Performance (si aplica)

| Escenario | Métrica objetivo | Observaciones |
|---|---|---|
| Tiempo límite y tamaño de respuesta (SPEC-1-AC28, AC29) | Sin umbral definido en Discovery | No se inventa umbral; se verifica funcionalmente que un registry lento o una respuesta que supera el máximo producen un error explícito y no cuelgan el servidor. |

---

## §4 — Mapa y dependencias de Specs

### §4a — Mapa de Specs

| Spec | Versión de referencia | Vigencia | Qué resuelve | Depende de | Consumido por |
|---|---|---|---|---|---|
| SPEC-1 `schema-registry-queries` | v1 | Activa | Consultas de solo lectura al registry de un cluster, validación y errores | SPEC-2, catálogo de clusters (`cluster-catalog` vigente) | SG-001..SG-003 |
| SPEC-2 `kafka-connectivity` | v1 | Activa | Lista de tools expuestas, todas de solo lectura | — | SG-001..SG-003 |

### §4b — Matriz de dependencias

| Escenario E2E | Specs involucradas | Dependencias indirectas | Secuencia / composición lógica |
|---|---|---|---|
| SG-001 | SPEC-1, SPEC-2 | `cluster-catalog` (resolución del cluster) | SPEC-2 (tools expuestas) → SPEC-1 (esquema por topic) → SPEC-1 (esquema por id) |
| SG-002 | SPEC-1, SPEC-2 | `cluster-catalog` | SPEC-2 → SPEC-1 (id inexistente en el cluster elegido) |
| SG-003 | SPEC-1, SPEC-2 | — | SPEC-2 (lista sin escritura) → SPEC-1 (todas las tools) → verificación de que el registry no cambió |

### §4c — Ambientes, prioridad de ejecución y recursos operativos

| Recurso | Tipo | Prioridad del ambiente | Necesario para | Disponibilidad | Mecanismo de provisión |
|---|---|---|---|---|---|
| Local con Kafka (KRaft) del `docker-compose` | Ambiente | Requerido (local) | SPEC-1, SPEC-2 (SG-001) | Disponible | `docker compose up` |
| Apicurio local (`ccompat/v7`) | Dependencia | Requerido (local) | SPEC-1 (todas las tools), SG-001..SG-003 | Disponible | `docker-compose` |
| Subjects y versiones de prueba sembrados en el Apicurio local (Avro, más de una versión, uno con clave y valor) | Perfil | Requerido (local) | SPEC-1-AC4 a AC25, SG-001..SG-003 | Pendiente de provisión | Script de la prueba que registra los esquemas por la API del registry local |
| Segundo registry (puerto sin servicio o servidor simulado) | Dependencia | Requerido (local) | SPEC-1-AC28 a AC31 | Pendiente de provisión | Puerto sin servicio y servidor HTTP simulado de la prueba |
| Archivo de catálogo temporal por prueba | Perfil | Requerido (local) | SPEC-1-AC1 a AC3, SG-002 | Pendiente de provisión | Cada prueba usa `--clusters-file` en un directorio temporal |
| Cluster `test` real y su Apicurio | Ambiente | Opcional (test) | Verificación de DISC-01 (compatibilidad y config) | Pendiente de provisión (acceso no verificado) | Verificación manual por el usuario desde su máquina |

---

## §5 — Controles de habilitación y cierre

### §5a — Habilitación de planificación y ejecución

| Condición | Estado | Evidencia / referencia |
|---|---|---|
| Sin `finding_id` bloqueante vigente para el alcance GLOBAL | ✅ (DISC-01 a DISC-03 no bloqueantes, aceptados con restricción) | discovery.md |
| Specs necesarias habilitadas | ✅ | Strategy Spec SPEC-1 y SPEC-2 v1 |
| Dependencias y referencias reconciliadas | ✅ | §4 |
| AC y cobertura obligatoria definidos | ✅ | §2 / §2b |
| Casos requeridos disponibles y ejecutables | ✅ (con restricción de DISC-01 sobre clusters reales) | scenarios-spec v1 |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |

### §5b — Cierre global del requerimiento

| Condición | Estado de verificación | Referencia operacional |
|---|---|---|
| Cobertura global obligatoria completa | Pendiente | scan-qa.md |
| Escenarios E2E obligatorios aprobados | Pendiente | scan-qa.md |
| Sin bloqueos críticos que impidan cierre | Pendiente | hallazgos / defectos |
