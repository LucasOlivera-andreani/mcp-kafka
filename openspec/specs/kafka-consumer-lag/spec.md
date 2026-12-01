# kafka-consumer-lag Specification

## Purpose
Permite consultar el atraso (lag) de los grupos de consumo por topic y partición para saber si los consumidores están al día.

## Requirements

### Requirement: Lag por grupo, topic y partición
El servidor SHALL informar para un grupo de consumo, por cada topic y partición: offset confirmado, offset final del log y lag, además del lag total. La consulta SHALL ser de solo lectura.

#### Scenario: Grupo con lag
- **GIVEN** un grupo con offsets confirmados en un topic
- **WHEN** se consulta el lag del grupo
- **THEN** se devuelve, por partición, el offset confirmado, el offset final y el lag, más el total

#### Scenario: Filtro por topic
- **WHEN** se consulta el lag de un grupo indicando un topic
- **THEN** solo se incluyen las particiones de ese topic

### Requirement: Estado del grupo sin datos de lag
El servidor SHALL informar el estado del grupo cuando no pueda calcularse lag, sin inventar valores.

#### Scenario: Grupo inexistente
- **WHEN** se consulta un grupo que no existe
- **THEN** se informa que el grupo no existe y no se devuelve lag

#### Scenario: Grupo sin offsets confirmados
- **GIVEN** un grupo sin offsets confirmados para el topic
- **WHEN** se consulta su lag
- **THEN** se informa "sin offsets confirmados" en lugar de un lag numérico

### Requirement: Listado de grupos de consumo
El servidor SHALL listar los grupos de consumo del cluster con su estado, y poder filtrarlos por topic consumido.

#### Scenario: Listar grupos
- **WHEN** se solicita el listado de grupos
- **THEN** se devuelve cada grupo con su estado

### Requirement: Error de conectividad en la consulta de lag
Ante un broker inaccesible la consulta de lag SHALL devolver un error explícito dentro del tiempo límite.

#### Scenario: Broker inaccesible
- **WHEN** el broker no responde
- **THEN** se devuelve un error de conexión dentro del tiempo configurado
