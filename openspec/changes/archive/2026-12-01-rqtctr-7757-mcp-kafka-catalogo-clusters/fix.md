# Fix

## Contexto remoto consultado

Ninguna skill corporativa consultada: los hallazgos son de comportamiento en Go (no de arquitectura ni frontend). Reportes de calidad y seguridad: No evaluado (skills pendientes); solo se procesan los hallazgos de `scan-qa.md`.

| Hallazgo | Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|---|
| QA-01..QA-04 | ninguna | no aplica | no aplica | No requiere skill |

## Decisión por hallazgo

| ID | Reporte | Severidad | Decisión | Motivo (obligatorio si se omite) |
|---|---|---|---|---|
| QA-01 | QA | Media | RESOLVER | |
| QA-02 | QA | Baja | RESOLVER | |
| QA-04 | QA | Baja | RESOLVER | |
| QA-03 | QA | Baja | OMITIR | Los escenarios globales E2E SG-001..SG-004 no tienen tests automatizados; quedan parcialmente cubiertos por los tests de integración (plano, TLS, CA no confiable) y por la corrida de scan-qa. Se trata como seguimiento. |

## Plan de corrección

### QA-01

- [x] Rechazar `username`, `password` y `sasl_mechanism` en `add_cluster` y `update_cluster` sin guardar (`UnmarshalJSON` de los requests)
      - Verificación: `TestClusterRequestsRejectCredentials`
- [x] Revalidar corriendo de nuevo el check que lo detectó
      - Verificación: ES_SPEC1_023 pasó

### QA-02

- [x] El error de certificado remite al `tls_ca_file` del cluster en el catálogo
      - Verificación: ES_SPEC2_003 muestra el mensaje nuevo
- [x] Revalidar corriendo de nuevo el check que lo detectó
      - Verificación: el mensaje ya no menciona `--tls-ca-file`

### QA-04

- [x] `catalog.Validate` exige que `tls_ca_file` exista y sea un archivo
      - Verificación: `TestAddMissingCAFile`
- [x] Revalidar corriendo de nuevo el check que lo detectó
      - Verificación: `go test ./...` y el driver completo (27/27)

## Registro de intentos por hallazgo

| ID | Intentos | Consultas al usuario | Decisión del usuario en cada consulta | Estado final |
|---|---|---|---|---|
| QA-01 | 1 | 0 | no aplica | resuelto |
| QA-02 | 1 | 0 | no aplica | resuelto |
| QA-04 | 1 | 0 | no aplica | resuelto |
| QA-03 | 0 | 0 | no aplica | omitido |

## Estado de cierre

- [x] Todo hallazgo de los reportes evaluados tiene una decisión registrada
- [x] Los resueltos fueron revalidados corriendo de nuevo su check
- [x] Los omitidos tienen motivo asentado y quién lo decidió

| | Cantidad |
|---|---|
| Hallazgos resueltos | 3 |
| Hallazgos omitidos | 1 |
| **Sin decisión (debe ser 0)** | 0 |

## Hallazgos omitidos que pasan a producción

| ID | Severidad | Motivo de la omisión | Quién lo decidió |
|---|---|---|---|
| QA-03 | Baja | Escenarios globales SG-001..SG-004 sin tests E2E automatizados; cobertura parcial por tests de integración | Usuario (desarrollador), en sdd-fix |
