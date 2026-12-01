# avro-schema-decoding Specification

## Purpose
Permite que los mensajes Avro publicados con el estándar Confluent se devuelvan decodificados en JSON usando los schemas de Apicurio Registry.

## Requirements

### Requirement: Decodificación de mensajes Avro
El servidor SHALL decodificar a JSON los values que usen el formato Confluent (byte inicial 0x00 más identificador de schema de 4 bytes), obteniendo el schema del registry configurado, y SHALL reutilizar schemas ya obtenidos durante la ejecución.

#### Scenario: Mensaje Avro decodificado
- **GIVEN** un mensaje Avro con schema registrado en el registry
- **WHEN** se lee o busca el mensaje
- **THEN** el value se devuelve como JSON y se informa el identificador de schema

### Requirement: Degradación ante fallas del registry
Si el registry es inaccesible o el schema es desconocido, el servidor SHALL devolver el mensaje con su value sin decodificar y un error de decodificación, sin fallar la consulta completa.

#### Scenario: Registry inaccesible
- **WHEN** el registry no responde al decodificar un mensaje
- **THEN** el mensaje se devuelve con el value sin decodificar y un error de decodificación
- **AND** los demás mensajes de la consulta se devuelven normalmente

#### Scenario: Schema id desconocido
- **WHEN** el identificador de schema no existe en el registry
- **THEN** el mensaje incluye el error de decodificación y su identificador

### Requirement: Configuración del registry sin autenticación
El servidor SHALL aceptar la URL del registry como parámetro de ejecución y conectarse sin credenciales. Sin URL configurada, los mensajes se devuelven sin decodificar.

#### Scenario: Registry no configurado
- **WHEN** no se indica URL de registry
- **THEN** los mensajes Avro se devuelven sin decodificar y con una advertencia

### Requirement: Detección de formato
El servidor SHALL tratar como texto los values sin el byte inicial 0x00 y como nulo los values vacíos de tombstone.

#### Scenario: Value sin byte mágico
- **WHEN** un mensaje no comienza con 0x00
- **THEN** se devuelve como texto sin intentar decodificarlo
