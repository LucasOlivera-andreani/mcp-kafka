# Spec Delta

## MODIFIED Requirements

### Requirement: Servidor de solo lectura
El servidor SHALL exponer únicamente tools de lectura. `create_topic`, `delete_topic`, `produce_message` y `consume_messages` SHALL NOT figurar en la lista de tools.

#### Scenario: Lista de tools
- **WHEN** un cliente MCP lista las tools
- **THEN** no aparecen las tools de escritura ni `consume_messages`
- **AND** aparecen las tools de topics, lag, lectura, búsqueda y verificación
- **AND** aparecen las tools de consulta del registry (`list_subjects`, `get_schema`, `list_schema_versions`, `get_schema_by_id`, `check_schema_compatibility` y `get_compatibility_config`)
- **AND** no aparece ninguna tool que registre o borre esquemas o subjects
