# Escenarios Globales (E2E) — MCP Kafka: tools de consulta de Apicurio Registry

| Campo | Valor |
|---|---|
| **Requerimiento** | RQTCTR-7759 — MCP Kafka: tools de consulta de Apicurio Registry |
| **Nivel** | GLOBAL |
| **Specs de referencia** | SPEC-1 v1, SPEC-2 v1 |
| **Estado de habilitación** | Habilitada con observaciones |

Archivo `rqtctr-7759-scenarios-global-v1.md`. Deriva de `rqtctr-7759-strategy-global-v1.md` §2. Ejecución requerida en local.

## Escenario 1

```yaml
id: SG-001
descripcion: >
  Listar las tools del servidor, consultar el esquema de un topic en un cluster y luego el esquema de su schema_id.
objetivo: >
  Verificar la cadena tools expuestas, esquema por topic y esquema por id contra el registry del mismo cluster.
canal: api
acs:
  - SPEC-2-AC1
  - SPEC-1-AC7
  - SPEC-1-AC15
flujos: happy_path
estado: activo
finding_ids: [DISC-01]
```

## Escenario 2

```yaml
id: SG-002
descripcion: >
  Consultar con get_schema_by_id un id leído de otro cluster y obtener el error que nombra el cluster elegido.
objetivo: >
  Verificar que el error de id inexistente orienta al diagnóstico de cluster equivocado.
canal: api
acs:
  - SPEC-2-AC1
  - SPEC-1-AC16
flujos: negativo
estado: activo
finding_ids: []
```

## Escenario 3

```yaml
id: SG-003
descripcion: >
  Verificar que la lista de tools no incluye escritura de esquemas y que ejecutar todas las tools de registry deja el registry sin cambios.
objetivo: >
  Verificar el carácter de solo lectura de punta a punta.
canal: api
acs:
  - SPEC-2-AC1
  - SPEC-1-AC26
flujos: alternativo
estado: activo
finding_ids: [DISC-01]
```
