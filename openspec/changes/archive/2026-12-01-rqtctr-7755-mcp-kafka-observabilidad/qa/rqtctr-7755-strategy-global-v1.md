# Test Strategy GLOBAL — MCP Kafka: observabilidad de mensajes, consumer lag y esquemas Apicurio

> **Versión:** v1 — archivo `rqtctr-7755-strategy-global-v1.md`. Composición vigente: Strategy Spec SPEC-1 v1, SPEC-2 v1, SPEC-3 v1, SPEC-4 v1; Scenarios Global v1.

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento | RQTCTR-7755 — MCP Kafka: observabilidad de mensajes, consumer lag y esquemas Apicurio |
| Nivel | GLOBAL |
| Specs de referencia | SPEC-1 `kafka-message-reading` v1 (Activa); SPEC-2 `kafka-consumer-lag` v1 (Activa); SPEC-3 `avro-schema-decoding` v1 (Activa); SPEC-4 `kafka-connectivity` v1 (Activa) |
| Estado de resolución | Parcialmente resuelto (HABILITADO_CON_PENDIENTES_ACEPTADOS en Discovery) |
| Estado de habilitación | Habilitada con observaciones |

---

## Precondiciones de entrada y consumo de Discovery

Discovery cerró el 2026-12-01 con `HABILITADO_CON_PENDIENTES_ACEPTADOS` para las referencias RQTCTR-7755 (updated 2026-12-01T15:51:03) y RQTCTR-7238 (2026-12-01T09:29:23). Las definiciones funcionales resueltas (DISC-01, DISC-04) no se reabren. La planificación no inventa mecanismos SASL, CA, ruta ccompat ni umbrales de rendimiento.

---

## Hallazgos de Discovery con impacto transversal

| finding_id | Clasificación | Alcance afectado (specs / escenarios) | Restricción aplicable |
|---|---|---|---|
| DISC-02 | B-TEC | SPEC-4 (TLS/SASL); SG-001 sobre TLS | La ejecución sobre TLS real con SASL queda restringida hasta confirmar mecanismo, CA y broker de prueba; se planifica la prueba con un broker TLS local de test. |
| DISC-03 | B-TEC | SPEC-3; SG-001, SG-002 | No dar por confirmada la ruta ccompat (v6/v7) ni la URL por ambiente; se valida contra el Apicurio local de test. |
| DISC-05 | RIESGO | SPEC-1 | Sin enmascarado; no ejecutar pruebas sobre payloads reales de producción sin revisión de Ciberseguridad. |
| DISC-06 | RIESGO | SPEC-1 (rendimiento de búsqueda) | No hay umbral numérico; la medición de performance queda como línea base sin umbral (§3). |

---

## §1 — Actores identificados

| Actor | Descripción | Acceso |
|---|---|---|
| Agente Harness AI / cliente MCP | Invoca las tools por stdio. | Tools de solo lectura del servidor. |
| QA / desarrollador | Verifica publicación, lag y contenido de mensajes. | Brokers y registry accesibles desde su máquina. |

---

## §2 — ACs, escenarios y flujos E2E (≥2 specs)

Cada `#### Scenario:` de las delta specs es un AC con ID `SPEC-N-ACk` (numeración en orden de aparición, detallada en cada Strategy Spec).

| AC / origen | ID y nombre de escenario E2E | Flujo | Tipo de flujo |
|---|---|---|---|
| SPEC-1-AC4 + SPEC-3-AC1 + SPEC-4-AC1 | SG-001 — Buscar por key un mensaje Avro y verlo decodificado sobre conexión TLS | Publicar un Avro Confluent, buscarlo por key y obtener JSON decodificado | happy_path |
| SPEC-1-AC11 + SPEC-3-AC2 | SG-002 — Verificar publicación con registry caído | La verificación devuelve el mensaje sin decodificar y con error de decodificación | alternativo |
| SPEC-1-AC1 + SPEC-2-AC1 | SG-003 — Leer mensajes no altera el lag ni los offsets de los grupos | Medir lag, leer y buscar, volver a medir | happy_path |
| SPEC-4-AC4 + SPEC-1-AC1 + SPEC-2-AC5 | SG-004 — Tools de solo lectura expuestas y operativas | Listar tools, comprobar ausencia de escritura y usar lectura, lag y grupos | happy_path |
| SPEC-1-AC9 + SPEC-4-AC7 | SG-005 — Búsqueda cortada por falla del broker | La búsqueda informa error explícito dentro del tiempo límite | negativo |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario (ID §2) | Flujo | Tipos de prueba |
|---|---|---|
| SG-001 | happy_path | Funcional, Integración API, Smoke |
| SG-002 | alternativo | Funcional, Integración API |
| SG-003 | happy_path | Funcional, Integración API, Regresión |
| SG-004 | happy_path | Funcional, Smoke, Regresión |
| SG-005 | negativo | Funcional, Integración API |

