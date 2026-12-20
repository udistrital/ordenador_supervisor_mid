# Ordenadores y supervisores contratación MID - ARGO MID

API MID intermediaria entre el cliente ARGOv2 y el API que provee la información de ordenadores y supervisores.

## Especificaciones Técnicas

### Tecnologías Implementadas y Versiones
* [Golang](https://github.com/udistrital/introduccion_oas/blob/master/instalacion_de_herramientas/golang.md) 1.26
* [BeeGo](https://github.com/udistrital/introduccion_oas/blob/master/instalacion_de_herramientas/beego.md) v2.3.10 (`github.com/beego/beego/v2`) y Bee CLI v2.3.0

### Variables de Entorno
```shell
ORDENADOR_SUPERVISOR_MID_PORT: [Puerto de ejecución]
ORDENADOR_SUPERVISOR_MID_RUN_MODE: [Modo de ejecución]
ORDENADOR_SUPERVISOR_ENDPOINT: [Endpoint de info ordenador]
ORDENADOR_SUPERVISOR_MID_TERCEROS_CRUD: [Endpoint de info terceros]
```
**NOTA:** Las variables se asignan en una archivo privado .env.

### Ejecución del Proyecto
```shell
#1. Clonar el repositorio
git clone https://github.com/udistrital/ordenador_supervisor_mid

#2. Moverse a la carpeta del repositorio
cd ordenador_supervisor_mid

#3. Ejecutar la API
ORDENADOR_SUPERVISOR_MID_PORT=[port] ORDENADOR_SUPERVISOR_MID_RUN_MODE=[dev||prod] ORDENADOR_SUPERVISOR_MID_TERCEROS_CRUD=[url] ORDENADOR_SUPERVISOR_ENDPOINT=[url] bee run

```

Nota: En caso de no asignar el puerto en las variables de entorno, se asignará el puerto por defecto.
### Ejecución Dockerfile
```shell
# 
```

### Ejecución docker-compose
```shell
#1. Clonar el repositorio
git clone -b develop https://github.com/udistrital/ordenador_supervisor_mid

#2. Moverse a la carpeta del repositorio
cd ordenador_supervisor_mid

#3. Crear un fichero con el nombre **custom.env**
touch custom.env

#4. Crear la network **back_end** para los contenedores
docker network create back_end

#5. Ejecutar el compose del contenedor
docker-compose up --build

#6. Comprobar que los contenedores estén en ejecución
docker ps
```

### Ejecución Pruebas

Pruebas unitarias

```shell
go test ./... -v
```

## Estado CI

|  Develop  |  Release  |  Master  |
| -- | -- | -- |
| [![Build Status](https://hubci.portaloas.udistrital.edu.co/api/badges/udistrital/ordenador_supervisor_mid/status.svg?ref=refs/heads/develop)](https://hubci.portaloas.udistrital.edu.co/udistrital/ordenador_supervisor_mid) | [![Build Status](https://hubci.portaloas.udistrital.edu.co/api/badges/udistrital/ordenador_supervisor_mid/status.svg?ref=refs/heads/release/0.0.1)](https://hubci.portaloas.udistrital.edu.co/udistrital/ordenador_supervisor_mid) | [![Build Status](https://hubci.portaloas.udistrital.edu.co/api/badges/udistrital/ordenador_supervisor_mid/status.svg?ref=refs/heads/master)](https://hubci.portaloas.udistrital.edu.co/udistrital/ordenador_supervisor_mid) |



## Licencia

This file is part of ordenador_supervisor_mid.

ordenador_supervisor_mid is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

ordenador_supervisor_mid is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.

You should have received a copy of the GNU General Public License along with sga_mid. If not, see https://www.gnu.org/licenses/.