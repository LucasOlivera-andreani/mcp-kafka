# Proposal

## Why

El MCP solo conecta a un cluster por proceso, definido por flags, así que consultar otro ambiente exige reconfigurarlo y reiniciarlo, y cada dev copia a mano las URLs de Kafka y Apicurio. Hace falta que el MCP conozca los clusters de la compañía, que el agente elija el cluster en cada consulta y que se puedan incorporar más servidores (RQTCTR-7757).

## What Changes

- Nuevo **catálogo de clusters con nombre**: cada entrada es el par Kafka + Apicurio (`name`, `bootstrap_servers`, `schema_registry_url`, `tls_ca_file` opcional).
- Cuatro clusters **embebidos por defecto**: `test`, `qa`, `prod-aks` y `prod-cce`.
- Persistencia de los cambios en un archivo JSON de usuario (ruta por defecto en el perfil del usuario, configurable con `--clusters-file`) que se superpone a los defaults; escritura atómica.
- Parámetro `cluster` **obligatorio** en las 7 tools de Kafka; sin él, o con un nombre inexistente, la tool devuelve un error con la lista de clusters válidos.
- Nuevas tools de gestión: `list_clusters`, `add_cluster`, `update_cluster` y `remove_cluster`. Los defaults se pueden sobrescribir pero no borrar.
- Clientes franz-go creados **bajo demanda** y cacheados por cluster; `update_cluster` y `remove_cluster` cierran el cliente cacheado.
- **BREAKING:** se eliminan los flags `--bootstrap-servers`, `--schema-registry-url` y `--tls-ca-file`; las configuraciones MCP existentes que los usan dejan de funcionar. Se conservan los flags de timeouts y se agrega `--clusters-file`.
- El MCP sigue **solo lectura** sobre los brokers; SASL no se expone en el catálogo (su código se conserva).
- README actualizado con el catálogo, las tools de gestión y la migración de flags.

## Capabilities

### New Capabilities
- `cluster-catalog`: catálogo de clusters con nombre (defaults embebidos, archivo de usuario, validación), selección obligatoria de cluster en las tools de Kafka (con Apicurio propio por cluster), gestión con `list/add/update/remove_cluster` y ciclo de vida de clientes bajo demanda.

### Modified Capabilities
- `kafka-connectivity`: la conexión se resuelve desde el catálogo y no desde flags; se retira el requisito de conservar los flags de conexión.

## Impact

- Código: `main.go` (flags y registro), `tools.go` y `handler*.go` (resolución del cluster en cada tool, `Request` con `cluster`), nuevo paquete de catálogo, `kafka/config.go` (reutiliza `ParseBrokers`), `README.md`.
- Dependencias: ninguna nueva (solo biblioteca estándar y franz-go ya presente).
- Contrato MCP: las 7 tools de Kafka exigen `cluster`; se agregan 4 tools; se retiran 3 flags.
- Sistemas: Kafka (AMQ Streams) y Apicurio de test, qa y prod por TLS; archivo local de configuración del usuario.
- Pendiente aceptado de Discovery: DISC-01 (hosts de qa, prod-aks y prod-cce y versión `ccompat` no verificados). Riesgos informados: DISC-06 a DISC-09.

## Contexto corporativo consultado

### MCP `overmind` (Mente Colmena)

| Qué se consultó | Qué se obtuvo | Cómo impacta en el plan |
|---|---|---|
| Encuadre técnico (template, estándar, tech) | `health` OK. `mcp-kafka` no está registrada como Application. Los MCP corporativos son .NET `platform-mcp-server` (`borrar-mcp`, `mcp-manager`, etc.). | Sin estándar que verificar; se sigue en Go, decisión del usuario en RQTCTR-7755. |
| Reutilización (apps similares por template y layer) | Apps `kafka*` son workers/APIs .NET (`kafkadeadline-*`, `kafkagateway`, `kafkaflexstream-*`); ninguna es un MCP con catálogo de clusters. | No hay componente reutilizable; se construye sobre este repositorio. |
| Impacto (DEPENDS_ON entrante y saliente) | Sin nodo, sin dependencias registradas. Dependencias externas: Kafka y Apicurio por ambiente (`amq-streams-<ambiente>`). | Dependencias externas tratadas como riesgo de conectividad. |
| Hallazgos de QA previos abiertos | Sin nodo, sin hallazgos. | Ninguno. |
| Doc "Acceso a Kafka" y perfiles gitops (consultado en Discovery) | URLs por ambiente, con divergencias de dominio y de versión `ccompat`. | Origen de los defaults; divergencias registradas en DISC-01. |

### Skills corporativas

**Uso de ux-designer (clasificación de discovery.md):** No aplica (cambio exclusivamente backend).

| Skill | catalogVersion recibida | Recursos consultados (URI) | Qué se obtuvo / pendiente | Cómo impacta en el plan |
|---|---|---|---|---|
| Arquitectura (según tecnología y template) | No informada | Ninguno | No hay skill para este stack (Go sin template; `platform-net` aplica solo a .NET). | Sin guía corporativa; se sigue lo decidido en Discovery. |
| UX/UI | No consultada | Ninguno | No aplica. | Ninguno. |
| Calidad (calidad) | No informada (`skills_list` sin resultados) | Ninguno | Skill aún no disponible. Insumos PENDIENTES. | Sin umbrales corporativos; no se inventan. |
| Ciberseguridad (seguridad) | No informada (`skills_list` sin resultados) | Ninguno | Skill aún no disponible. Insumos PENDIENTES. | La revisión de seguridad de `add_cluster` (DISC-06) queda pendiente. |

### Reutilización detectada

No hay aplicaciones ni componentes corporativos reutilizables. Se reutiliza este repositorio: `ParseBrokers` (`kafka/config.go`), las opciones del cliente (`kafka/options.go`), los handlers de las 7 tools y el `docker-compose` existente.
