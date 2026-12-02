# Escenarios por SPEC — SPEC-2: kafka-connectivity

| Campo | Valor |
|---|---|
| **Spec** | SPEC-2 |
| **Requerimiento padre** | RQTCTR-7759 |
| **Spec referenciada** | SPEC-2 v1 |
| **Estado de habilitación** | Habilitada |

Archivo `rqtctr-7759-spec2-scenarios-v1.md`. Deriva de `rqtctr-7759-spec2-strategy-v1.md`.

## ES_SPEC2_001_tools_solo_lectura

```yaml
id: ES_SPEC2_001_tools_solo_lectura
descripcion: Listar las tools del servidor y verificar las 6 de registry y la ausencia de escritura de esquemas.
objetivo: Verificar el contrato de solo lectura ampliado.
ac: SPEC-2-AC1
canal: api
flujo: happy_path
tecnica: particion_equivalencia
datos_requeridos:
  - nombre: tools_registry
    tipo: fijo
    valor: list_subjects, get_schema, list_schema_versions, get_schema_by_id, check_schema_compatibility, get_compatibility_config
condiciones:
  - tipo: precondicion
    descripcion: Servidor iniciado.
pasos:
  - step: 1
    accion: Enviar tools/list al servidor.
    datos: [tools_registry]
    esperado: Aparecen las 6 tools de registry junto a las 11 existentes.
  - step: 2
    accion: Revisar nombres y descripciones.
    datos: []
    esperado: Ninguna tool crea, modifica ni borra esquemas, subjects o configuración.
resultado_esperado: 17 tools, las 6 de registry presentes y ninguna de escritura sobre el registry.
estado: activo
finding_ids: []
```
