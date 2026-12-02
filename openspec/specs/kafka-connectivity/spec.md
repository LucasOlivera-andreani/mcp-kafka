# kafka-connectivity Specification

## Purpose
Define cómo el servidor se conecta a Kafka (TLS y SASL) y qué herramientas expone, manteniéndolo como servidor de solo lectura.

## Requirements

### Requirement: Conexión TLS y SASL
El servidor SHALL conectarse a cada cluster usando los datos de su entrada del catálogo, por TLS cuando las direcciones usen el esquema `ssl://` (sin distinguir mayúsculas) y sin TLS con `plaintext://` o sin esquema; el catálogo no expone SASL.

#### Scenario: Conexión TLS
- **GIVEN** un cluster del catálogo con brokers `SSL://host:puerto`
- **WHEN** una tool se ejecuta contra ese cluster
- **THEN** la conexión se establece cifrada y las tools responden

#### Scenario: Conexión sin TLS con flags actuales
- **GIVEN** un cluster del catálogo con brokers `localhost:9092` o `plaintext://localhost:9092`
- **WHEN** una tool se ejecuta contra ese cluster
- **THEN** la conexión funciona sin cifrado

#### Scenario: Certificado no confiable
- **WHEN** el certificado del broker no es válido para el CA del cluster
- **THEN** se devuelve un error de conexión explícito

#### Scenario: Flags de conexión retirados
- **WHEN** el servidor se arranca con `--bootstrap-servers`, `--schema-registry-url` o `--tls-ca-file`
- **THEN** el arranque falla indicando que esos flags fueron reemplazados por el catálogo de clusters

### Requirement: Servidor de solo lectura
El servidor SHALL exponer únicamente tools de lectura. `create_topic`, `delete_topic`, `produce_message` y `consume_messages` SHALL NOT figurar en la lista de tools.

#### Scenario: Lista de tools
- **WHEN** un cliente MCP lista las tools
- **THEN** no aparecen las tools de escritura ni `consume_messages`
- **AND** aparecen las tools de topics, lag, lectura, búsqueda y verificación
- **AND** aparecen las tools de consulta del registry (`list_subjects`, `get_schema`, `list_schema_versions`, `get_schema_by_id`, `check_schema_compatibility` y `get_compatibility_config`)
- **AND** no aparece ninguna tool que registre o borre esquemas o subjects

### Requirement: Listado y descripción de topics
`list_topics` y `describe_topic` SHALL conservar su formato de texto, con `list_topics` numerando cada topic correctamente (1, 2, 3…).

#### Scenario: Numeración
- **GIVEN** un cluster con tres topics
- **WHEN** se ejecuta `list_topics`
- **THEN** los topics se numeran 1, 2 y 3

#### Scenario: Topic inexistente
- **WHEN** se describe un topic que no existe
- **THEN** se devuelve un error claro

### Requirement: Tiempos límite ante falla del broker
Toda tool SHALL responder con error explícito dentro de un tiempo límite cuando el broker sea inaccesible.

#### Scenario: Broker caído
- **WHEN** el broker no responde
- **THEN** la tool devuelve un error de conexión sin quedarse colgada
