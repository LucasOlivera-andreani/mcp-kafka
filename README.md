# mcp-kafka

A Model Context Protocol (MCP) server for performing Kafka client operations from AI assistants.

## Overview

mcp-kafka provides a bridge between AI assistants and Apache Kafka, allowing them to interact with Kafka clusters through the Model Context Protocol. This tool enables AI assistants to create, manage, and interact with Kafka topics and messages directly.

[Here is a short video demo on youtube](https://youtu.be/Jw39kJJOCck)

![mcp-kafka-demo](./static/demo.gif)

## Features

The mcp-kafka server provides the following Kafka operations:

El servidor es de **solo lectura** y usa franz-go.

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

## Installation

### Prerequisites

- Go 1.24 or higher
- A running Kafka cluster (default connection: localhost:9092)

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

The JSON to be added to the claude_desktop_config.json file is as follows,
Use the right username and password for SASL login. Leave them empty for PLAINTEXT authentication.

```json
{
  "mcpServers": {
    "kafka": {
	    "command": "/Your-mcp-kafka-executable-path/mcp-kafka-darwin-arm64",
      "args": [
          "--bootstrap-servers=localhost:9092",
          "--consumer-group-id=mcp-kafka-consumer-group",
          "--username=",
          "--password="
        ],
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

The following flags should be used to configure the Kafka client:

```
--bootstrap-servers=localhost:9092
--consumer-group-id=mcp-kafka-consumer-group
--username='your_sasl_username'
--password='your_sasl_password'
--sasl-mechanism=PLAIN            # PLAIN | SCRAM-SHA-256 | SCRAM-SHA-512
--tls-ca-file=/ruta/ca.pem        # CA adicional para TLS
--request-timeout=10s
--search-timeout=30s
--wait-max-timeout=60s
--schema-registry-url=http://localhost:8081/apis/ccompat/v7   # Apicurio (API compatible con Confluent), sin autenticación

```

TLS se activa con el esquema `ssl://` en los brokers (`--bootstrap-servers=ssl://host:9093`); sin esquema o con `plaintext://` no se usa TLS. No se pueden mezclar esquemas. El certificado del broker siempre se verifica.

Entorno local de prueba con TLS: `go run ./tools/gencerts` genera `certs/` y `docker compose up -d broker` expone `ssl://localhost:9093`.

### Avro con Apicurio Registry

Los values con formato Confluent (byte `0x00` + id de schema de 4 bytes) se decodifican a JSON consultando el registry. `--schema-registry-url` es la base de la API ccompat: con Apicurio 3 es `http://host:PUERTO/apis/ccompat/v7` (Apicurio 2.x usa `v6`). El registry se consulta sin credenciales; los schemas se cachean por id en memoria. Si el registry falla o el id no existe, el mensaje se devuelve sin decodificar junto con el error. Sin URL configurada los values Avro se devuelven sin decodificar y con una advertencia. Las respuestas del registry tienen tope de 1 MiB y timeout de 10 s.

Para probar localmente: `docker compose up -d apicurio broker` y `go run ./tools/loadavro` (registra un schema y publica 5 mensajes Avro en `test-avro`).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

[MIT License](LICENSE)

## Acknowledgments

- Built using the [MCP Golang library](https://github.com/metoro-io/mcp-golang)
