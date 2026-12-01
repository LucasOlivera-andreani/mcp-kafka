# Spec Delta

## MODIFIED Requirements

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