---

## §3 — Detalle de Performance (si aplica)

| Escenario | Métrica objetivo | Observaciones |
|---|---|---|
| Búsqueda por contenido (SPEC-1) | Línea base sin umbral propuesto, no hay supuesto de Discovery que lo respalde (DISC-06) | Medir registros recorridos por segundo en un topic de prueba; requiere infraestructura con volumen real. No es Funcional ni se aprueba como NFR formal. |

---

## §4 — Mapa y dependencias de Specs

### §4a — Mapa de Specs

| Spec | Versión de referencia | Vigencia | Qué resuelve | Depende de | Consumido por |
|---|---|---|---|---|---|
| SPEC-1 `kafka-message-reading` | v1 | Activa | Lectura, búsqueda y verificación de publicación sin alterar offsets | SPEC-4, SPEC-3 | SG-001..SG-005 |
| SPEC-2 `kafka-consumer-lag` | v1 | Activa | Lag y listado de grupos | SPEC-4 | SG-003, SG-004 |
| SPEC-3 `avro-schema-decoding` | v1 | Activa | Decodificación Avro con Apicurio | — | SG-001, SG-002 |
| SPEC-4 `kafka-connectivity` | v1 | Activa | TLS/SASL, solo lectura, topics | — | todos |

### §4b — Matriz de dependencias

| Escenario E2E | Specs involucradas | Dependencias indirectas | Secuencia / composición lógica |
|---|---|---|---|
| SG-001 | SPEC-1, SPEC-3, SPEC-4 | — | SPEC-4 → SPEC-1 y SPEC-3 |
| SG-002 | SPEC-1, SPEC-3 | SPEC-4 | SPEC-4 → SPEC-1 → SPEC-3 |
| SG-003 | SPEC-1, SPEC-2 | SPEC-4 | SPEC-2 (medir) → SPEC-1 → SPEC-2 (medir) |
| SG-004 | SPEC-4, SPEC-1, SPEC-2 | — | SPEC-4 → SPEC-1 y SPEC-2 en paralelo |
| SG-005 | SPEC-1, SPEC-4 | — | SPEC-4 → SPEC-1 |

### §4c — Ambientes, prioridad de ejecución y recursos operativos

| Recurso | Tipo | Prioridad del ambiente | Necesario para | Disponibilidad | Mecanismo de provisión |
|---|---|---|---|---|---|
| Local con Kafka (KRaft) del `docker-compose` | Ambiente | Requerido (local) | Todas las specs | Disponible | `docker compose up` |
| Apicurio local en el `docker-compose` | Dependencia | Requerido (local) | SPEC-3, SG-001, SG-002 | Pendiente de provisión | Se agrega al `docker-compose` durante la implementación |
| Broker Kafka local con TLS | Dependencia | Requerido (local) | SPEC-4-AC1, AC3, SG-001 | Pendiente de provisión | Listener TLS con certificado de prueba en el `docker-compose` (DISC-02) |
| Topics y mensajes Avro de prueba | Perfil | Requerido (local) | SPEC-1, SPEC-2, SPEC-3 | Pendiente de provisión | Creados por los tests de integración |
| Cluster Kafka y Apicurio de QA (AMQ Streams) | Ambiente | Opcional (QA) | Smoke, regresión y performance | Pendiente de provisión | A definir por el usuario (DISC-02, DISC-03) |
| Gestor de secretos / flags para credenciales SASL | Dependencia | No aplica (recurso no atado a ningún tipo de prueba local) | Pruebas opcionales en QA | Pendiente de provisión | A definir |

---

## §5 — Controles de habilitación y cierre

### §5a — Habilitación de planificación y ejecución

| Condición | Estado | Evidencia / referencia |
|---|---|---|
| Sin `finding_id` bloqueante vigente para el alcance GLOBAL | ❌ (DISC-02 y DISC-03 aceptados como pendientes) | discovery.md |
| Specs necesarias habilitadas | ✅ | Strategy Spec SPEC-1..SPEC-4 v1 |
| Dependencias y referencias reconciliadas | ✅ | §4 |
| AC y cobertura obligatoria definidos | ✅ | §2 / §2b |
| Casos requeridos disponibles y ejecutables | ✅ (con restricciones) | scenarios-spec v1 |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |

### §5b — Cierre global del requerimiento

| Condición | Estado de verificación | Referencia operacional |
|---|---|---|
| Cobertura global obligatoria completa | Pendiente | scan-qa.md |
| Escenarios E2E obligatorios aprobados | Pendiente | scan-qa.md |
| Sin bloqueos críticos que impidan cierre | Pendiente | hallazgos / defectos |
