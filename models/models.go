package models

type SupervisorDependenciaResponse struct {
	Supervisor *Supervisor `json:"supervisor"`
}

type Supervisor struct {
	Dependencia []Dependencia `json:"dependencia"`
}

type Dependencia struct {
	DependenciaSupervisor string `json:"dependencia_supervisor"`
	Estado                string `json:"estado"`
	FechaInicio           string `json:"fecha_inicio"`
	FechaFin              string `json:"fecha_fin"`
	CargoId               string `json:"cargo_id"`
	Documento             string `json:"documento"`
	Cargo                 string `json:"cargo"`
	Nombre                string `json:"nombre"`
	DigitoVerificacion    string `json:"digito_verificacion"`
	SedeSupervisor        string `json:"sede_supervisor"`
	TerceroId             int    `json:"tercero_id,omitempty"`
}

type SupervisorDocumentoResponse struct {
	Supervisor *SupervisorDocumento `json:"supervisor"`
}

type SupervisorDocumento struct {
	Contrato []Contrato `json:"contrato"`
}

type Contrato struct {
	DependenciaSupervisor string `json:"dependencia_supervisor"`
	Estado                string `json:"estado"`
	FechaInicio           string `json:"fecha_inicio"`
	FechaFin              string `json:"fecha_fin"`
	CargoId               string `json:"cargo_id"`
	Documento             string `json:"documento"`
	Cargo                 string `json:"cargo"`
	Nombre                string `json:"nombre"`
	DigitoVerificacion    string `json:"digito_verificacion"`
	SedeSupervisor        string `json:"sede_supervisor"`
	TerceroId             int    `json:"tercero_id,omitempty"`
}

type OrdenadorResponse struct {
	Ordenadores *Ordenadores `json:"ordenadores"`
}

type Ordenadores struct {
	Ordenador []Ordenador `json:"ordenador"`
}

type Ordenador struct {
	Id              string `json:"id" xml:"id"`
	IdOrdenador     string `json:"id_ordenador" xml:"id_ordenador"`
	Documento       string `json:"documento" xml:"documento"`
	IdCiudad        string `json:"id_ciudad" xml:"id_ciudad"`
	NombreOrdenador string `json:"nombre_ordenador" xml:"nombre_ordenador"`
	NombreCiudad    string `json:"nombre_ciudad" xml:"nombre_ciudad"`
	RolId           string `json:"rol_id" xml:"rol_id"`
	RolNombre       string `json:"rol_nombre" xml:"rol_nombre"`
	InfoResolucion  string `json:"info_resolucion" xml:"info_resolucion"`
	TipoDocumentoId string `json:"tipo_documento_id" xml:"tipo_documento_id"`
	Estado          string `json:"estado" xml:"estado"`
	FechaInicio     string `json:"fecha_inicio" xml:"fecha_inicio"`
	FechaFin        string `json:"fecha_fin" xml:"fecha_fin"`
	TerceroId       int    `json:"tercero_id,omitempty"`
}

type RolOrdenadorResponse struct {
	Rol *Rol `json:"rol" xml:"rol"`
}

type Rol struct {
	Ordenador []OrdenadorRol `json:"ordenador" xml:"ordenador"`
}

type OrdenadorRol struct {
	Id  string `json:"id" xml:"id"`
	Rol string `json:"rol" xml:"rol"`
}

type RolFechasResponse struct {
	Ordenador *RolOrdenador `json:"ordenador" xml:"ordenador"`
}

type RolOrdenador struct {
	Fechas []Ordenador `json:"fechas" xml:"fechas"`
}

type TercerosResponse struct {
	Tercero struct {
		Id             int    `json:"Id"`
		NombreCompleto string `json:"NombreCompleto"`
	} `json:"Tercero"`
	Identificacion struct {
		Numero             string `json:"Numero"`
		DigitoVerificacion int    `json:"DigitoVerificacion"`
		TipoDocumentoId    struct {
			CodigoAbreviacion string `json:"CodigoAbreviacion"`
		} `json:"TipoDocumentoId"`
	} `json:"Identificacion"`
}
