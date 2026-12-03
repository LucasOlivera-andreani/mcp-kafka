# mcp-kafka

A Model Context Protocol (MCP) server for performing Kafka client operations from AI assistants.

## Overview

mcp-kafka provides a bridge between AI assistants and Apache Kafka, allowing them to interact with Kafka clusters through the Model Context Protocol. This tool enables AI assistants to create, manage, and interact with Kafka topics and messages directly.

[Here is a short video demo on youtube](https://youtu.be/Jw39kJJOCck)

![mcp-kafka-demo](./static/demo.gif)

## Features

The mcp-kafka server provides the following Kafka operations:

El servidor es de **solo lectura** y usa franz-go.

- **Cluster catalog**: `list_clusters`, `add_cluster`, `update_cluster`, `remove_cluster` (ver más abajo)
- **Schema Registry (Apicurio)**: `list_subjects`, `get_schema`, `list_schema_versions`, `get_schema_by_id`, `check_schema_compatibility`, `get_compatibility_config` (ver "Avro con Apicurio Registry")
- **List Topics**: lista los topics del cluster
- **Describe Topic**: detalle de un topic, con sus particiones
- **List Consumer Groups** (`list_consumer_groups`): grupos de consumo con su estado; parámetro opcional `topic` para filtrar por topic consumido
- **Get Consumer Lag** (`get_consumer_lag`): por `group` (y `topic` opcional) devuelve offset confirmado, offset final y lag por partición, más el total. Informa "sin offsets confirmados" si el grupo no tiene commits y error si el grupo no existe. Solo consulta; nunca confirma ni modifica offsets.
- **Read Messages** (`read_messages`): lee `limit` mensajes (default 10, máx. 1000) de `topic`/`partition` desde `offset`, sin grupo de consumo ni commit. Valida el rango de offsets y la partición. Cada mensaje trae topic, partición, offset, key, value, headers y timestamp.
- **Search Messages** (`search_messages`): busca en todas las particiones (o en `partitions`) por `key` exacta, `contains` o `not_contains` sobre el value (texto o Avro decodificado a JSON, distingue mayúsculas; los filtros se combinan con AND). Los nulos y los no interpretables no cumplen `contains` ni `not_contains`. Recorre cada partición hasta el offset final capturado al empezar, acotado por `max_results` (default 100, máx. 1000), `timeout_seconds` (tope `--search-timeout`, default 30 s) y `start_offset` opcional. Responde `truncated` y el último offset recorrido por partición.
- **Wait For Message** (`wait_for_message`): espera hasta `timeout_seconds` (tope `--wait-max-timeout`, default 60 s; informa `effective_timeout` y `timeout_capped`) un mensaje con la `key` dada en cualquier partición, desde "ahora" (default), `from_offset` o `since` (RFC3339). Para verificar que se publicó algo.

Los values se devuelven con tope de 8 KiB por mensaje (`value_truncated`); el filtro se evalúa sobre el value completo.

Las tools de escritura (create/delete topic, produce) permanecen implementadas pero deshabilitadas (no se registran).

**BREAKING:** `consume_messages` ya no se expone; la lectura sin commit de offsets llega con `read_messages`/`search_messages`.

## Catálogo de clusters

Cada cluster es un par Kafka + Apicurio con nombre. **Todas las tools de Kafka exigen el parámetro `cluster`** (sin default implícito): el agente siempre declara contra qué cluster opera. Si falta o no existe, el error lista los clusters disponibles.

Defaults de la compañía (embebidos): `test`, `qa`, `prod-aks`, `prod-cce`. Los hosts de `qa`, `prod-aks` y `prod-cce` están **sin verificar** (`verified: false` en `list_clusters`); confirmalos con `update_cluster`. Un default puede sobrescribirse pero no borrarse: `remove_cluster` sobre un override restaura el valor original.

Tools de gestión: `list_clusters`, `add_cluster`, `update_cluster`, `remove_cluster`. No aceptan credenciales (SASL queda fuera del catálogo). Los cambios se persisten en `--clusters-file` (default `<dir de config del usuario>/mcp-kafka/clusters.json`) con escritura atómica.

**BREAKING:** se eliminan los flags `--bootstrap-servers`, `--schema-registry-url`, `--tls-ca-file`, `--username`, `--password` y `--sasl-mechanism`; usar el catálogo. Un flag desconocido hace fallar el arranque.

## Installation

### Downloading a release

The latest published stable release is available at
`https://github.com/LucasOlivera-andreani/mcp-kafka/releases/latest`.
Its executables have stable names, so an installer can download them directly:

- Linux x86-64: `https://github.com/LucasOlivera-andreani/mcp-kafka/releases/latest/download/mcp-kafka-linux-amd64`
- Linux ARM64: `https://github.com/LucasOlivera-andreani/mcp-kafka/releases/latest/download/mcp-kafka-linux-arm64`
- Windows x86-64: `https://github.com/LucasOlivera-andreani/mcp-kafka/releases/latest/download/mcp-kafka-windows-amd64.exe`
- Windows ARM64: `https://github.com/LucasOlivera-andreani/mcp-kafka/releases/latest/download/mcp-kafka-windows-arm64.exe`

The release also contains `SHA256SUMS` at
`https://github.com/LucasOlivera-andreani/mcp-kafka/releases/latest/download/SHA256SUMS`.
Installers should verify the downloaded executable against this file. When
downloading both files, resolve the latest release once and use its versioned
asset URLs to avoid mixing files if a new release is published concurrently.
The GitHub API exposes the release tag and assets at
`https://api.github.com/repos/LucasOlivera-andreani/mcp-kafka/releases/latest`.
If the repository is private, access to the release and its assets requires
GitHub authentication.
On Linux, make the downloaded executable runnable with `chmod +x`.

To publish a release, push a stable semantic version tag, for example:

```bash
git tag v1.0.0
git push origin v1.0.0
```

The release workflow tests the project, builds all four executables and
publishes them under the tag. `latest` points to the highest published stable
`vX.Y.Z` version, even when releases are published out of order. Concurrent
release runs are serialized (up to 100 can wait; additional runs are
canceled). Prerelease tags are not supported.

### Prerequisites

- Go 1.26 or higher (only required when building from source)
- Acceso de red a algún cluster del catálogo

### Building from Source

1. Clone the repository:
   ```bash
   git clone https://github.com/kanapuli/mcp-kafka.git
   cd mcp-kafka
   ```

2. Build the application:
   ```bash
   make build
   ```

3. Optionally, build for a specific platform:
   ```bash
   make build GOOS=darwin GOARCH=arm64
   ```

### Installing as a Claude Desktop Tool

To use mcp-kafka with Claude Desktop:

1. Build the application as mentioned above.

2. Place the executable in a location included in your system PATH or in a dedicated tools directory.

3. Please follow this [Claude Desktop Tool Installation Guide](https://modelcontextprotocol.io/quickstart/user) to install the tool.

The JSON to be added to the claude_desktop_config.json file is as follows (la conexión vive en el catálogo, no en args):

```json
{
  "mcpServers": {
    "kafka": {
      "command": "/Your-mcp-kafka-executable-path/mcp-kafka",
      "args": [],
      "env": {}
    }
  }
}
```

## Configuration

The mcp-kafka tool accepts the following configuration parameters:

| Parameter | Description | Default |
|-----------|-------------|---------|
| topic | Topic to interact with | (required) |
| num_partitions | Number of partitions for topic creation | (optional) |
| replication_factor | Replication factor for topic creation | (optional) |
| produce_message_key | Key for produced messages | (optional) |
| produce_message_value | Value for produced messages | (optional) |
| produce_message_headers | Headers for produced messages | (optional) |
| consumer_timeout | Timeout in seconds for message consumption | 10 |

These parameters will be automatically derived from your Natural language message to the LLM.


### CLI flags for the mcp-kafka tool

```
--consumer-group-id=mcp-kafka-consumer-group
--clusters-file=/ruta/clusters.json   # opcional; overrides y clusters propios
--request-timeout=10s
--search-timeout=30s
--wait-max-timeout=60s
```

TLS se activa con el esquema `ssl://` en `bootstrap_servers` del cluster (ej. `SSL://host:443`); sin esquema o con `plaintext://` no se usa TLS. No se pueden mezclar esquemas. El certificado del broker siempre se verifica; para una CA propia usar `tls_ca_file`.

Entorno local de prueba con TLS: `go run ./tools/gencerts` genera `certs/` y `docker compose up -d broker` expone `ssl://localhost:9093`; agregarlo con `add_cluster`.

### Avro con Apicurio Registry

Los values con formato Confluent (byte `0x00` + id de schema de 4 bytes) se decodifican a JSON consultando el registry. `schema_registry_url` (del cluster) es la base de la API ccompat: con Apicurio 3 es `http://host:PUERTO/apis/ccompat/v7` (Apicurio 2.x usa `v6`). El registry se consulta sin credenciales; los schemas se cachean por id en memoria. Si el registry falla o el id no existe, el mensaje se devuelve sin decodificar junto con el error. Sin URL de registry válida los values Avro se devuelven sin decodificar y con una advertencia. Las respuestas del registry tienen tope de 1 MiB y timeout de 10 s.

#### Tools de Schema Registry (solo lectura, solo Avro)

Todas exigen `cluster` y consultan el registry de ese cluster: `list_subjects` (filtro opcional por `topic`), `get_schema` (por `topic` → `<topic>-value`, `include_key` para la clave, o por `subject`; `version` opcional), `list_schema_versions`, `get_schema_by_id`, `check_schema_compatibility` (no registra nada) y `get_compatibility_config`. Para diagnosticar un error de (de)serialización: `get_schema` del topic para ver versión y `schema_id`, y `get_schema_by_id` con el id que reporta el error. Schemas no Avro se rechazan.

Para probar localmente: `docker compose up -d apicurio broker` y `go run ./tools/loadavro` (registra un schema y publica 5 mensajes Avro en `test-avro`).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

[MIT License](LICENSE)

## Acknowledgments

- Built using the [MCP Golang library](https://github.com/metoro-io/mcp-golang)
