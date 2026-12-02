# Fix

## Contexto remoto consultado

Ninguna skill corporativa consultada: los hallazgos son de comportamiento en Go. Calidad y seguridad: No evaluado (skills pendientes); solo se procesan los hallazgos de `scan-qa.md`. Decisiones tomadas por el agente por instrucción expresa del desarrollador (ausente de la máquina; pidió completar el flujo y el PR).

| Hallazgo | Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|---|
| QA-01..QA-03 | ninguna | no aplica | no aplica | No requiere skill |

## Decisión por hallazgo

| ID | Reporte | Severidad | Decisión | Motivo (obligatorio si se omite) |
|---|---|---|---|---|
| QA-01 | QA | Media | RESOLVER | |
| QA-02 | QA | Baja | OMITIR | Es comportamiento del registry (Apicurio v7 devuelve nivel NONE para subjects sin configuración propia) y la tool informa fielmente lo que responde. El comportamiento del cluster real (Apicurio v6) debe confirmarse con DISC-01 cuando haya VPN. |
| QA-03 | QA | Baja | OMITIR | Los escenarios globales SG-001..SG-003 no tienen tests E2E automatizados; el encadenado get_schema → get_schema_by_id queda cubierto por los casos individuales. Seguimiento. |

## Plan de corrección

### QA-01

- [x] `CheckCompatibility` verifica con `Schema` que el subject y la versión existan antes de consultar `/compatibility`
      - Verificación: `TestCompatibilityToolsAndReadOnly` (subject fantasma)
- [x] Revalidar corriendo de nuevo el check que lo detectó
      - Verificación: ES_SPEC1_022 pasó; driver 34/34

## Registro de intentos por hallazgo

| ID | Intentos | Consultas al usuario | Decisión del usuario en cada consulta | Estado final |
|---|---|---|---|---|
| QA-01 | 1 | 0 | no aplica | resuelto |
| QA-02 | 0 | 0 | no aplica | omitido |
| QA-03 | 0 | 0 | no aplica | omitido |

## Estado de cierre

- [x] Todo hallazgo de los reportes evaluados tiene una decisión registrada
- [x] Los resueltos fueron revalidados corriendo de nuevo su check
- [x] Los omitidos tienen motivo asentado y quién lo decidió

| | Cantidad |
|---|---|
| Hallazgos resueltos | 1 |
| Hallazgos omitidos | 2 |
| **Sin decisión (debe ser 0)** | 0 |

## Hallazgos omitidos que pasan a producción

| ID | Severidad | Motivo de la omisión | Quién lo decidió |
|---|---|---|---|
| QA-02 | Baja | Comportamiento del registry; confirmar en cluster real (DISC-01) | Agente, por delegación del desarrollador |
| QA-03 | Baja | Sin tests E2E globales; cobertura por casos individuales | Agente, por delegación del desarrollador |
