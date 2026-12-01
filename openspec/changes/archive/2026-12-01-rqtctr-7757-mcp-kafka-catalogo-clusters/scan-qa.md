# Scan — QA funcional

## Resultado

| | Cantidad |
|---|---|
| Casos planificados | 27 |
| Casos ejecutados | 27 |
| Pasados | 26 |
| Fallados | 1 |
| No ejecutados | 0 |

**Veredicto:** NO CUMPLE (1 caso fallado: ES_SPEC1_023)

## Hallazgos

| ID | Severidad | Hallazgo | Caso que lo detectó | Evidencia |
|---|---|---|---|---|
| QA-01 | Media | `add_cluster` acepta `username` y `password` sin error: los ignora y guarda la entrada (SPEC-1: debe rechazarlos y no guardar). Los parámetros no figuran en el schema de la tool, pero el servidor no valida argumentos desconocidos. | ES_SPEC1_023 | .qa/evidence/run-7757-verify/results.json |
| QA-02 | Baja | El error de certificado no confiable sugiere "revise --tls-ca-file", flag que ya no existe; debería remitir al campo `tls_ca_file` del cluster. | ES_SPEC2_003 | .qa/evidence/run-7757-verify/results.json |
| QA-03 | Baja | Los escenarios globales SG-001..SG-004 no se ejecutaron: no hay tests E2E que combinen catálogo, TLS, Apicurio y cluster caído. | scenarios-global-v1 | .qa/evidence/run-7757-verify/results.json |
| QA-04 | Baja | Observación fuera de escenarios: `add_cluster` acepta un `tls_ca_file` inexistente y el error recién aparece al primer uso del cluster. | exploración de ES_SPEC1_012 | ejecución manual del driver (caso retirado del run final) |

## Cobertura respecto de scenarios-spec

Versión vigente: v1 de las 2 scenarios-spec. Todos los casos están activos. Los defaults qa/prod no se probaron contra clusters reales (DISC-01).

| Caso (ID) | Estado | Resultado | finding_id |
|---|---|---|---|
| ES_SPEC1_001 | activo | Pasó | DISC-01 |
| ES_SPEC1_002 | activo | Pasó | DISC-01 |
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
| ES_SPEC1_018 | activo | Pasó |  |
| ES_SPEC1_019 | activo | Pasó |  |
| ES_SPEC1_020 | activo | Pasó |  |
| ES_SPEC1_021 | activo | Pasó |  |
| ES_SPEC1_022 | activo | Pasó |  |
| ES_SPEC1_023 | activo | Falló | QA-01 |
| ES_SPEC2_001 | activo | Pasó |  |
| ES_SPEC2_002 | activo | Pasó |  |
| ES_SPEC2_003 | activo | Pasó | QA-02 |
| ES_SPEC2_004 | activo | Pasó |  |
| SG-001 a SG-004 (globales) | activo | No ejecutado | QA-03 |

## Evidencia

- Carpeta: `.qa/evidence/run-7757-verify/` (`results.json`, `go-test-v.txt`, `vet.txt`, `commit.txt`, `stderr-*.log`; driver `.qa/evidence/run7757_driver.py`).
- Registro de ejecución: `qa/execution/` (execution-cycle, 2 spec-execution, 27 scenario-execution).
- Build probado: `1a2da1e`. Ejecución directa (sin qa-validator ni qa-reporter).
- Calidad y seguridad: No evaluado (skills pendientes).

## Revalidación (sdd-fix)

Build `88f499d`; driver `.qa/evidence/run7757_driver.py` y `go test ./...` sobre el código corregido.

| Hallazgo | Corrección | Resultado |
|---|---|---|
| QA-01 | `add_cluster`/`update_cluster` rechazan `username`, `password` y `sasl_mechanism` sin guardar (b930b5e) | ES_SPEC1_023 pasó |
| QA-02 | El error remite al `tls_ca_file` del cluster en el catálogo (24b57d9) | ES_SPEC2_003 pasó con el mensaje nuevo |
| QA-04 | `add_cluster`/`update_cluster` validan que `tls_ca_file` exista (88f499d) | test `TestAddMissingCAFile` |
| QA-03 | Omitido por decisión del usuario | No ejecutado |

Totales tras revalidación: 27 ejecutados, 27 pasados, 0 fallados.
