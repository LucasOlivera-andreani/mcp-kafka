# Scan — QA funcional

## Resultado

| | Cantidad |
|---|---|
| Casos planificados | 32 |
| Casos ejecutados | 32 |
| Pasados | 31 (34/34 tras la revalidación) |
| Fallados | 1 |
| No ejecutados | 0 |

**Veredicto:** NO CUMPLE (1 caso fallado: ES_SPEC1_022)

## Hallazgos

| ID | Severidad | Hallazgo | Caso que lo detectó | Evidencia |
|---|---|---|---|---|
| QA-01 | Media | check_schema_compatibility sobre un subject inexistente devuelve "COMPATIBLE": Apicurio ccompat responde 200 a `POST /compatibility` aunque el subject no exista. La tool debería fallar nombrando subject y cluster (SPEC-1-AC22) en vez de dar un falso positivo. | ES_SPEC1_022 | .qa/evidence/run-7759-verify/results.json |
| QA-02 | Baja | Observación: para un subject sin configuración propia, Apicurio v7 responde `/config/{subject}` con nivel `NONE` (200) y la tool lo informa como "nivel propio NONE (es el que aplica)", cuando el esquema esperaba informar el global como efectivo. Depende del comportamiento del registry; a confirmar en el cluster real (DISC-01). | ES_SPEC1_025 | .qa/evidence/run-7759-verify/results.json |
| QA-03 | Baja | Los escenarios globales SG-001..SG-003 no se ejecutaron como E2E (el encadenado get_schema → get_schema_by_id se cubrió solo por casos individuales). | scenarios-global-v1 | .qa/evidence/run-7759-verify/results.json |

## Cobertura respecto de scenarios-spec

Versión vigente: v1 de las 2 scenarios-spec. Todos los casos están activos. ES_SPEC1_026 se verificó con el driver y con `go test` (`TestCompatibilityToolsAndReadOnly`: solo GET y POST a /compatibility). Los subjects de prueba usan el prefijo `q7759` en el registry local. No se probó contra el cluster `test` real (DISC-01, sin VPN).

| Caso (ID) | Estado | Resultado | finding_id |
|---|---|---|---|
| ES_SPEC1_001 | activo | Pasó |  |
| ES_SPEC1_002 | activo | Pasó |  |
| ES_SPEC1_003 | activo | Pasó |  |
| ES_SPEC1_004 | activo | Pasó |  |
| ES_SPEC1_005 | activo | Pasó |  |
| ES_SPEC1_006 | activo | Pasó |  |
| ES_SPEC1_007 | activo | Pasó |  |
| ES_SPEC1_008 | activo | Pasó |  |
| ES_SPEC1_009 | activo | Pasó |  |
| ES_SPEC1_010 | activo | Pasó |  |
| ES_SPEC1_011 | activo | Pasó |  |
| ES_SPEC1_012 | activo | Pasó |  |
| ES_SPEC1_013 | activo | Pasó |  |
| ES_SPEC1_014 | activo | Pasó |  |
| ES_SPEC1_015 | activo | Pasó |  |
| ES_SPEC1_016 | activo | Pasó |  |
| ES_SPEC1_017 | activo | Pasó |  |
| ES_SPEC1_018 | activo | Pasó | DISC-01 |
| ES_SPEC1_019 | activo | Pasó | DISC-01 |
| ES_SPEC1_020 | activo | Pasó |  |
| ES_SPEC1_021 | activo | Pasó | DISC-01 |
| ES_SPEC1_022 | activo | Falló | QA-01 |
| ES_SPEC1_023 | activo | Pasó | DISC-01 |
| ES_SPEC1_024 | activo | Pasó | DISC-01 |
| ES_SPEC1_025 | activo | Pasó | DISC-01 |
| ES_SPEC1_026 | activo | Pasó | DISC-01 |
| ES_SPEC1_027 | activo | Pasó |  |
| ES_SPEC1_028 | activo | Pasó |  |
| ES_SPEC1_029 | activo | Pasó |  |
| ES_SPEC1_030 | activo | Pasó |  |
| ES_SPEC1_031 | activo | Pasó |  |
| ES_SPEC2_001 | activo | Pasó |  |
| SG-001 a SG-003 (globales) | activo | No ejecutado | QA-03 |

## Evidencia

- Carpeta: `.qa/evidence/run-7759-verify/` (`results.json`, `go-test-v.txt`, `commit.txt`; driver `.qa/evidence/run7759_driver.py`).
- Registro de ejecución: `qa/execution/` (execution-cycle, 2 spec-execution, 32 scenario-execution).
- Build probado: `90dffa9`. Ejecución directa (sin qa-validator ni qa-reporter).
- Calidad y seguridad: No evaluado (skills pendientes).

## Revalidación (sdd-fix)

Build `7bafe05`; driver `.qa/evidence/run7759_driver.py` sobre el código corregido: 34/34 (ES_SPEC1_022 ahora pasa). QA-01 resuelto; QA-02 y QA-03 omitidos (ver fix.md).
