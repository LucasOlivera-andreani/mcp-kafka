# Proposal

## Why

Cuando falla la serialización o deserialización de un mensaje, el cliente suele dar un error vago ("error de serialización", "el id N no existe") y hoy el agente que usa el MCP no puede ver qué esquema ni qué versión tiene un topic, ni si un id existe en el registry del cluster, ni si un esquema candidato es compatible: el diagnóstico se hace a mano contra Apicurio (RQTCTR-7759).

## What Changes

- Seis tools nuevas de **solo lectura** sobre Apicurio Registry (API ccompat), solo Avro:
  - `list_subjects`: subjects del registry, con filtro opcional `topic`.
  - `get_schema`: esquema, versión y `schema_id` de un `topic` (`<topic>-value` y opcionalmente `<topic>-key`) o de un `subject`; versión opcional (por defecto la última).
  - `list_schema_versions`: versiones de un subject.
  - `get_schema_by_id`: esquema por id.
  - `check_schema_compatibility`: compatibilidad de un esquema candidato contra un subject.
  - `get_compatibility_config`: nivel de compatibilidad global y del subject.
- Parámetro `cluster` **obligatorio** en las seis, con la misma validación que las tools de Kafka (error con la lista de clusters válidos).
- Errores del registry traducidos a mensajes en español que nombran el cluster (subject, versión o id inexistente); error explícito si el cluster no tiene `schema_registry_url`.
- Cliente de registry por cluster, cacheado en el pool junto con los clientes de Kafka e invalidado en `update_cluster` y `remove_cluster`; reutiliza el timeout de 10 s y el tope de tamaño de respuesta de `avro.go`.
- Ninguna tool modifica el registry (solo `GET` y el `POST` de verificación de compatibilidad, que no persiste nada).
- README con las tools nuevas y ejemplos de diagnóstico. No hay cambios **BREAKING**.

## Capabilities

### New Capabilities
- `schema-registry-queries`: consulta de solo lectura de subjects, esquemas Avro, versiones, esquema por id, compatibilidad y configuración de compatibilidad del registry de un cluster del catálogo, con errores accionables.

### Modified Capabilities
- `kafka-connectivity`: el conjunto de tools expuestas pasa a incluir las seis tools de registry, todas de solo lectura.

## Impact

- Código: nuevo `kafka/registry.go` (cliente de registry), nuevo `handler_registry.go` y registro en `tools.go`, `pool.go` (cliente de registry por cluster y su invalidación), `TestRegisterToolsReadOnly`, `README.md`.
- Dependencias: ninguna nueva (biblioteca estándar y `hamba/avro` ya presente).
- Contrato MCP: se agregan 6 tools; las existentes no cambian.
- Sistemas: Apicurio Registry de cada cluster (API ccompat, sin autenticación, igual que hoy).
- Pendiente aceptado de Discovery: DISC-01 (comportamiento real de `/compatibility` y `/config` sin verificar; restringe `check_schema_compatibility` y `get_compatibility_config`). Riesgos informados: DISC-02 (contexto corporativo no consultado) y DISC-03 (falsos positivos del filtro de `list_subjects`).

## Contexto corporativo consultado

### MCP `overmind` (Mente Colmena)

| Qué se consultó | Qué se obtuvo | Cómo impacta en el plan |
|---|---|---|
| Encuadre técnico (template, estándar, tech) | No consultado: `overmind` no respondió (error de conexión, probable falta de VPN) y el usuario indicó avanzar con lo conocido del proyecto (DISC-02). | Se sigue en Go sobre este repositorio, como en RQTCTR-7757. |
| Reutilización (apps similares por template y layer) | No consultado (ídem). En RQTCTR-7757 no había componentes reutilizables. | Se reutiliza el código del repositorio. |
| Impacto (DEPENDS_ON entrante y saliente) | No consultado (ídem). | Dependencia externa: Apicurio por cluster; riesgo de conectividad. |
| Hallazgos de QA previos abiertos | No consultado (ídem). | Ninguno. |

### Skills corporativas

**Uso de ux-designer (clasificación de discovery.md):** No aplica (backend exclusivo, servidor MCP sin interfaz).

| Skill | catalogVersion recibida | Recursos consultados (URI) | Qué se obtuvo / pendiente | Cómo impacta en el plan |
|---|---|---|---|---|
| Arquitectura (según tecnología y template) | No consultada (MCP `atlas` sin respuesta) | Ninguno | PENDIENTE. En RQTCTR-7757 se verificó que no hay skill para Go sin template. | Sin guía corporativa; se sigue lo decidido en Discovery. |
| UX/UI | No consultada | Ninguno | No aplica. | Ninguno. |
| Calidad (calidad) | No disponible (MCP `atlas` sin respuesta) | Ninguno | PENDIENTE. Sin versión inventada. | Sin umbrales corporativos; no se inventan. |
| Ciberseguridad (seguridad) | No disponible (MCP `atlas` sin respuesta) | Ninguno | PENDIENTE. Sin versión inventada. | Sin catálogo corporativo; la validación de entradas se resuelve en el diseño. |

### Reutilización detectada

No se consultó el catálogo corporativo. Se reutiliza este repositorio: el cliente HTTP, el timeout y el tope de tamaño de `kafka/avro.go`; el pool y el catálogo de clusters de RQTCTR-7757 (`pool.go`, `catalog`); el patrón de handlers y de logging de las tools existentes; y el `docker-compose` con Apicurio local para las pruebas.
