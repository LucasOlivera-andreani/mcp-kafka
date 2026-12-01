# Scan — QA funcional

## Resultado

| | Cantidad |
|---|---|
| Casos planificados | 32 |
| Casos ejecutados | 31 |
| Pasados | 31 |
| Fallados | 0 |
| No ejecutados | 1 |

**Veredicto:** NO CUMPLE (cobertura incompleta: 1 caso activo sin ejecutar; sin casos fallados)

## Hallazgos

| ID | Severidad | Hallazgo | Caso que lo detectó | Evidencia |
|---|---|---|---|---|
| QA-01 | Baja | ES_SPEC4_002 cita el flag `--brokers`, que no existe en el binario (el real es `--bootstrap-servers`). El caso se ejecutó con el flag real; el escenario está desactualizado. | ES_SPEC4_002 | .qa/evidence/run-20261201-171616/mcp-stdio.json |
| QA-02 | Media | ES_SPEC4_005 (numeración de `list_topics` con 3 y 1 topics) no se ejecutó: ningún test automatizado lo cubre y el broker local tiene un solo topic. | ES_SPEC4_005 | .qa/evidence/run-20261201-171616/results.md |
| QA-03 | Baja | Los escenarios globales SG-001..SG-005 no se ejecutaron: no existen tests E2E que combinen TLS, Apicurio, lag y broker caído (SG-004 coincide con ES_SPEC4_004). | scenarios-global-v1 | .qa/evidence/run-20261201-171616/results.md |

## Cobertura respecto de scenarios-spec

Versión vigente: v1 de las 4 scenarios-spec. Todos los casos están activos.

| Caso (ID) | Estado | Resultado | finding_id |
|---|---|---|---|
| ES_SPEC1_001 a ES_SPEC1_014 (14 casos) | activo | Pasó | |
| ES_SPEC2_001 a ES_SPEC2_006 (6 casos) | activo | Pasó | |
| ES_SPEC3_001 a ES_SPEC3_005 (5 casos) | activo | Pasó | |
| ES_SPEC4_001, 003, 004, 006, 007 | activo | Pasó | |
| ES_SPEC4_002 | activo | Pasó | QA-01 |
| ES_SPEC4_005 | activo | No ejecutado | QA-02 |
| SG-001 a SG-005 (globales) | activo | No ejecutado | QA-03 |

## Revalidación (sdd-fix)

Tras el fix, ES_SPEC4_005 pasó (QA-02 cerrado, build `9b4b943`, `fix-qa02-test.txt`) y ES_SPEC4_002 pasó a citar `--bootstrap-servers` en `rqtctr-7755-spec4-scenarios-v2.md` (QA-01 cerrado). Totales vigentes: 32 planificados, 32 ejecutados, 32 pasados, 0 fallados, 0 no ejecutados. QA-03 omitido (ver fix.md). Veredicto vigente: CUMPLE para los 32 casos de las specs; escenarios globales sin ejecutar.

## Evidencia

- Carpeta: `.qa/evidence/run-20261201-171616/` (`go-test-v.txt`, `vet.txt`, `mcp-stdio.json`, `results.md`, `commit.txt`).
- Registro de ejecución: `qa/execution/` (execution-cycle, 4 spec-execution, 31 scenario-execution).
- Build probado: `6dedc03`. Ejecución directa (sin qa-validator ni qa-reporter).
- Calidad y seguridad: No evaluado (skills pendientes).
