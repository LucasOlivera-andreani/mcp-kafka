# kafka-message-reading Specification

## Purpose
Permite leer y buscar mensajes de un topic de Kafka y verificar su publicación sin alterar el estado de ningún grupo de consumo, devolviendo datos estructurados.

## Requirements

### Requirement: Lectura directa por topic, partición y offset
El servidor SHALL devolver mensajes de un topic indicando partición y offset de inicio y una cantidad máxima, sin usar grupo de consumo ni confirmar offsets. Cada mensaje SHALL incluir topic, partición, offset, key, value, headers y timestamp.

#### Scenario: Lectura exitosa
- **GIVEN** un topic con mensajes en la partición 0
- **WHEN** se solicita leer 10 mensajes desde el offset 5 de la partición 0
- **THEN** se devuelven hasta 10 mensajes en orden de offset con todos sus campos
- **AND** los offsets confirmados de todos los grupos de consumo no cambian

#### Scenario: Offset o partición inexistente
- **GIVEN** un topic cuyo offset inicial por retención es 100
- **WHEN** se solicita leer desde el offset 10, o desde una partición que no existe
- **THEN** se devuelve un error claro que indica el rango válido o la partición inexistente
- **AND** la respuesta llega dentro del tiempo límite

#### Scenario: Topic vacío o rango sin mensajes
- **GIVEN** un topic sin mensajes en el rango solicitado
- **WHEN** se solicita la lectura
- **THEN** se devuelve una lista vacía con indicación explícita de "sin resultados"

### Requirement: Búsqueda por key
El servidor SHALL buscar los mensajes cuya key coincida exactamente con la indicada, recorriendo todas las particiones del topic en paralelo, o solo las indicadas.

#### Scenario: Key encontrada
- **GIVEN** mensajes con la key "ABC" en distintas particiones
- **WHEN** se busca la key "ABC" en el topic
- **THEN** se devuelven todos los mensajes con esa key, con su partición y offset

#### Scenario: Key inexistente
- **WHEN** se busca una key que no existe en lo recorrido
- **THEN** se devuelve una lista vacía y `truncated` indica si el recorrido fue completo

### Requirement: Búsqueda por contenido del payload
El servidor SHALL filtrar mensajes según si el contenido del value (texto o Avro decodificado a JSON) contiene o no una cadena dada, distinguiendo mayúsculas y minúsculas.

#### Scenario: Filtro "contiene"
- **WHEN** se busca con el filtro "contiene" la cadena "pedido-123"
- **THEN** se devuelven solo los mensajes cuyo contenido incluye esa cadena

#### Scenario: Filtro "no contiene"
- **WHEN** se busca con el filtro "no contiene" la cadena "pedido-123"
- **THEN** se devuelven los mensajes cuyo contenido no la incluye
- **AND** no se devuelven los mensajes que no pudieron interpretarse ni los de value nulo

### Requirement: Recorrido completo con corte informado
La búsqueda SHALL recorrer las particiones completas, todo lo que el tiempo límite y la cantidad máxima de resultados permitan, y SHALL informar `truncated` y el último offset recorrido por partición.

#### Scenario: Búsqueda completa
- **WHEN** la búsqueda termina de recorrer todas las particiones antes del tiempo límite
- **THEN** la respuesta indica `truncated: false`

#### Scenario: Corte por tiempo límite o por cantidad
- **WHEN** se alcanza el tiempo límite o la cantidad máxima de resultados
- **THEN** la respuesta indica `truncated: true` y el último offset recorrido de cada partición

#### Scenario: Cancelación de la solicitud
- **WHEN** el cliente MCP cancela la solicitud durante una búsqueda
- **THEN** se detienen las lecturas en curso y se liberan los recursos

### Requirement: Verificación de publicación por key
El servidor SHALL esperar, hasta un timeout máximo configurable, la aparición de mensajes con una key dada en todas las particiones, a partir de "ahora" o de un offset o timestamp indicado, y devolver todas las coincidencias.

#### Scenario: Mensaje publicado dentro del plazo
- **GIVEN** una solicitud de verificación para la key "ABC"
- **WHEN** se publica un mensaje con esa key antes del timeout
- **THEN** se devuelven los mensajes coincidentes con partición, offset y timestamp

#### Scenario: Timeout sin publicación
- **WHEN** vence el timeout sin que aparezca un mensaje con la key
- **THEN** se informa que no se encontró ninguno, sin error de infraestructura

#### Scenario: Timeout excede el máximo
- **WHEN** se solicita un timeout mayor al máximo configurado
- **THEN** se aplica el máximo y se informa el valor efectivo

### Requirement: Formato de valor según el mensaje
El servidor SHALL devolver el value como texto cuando no sea Avro y como nulo cuando sea un tombstone, sin fallar la consulta.

#### Scenario: Mensaje no Avro o tombstone
- **WHEN** la lectura incluye un mensaje de texto y un mensaje con value nulo
- **THEN** el primero se devuelve como texto y el segundo con value nulo
