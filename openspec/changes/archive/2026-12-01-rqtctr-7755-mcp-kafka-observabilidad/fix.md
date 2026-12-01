# Fix

## Contexto remoto consultado

Ninguna skill corporativa consultada: los hallazgos no afectan arquitectura dotnet, web, mobile ni diseño.

| Hallazgo | Skill consultada | catalogVersion recibida | Recursos consultados (URI) | Resultado / pendiente |
|---|---|---|---|---|
| QA-01 | ninguna | no aplica | no aplica | corregido |
| QA-02 | ninguna | no aplica | no aplica | corregido |
| QA-03 | ninguna | no aplica | no aplica | omitido |

Calidad y seguridad: **No evaluado (skills pendientes)**.

## Decisión por hallazgo

| ID | Reporte | Severidad | Decisión | Motivo (obligatorio si se omite) |
|---|---|---|---|---|
| QA-02 | QA | Media | RESOLVER | |
| QA-01 | QA | Baja | RESOLVER | |
| QA-03 | QA | Baja | OMITIR | No existen tests E2E automatizados; cada flujo está cubierto por los casos de las 4 specs. Riesgo aceptado hasta automatizar los escenarios globales (seguimiento). |

## Plan de corrección

### QA-02

- [x] Extraer `formatTopicList` y agregar `TestFormatTopicListNumbering` (1 y 3 topics) — commit `9b4b943`
      - Verificación: test en verde, `go test ./...` en verde
- [x] Revalidar corriendo de nuevo el check que lo detectó
      - Verificación: ES_SPEC4_005 Pasó (`scenario-execution-ES_SPEC4_005.md`)

### QA-01

- [x] Crear `rqtctr-7755-spec4-scenarios-v2.md` con `--bootstrap-servers` (v1 intacta); ninguna otra estrategia/escenario referencia el flag
      - Verificación: grep de `--brokers` sin ocurrencias en la v2 vigente
- [x] Revalidar corriendo de nuevo el check que lo detectó
      - Verificación: ES_SPEC4_002 ya coincide con el flag real del binario

## Registro de intentos por hallazgo

| ID | Intentos | Consultas al usuario | Decisión del usuario en cada consulta | Estado final |
|---|---|---|---|---|
| QA-02 | 1 | 0 | no aplica | resuelto |
| QA-01 | 1 | 0 | no aplica | resuelto |
| QA-03 | 0 | 0 | no aplica | omitido |

## Estado de cierre

- [x] Todo hallazgo de los tres reportes tiene una decisión registrada
- [x] Los resueltos fueron revalidados corriendo de nuevo su check
- [x] Los omitidos tienen motivo asentado y quién lo decidió

| | Cantidad |
|---|---|
| Hallazgos resueltos | 2 |
| Hallazgos omitidos | 1 |
| **Sin decisión (debe ser 0)** | 0 |

## Hallazgos omitidos que pasan a producción

| ID | Severidad | Motivo de la omisión | Quién lo decidió |
|---|---|---|---|
| QA-03 | Baja | Escenarios globales sin E2E automatizado; cubiertos por los casos de cada spec | Propuesto por el agente en esta fase (decisión del desarrollador al invocar /sdd-fix) |
