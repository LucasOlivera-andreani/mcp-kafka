# kafka-connectivity Specification

## Purpose
Define cómo el servidor se conecta a Kafka (TLS y SASL) y qué herramientas expone, manteniéndolo como servidor de solo lectura.

## Requirements

### Requirement: Conexión TLS y SASL
El servidor SHALL conectarse por TLS cuando las direcciones de brokers usen el esquema `ssl://` y SHALL admitir autenticación SASL configurable, sin romper los flags de conexión actuales.

#### Scenario: Conexión TLS
- **GIVEN** brokers indicados con `ssl://host:puerto`
- **WHEN** el servidor se conecta
- **THEN** la conexión se establece cifrada y las tools responden

#### Scenario: Conexión sin TLS con flags actuales
- **WHEN** se usan los flags actuales de brokers y credenciales sin `ssl://`
- **THEN** la conexión funciona como antes

#### Scenario: Certificado no confiable
- **WHEN** el certificado del broker no es válido para el CA configurado
- **THEN** se devuelve un error de conexión explícito

### Requirement: Servidor de solo lectura
El servidor SHALL exponer únicamente tools de lectura. `create_topic`, `delete_topic`, `produce_message` y `consume_messages` SHALL NOT figurar en la lista de tools.

#### Scenario: Lista de tools
- **WHEN** un cliente MCP lista las tools
- **THEN** no aparecen las tools de escritura ni `consume_messages`
- **AND** aparecen las tools de topics, lag, lectura, búsqueda y verificación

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
