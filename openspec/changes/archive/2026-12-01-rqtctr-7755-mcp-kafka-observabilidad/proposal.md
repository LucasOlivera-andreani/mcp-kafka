# Proposal

## Why

El MCP de Kafka no permite revisar un flujo asíncrono (¿se publicó el mensaje?, ¿hay lag?, ¿qué contiene el mensaje?): no informa lag, su consumo muta offsets de un grupo persistente, no busca por key/offset/contenido y no decodifica Avro de Apicurio. Harness AI y QA hoy dependen de AKHQ de forma manual (RQTCTR-7755).

## What Changes

- El servidor pasa a ser de **solo lectura**: `create_topic`, `delete_topic` y `produce_message` dejan de registrarse como tools; su código se conserva y se migra.
- **BREAKING:** `consume_messages` deja de exponerse (muta offsets del grupo); se reemplaza por lectura y búsqueda sin grupo ni commit.
- Migración del cliente de Sarama a **franz-go** (admin con `kadm`, producer y consumer).
- Nuevas tools: consumer lag, lectura por topic/partición/offset, búsqueda por key y por contenido (contiene / no contiene) con lectura paralela por partición, y espera/verificación de publicación por key.
- Decodificación Avro (estándar Confluent) contra Apicurio (API compatible, sin autenticación); mensajes sin byte mágico como texto; tombstones como nulo.
- Respuestas JSON estructuradas; conectividad TLS (`ssl://`) y SASL.
- Corrección de la numeración de `list_topics`; tests y Apicurio en el `docker-compose`; README.

## Capabilities

### New Capabilities
- `kafka-message-reading`: lectura y búsqueda de mensajes sin alterar offsets (por offset, key, contenido; verificación de publicación; `truncated`).
- `kafka-consumer-lag`: consulta de lag por grupo, topic y partición, con total y estados sin offsets.
- `avro-schema-decoding`: decodificación Avro Confluent contra Apicurio y detección de formato.
- `kafka-connectivity`: conexión TLS/SASL y modo de solo lectura de las tools expuestas (incluye `list_topics` y `describe_topic`).

### Modified Capabilities
<!-- Sin specs vigentes en openspec/specs/. -->

## Impact

- Código: `main.go`, `handler.go`, `kafka/*.go` (reescritura sobre franz-go), nuevos paquetes de búsqueda y registry.
- Dependencias: se agrega `twmb/franz-go` (+ `kadm`) y un cliente de schemas/Avro (p. ej. `hamba/avro`); se retira `IBM/sarama`.
- Contrato MCP: se retiran 4 tools y se agregan nuevas; clientes que usen `consume_messages` se ven afectados.
- Sistemas: Kafka (AMQ Streams) por TLS y Apicurio de test/qa/prod (sin autenticación).
- Pendientes aceptados de Discovery: DISC-02 (SASL/CA/broker TLS), DISC-03 (ruta ccompat y URL por ambiente), DISC-05 (sin enmascarado), DISC-06 (meta de rendimiento), DISC-07 (HU padre).

## Contexto corporativo consultado

### MCP `overmind` (Mente Colmena)

| Qué se consultó | Qué se obtuvo | Cómo impacta en el plan |
|---|---|---|
| Encuadre técnico (template, estándar, tech) | `mcp-kafka` no está registrada como Application en Overmind. Los MCP corporativos son .NET `platform-mcp-server`; existen apps Go con `architecture-it/gPlatform-Template-Api`. | Sin estándar que verificar; la decisión de seguir en Go es del usuario (Discovery). |
| Reutilización (apps similares por template y layer) | Apps `kafka*` son workers/APIs .NET (`kafkadeadline-*`, `kafkagateway`, etc.); ninguna es un MCP de observabilidad Kafka. | No hay componente reutilizable; se construye sobre este repo. |
| Impacto (DEPENDS_ON entrante y saliente) | Sin nodo, sin dependencias registradas. Dependencias externas conocidas: Kafka y Apicurio por ambiente (`amq-streams-<ambiente>`). | Dependencias externas tratadas como riesgo de conectividad. |
| Hallazgos de QA previos abiertos | Sin nodo, sin hallazgos. | Ninguno. |

### Skills corporativas

**Uso de ux-designer (clasificación de discovery.md):** No aplica (cambio exclusivamente backend).

| Skill | catalogVersion recibida | Recursos consultados (URI) | Qué se obtuvo / pendiente | Cómo impacta en el plan |
|---|---|---|---|---|
| Arquitectura (según tecnología y template) | No informada | Ninguno | No hay skill para este stack (Go sin template; `platform-net` aplica solo a .NET). | Sin guía corporativa; se sigue lo decidido en Discovery. |
| UX/UI | No consultada | Ninguno | No aplica. | Ninguno. |
| Calidad (calidad) | No informada (`skills_list` sin resultados) | Ninguno | Skill aún no disponible. Insumos PENDIENTES. | Sin umbrales corporativos; no se inventan. |
| Ciberseguridad (seguridad) | No informada (`skills_list` sin resultados) | Ninguno | Skill aún no disponible. Insumos PENDIENTES. | Riesgo de datos sensibles (DISC-05) queda como pendiente. |

### Reutilización detectada

No hay aplicaciones ni componentes corporativos reutilizables. Se reutiliza este repositorio (`mcp-kafka`, fork de `kanapuli/mcp-kafka`), el `docker-compose` existente y la lógica de tools del handler.
