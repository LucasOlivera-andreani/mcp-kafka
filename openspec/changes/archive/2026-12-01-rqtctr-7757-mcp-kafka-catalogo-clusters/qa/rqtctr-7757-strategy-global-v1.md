# Test Strategy GLOBAL — MCP Kafka: catálogo de clusters (Kafka + Apicurio) con nombre y configuración dinámica

> **Versión:** v1 — archivo `rqtctr-7757-strategy-global-v1.md`. Composición vigente: Strategy Spec SPEC-1 v1, SPEC-2 v1; Scenarios Global v1.

## Metadatos

| Campo | Valor |
|---|---|
| Requerimiento | RQTCTR-7757 — MCP Kafka: catálogo de clusters (Kafka + Apicurio) con nombre y configuración dinámica |
| Nivel | GLOBAL |
| Specs de referencia | SPEC-1 `cluster-catalog` v1 (Activa, nueva); SPEC-2 `kafka-connectivity` v1 (Activa, delta MODIFIED sobre la spec vigente de RQTCTR-7755) |
| Estado de resolución | Parcialmente resuelto (HABILITADO_CON_PENDIENTES_ACEPTADOS en Discovery) |
| Estado de habilitación | Habilitada con observaciones |

---

## Precondiciones de entrada y consumo de Discovery

Discovery cerró el 2026-12-01 con `HABILITADO_CON_PENDIENTES_ACEPTADOS` para la referencia RQTCTR-7757 (updated 2026-12-01T18:22:38.473-0300). Las definiciones resueltas (DISC-02 a DISC-05) no se reabren. La planificación no inventa hosts verificados de qa ni de prod, ni umbrales de rendimiento.

---

## Hallazgos de Discovery con impacto transversal

| finding_id | Clasificación | Alcance afectado (specs / escenarios) | Restricción aplicable |
|---|---|---|---|
| DISC-01 | B-TEC | SPEC-1 (defaults qa, prod-aks, prod-cce); SG-001 sobre clusters reales | Los defaults de qa y prod no se declaran validados hasta verificar conectividad; las pruebas locales usan los brokers del `docker-compose` y el cluster `test` solo como prueba opcional. |
| DISC-06 | RIESGO | SPEC-1 (alta y actualización) | La revisión de seguridad de `add_cluster` queda pendiente (skill `seguridad` no disponible); `error_guessing` sobre hosts arbitrarios y credenciales. |
| DISC-08 | RIESGO | SPEC-1 (clientes bajo demanda) | Sin `-race` (no hay cgo): la concurrencia se prueba con ejecuciones repetidas de alta, baja y uso simultáneos. |

---

## §1 — Actores identificados

| Actor | Descripción | Acceso |
|---|---|---|
| Agente / cliente MCP | Invoca las tools por stdio, declarando el cluster. | Tools del servidor. |
| Desarrollador / QA | Consulta ambientes y administra el catálogo. | Archivo de catálogo local, brokers y registries accesibles desde su máquina. |

---

## §2 — ACs, escenarios y flujos E2E (≥2 specs)

Cada `#### Scenario:` de las delta specs es un AC con ID `SPEC-N-ACk` (numeración en orden de aparición, detallada en cada Strategy Spec).

| AC / origen | ID y nombre de escenario E2E | Flujo | Tipo de flujo |
|---|---|---|---|
| SPEC-1-AC5 + SPEC-2-AC1 | SG-001 — Consultar un cluster con TLS elegido por nombre | Elegir por nombre un cluster `SSL://` del catálogo y ejecutar una tool con datos decodificados con su Apicurio | happy_path |
| SPEC-1-AC10 + SPEC-2-AC2 | SG-002 — Agregar un Kafka local y consultarlo sin reiniciar | Alta de un cluster sin TLS con `add_cluster` y consulta inmediata | alternativo |
| SPEC-1-AC8 + SPEC-2-AC1 | SG-003 — Un cluster caído no afecta a los demás | Un cluster no responde y otro del catálogo sigue operativo | negativo |
| SPEC-1-AC5 + SPEC-2-AC3 | SG-004 — Certificado no confiable en un cluster del catálogo | Error de conexión explícito del cluster elegido | negativo |

---

## §2b — Cobertura: escenarios × tipos de prueba

| Escenario (ID §2) | Flujo | Tipos de prueba |
|---|---|---|
| SG-001 | happy_path | Funcional, Integración API, Smoke |
| SG-002 | alternativo | Funcional, Integración API, Regresión |
| SG-003 | negativo | Funcional, Integración API, Concurrencia |
| SG-004 | negativo | Funcional, Integración API |

---

## §3 — Detalle de Performance (si aplica)

| Escenario | Métrica objetivo | Observaciones |
|---|---|---|
| Reutilización del cliente (SPEC-1-AC7) | Sin umbral definido en Discovery | No se inventa umbral; se verifica funcionalmente que no se abre una conexión nueva. La medición de rendimiento de búsqueda quedó definida en RQTCTR-7755. |

---

## §4 — Mapa y dependencias de Specs

### §4a — Mapa de Specs

| Spec | Versión de referencia | Vigencia | Qué resuelve | Depende de | Consumido por |
|---|---|---|---|---|---|
| SPEC-1 `cluster-catalog` | v1 | Activa | Catálogo, defaults, `cluster` obligatorio, gestión y persistencia | SPEC-2 | SG-001..SG-004 |
| SPEC-2 `kafka-connectivity` | v1 | Activa | Conexión TLS/sin TLS por entrada y retiro de flags | — | SG-001..SG-004 |

### §4b — Matriz de dependencias

| Escenario E2E | Specs involucradas | Dependencias indirectas | Secuencia / composición lógica |
|---|---|---|---|
| SG-001 | SPEC-1, SPEC-2 | — | SPEC-1 (resolver el cluster) → SPEC-2 (conectar por TLS) |
| SG-002 | SPEC-1, SPEC-2 | — | SPEC-1 (alta) → SPEC-1 (resolver) → SPEC-2 (conexión sin TLS) |
| SG-003 | SPEC-1, SPEC-2 | — | SPEC-2 (falla en el cluster A) en paralelo con SPEC-1 → SPEC-2 (cluster B) |
| SG-004 | SPEC-1, SPEC-2 | — | SPEC-1 → SPEC-2 |

### §4c — Ambientes, prioridad de ejecución y recursos operativos

| Recurso | Tipo | Prioridad del ambiente | Necesario para | Disponibilidad | Mecanismo de provisión |
|---|---|---|---|---|---|
| Local con Kafka (KRaft) del `docker-compose` | Ambiente | Requerido (local) | SPEC-1, SPEC-2 | Disponible | `docker compose up` |
| Listener TLS del broker local (`ssl://localhost:9093`) con CA de prueba | Dependencia | Requerido (local) | SPEC-2-AC1, AC3; SG-001, SG-004 | Disponible | Ya provisto en el `docker-compose` y `certs/` de RQTCTR-7755 |
| Apicurio local (`ccompat/v7`) | Dependencia | Requerido (local) | SPEC-1-AC5; SG-001 | Disponible | `docker-compose` |
| Archivo de catálogo temporal por prueba | Perfil | Requerido (local) | SPEC-1 (alta, actualización, baja, persistencia) | Pendiente de provisión | Cada prueba crea su propio archivo en un directorio temporal con `--clusters-file` |
| Segundo broker local o puerto sin servicio para simular un cluster caído | Dependencia | Requerido (local) | SPEC-1-AC8; SG-003 | Pendiente de provisión | Puerto sin servicio y el broker local como cluster sano |
| Cluster `test` real (AMQ Streams) y su Apicurio | Ambiente | Opcional (test) | Smoke de SG-001 | Pendiente de provisión (acceso no verificado, DISC-01) | Verificación manual por el usuario desde su máquina |
| Clusters `qa`, `prod-aks`, `prod-cce` reales | Ambiente | Opcional (QA / prod) | Verificación de los defaults (DISC-01) | Pendiente de provisión | A verificar por el usuario antes de declararlos válidos |

---

## §5 — Controles de habilitación y cierre

### §5a — Habilitación de planificación y ejecución

| Condición | Estado | Evidencia / referencia |
|---|---|---|
| Sin `finding_id` bloqueante vigente para el alcance GLOBAL | ❌ (DISC-01 aceptado como pendiente, con restricción) | discovery.md |
| Specs necesarias habilitadas | ✅ | Strategy Spec SPEC-1 y SPEC-2 v1 |
| Dependencias y referencias reconciliadas | ✅ | §4 |
| AC y cobertura obligatoria definidos | ✅ | §2 / §2b |
| Casos requeridos disponibles y ejecutables | ✅ (con restricciones sobre clusters reales) | scenarios-spec v1 |
| Pendientes aceptados con restricción registrada | ✅ | discovery.md |

### §5b — Cierre global del requerimiento

| Condición | Estado de verificación | Referencia operacional |
|---|---|---|
| Cobertura global obligatoria completa | Pendiente | scan-qa.md |
| Escenarios E2E obligatorios aprobados | Pendiente | scan-qa.md |
| Sin bloqueos críticos que impidan cierre | Pendiente | hallazgos / defectos |
