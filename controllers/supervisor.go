package controllers

import (
	"net/http"
	"time"

	"github.com/udistrital/ordenador_supervisor_mid/services"
)

// SupervisorController operations for Supervisor
type SupervisorController struct {
	BaseController
}

// URLMapping ...
func (c *SupervisorController) URLMapping() {
	c.Mapping("GetByDependencia", c.GetByDependencia)
	c.Mapping("GetByDocumento", c.GetByDocumento)
}

// GetByDependencia ...
// @Title GetByDependencia
// @Description Obtener supervisores por dependencia
// @Param	dependenciaId		query 	string	true		"ID de la dependencia"
// @Param	fecha		query 	string	true		"Fecha de consulta (YYYY-MM-DD)"
// @Success 200 {object} models.Supervisor "Supervisores encontrados exitosamente"
// @Failure 404 No se encontraron supervisores
// @Failure 500 Error interno del servidor
// @router /dependencia [get]
func (c *SupervisorController) GetByDependencia() {
	dependenciaId, err := c.Param("dependenciaId")
	if err != nil {
		c.AbortOnError(http.StatusBadRequest, err, "GetByDependencia")
		return
	}
	fecha, err := c.Param("fecha")
	if err != nil {
		c.AbortOnError(http.StatusBadRequest, err, "GetByDependencia")
		return
	}
	_, err2 := time.Parse(time.DateOnly, fecha)
	if err2 != nil {
		c.AbortOnError(http.StatusBadRequest, err2, "GetByDependencia")
		return
	}

	v, err := services.GetSupervisorByDependencia(c.Ctx.Request.Context(), dependenciaId, fecha)
	if err != nil {
		c.AbortOnError(http.StatusNotFound, err, "GetByDependencia")
		return
	}
	c.Responder(http.StatusOK, "Supervisores encontrados exitosamente", v)
}

// GetByDocumento ...
// @Title GetByDocumento
// @Description Obtener supervisores por número de documento
// @Param	doc		path 	string	true		"Número de documento del supervisor"
// @Success 200 {object} models.Supervisor "Franjas del supervisor encontrados exitosamente"
// @Failure 400 Formato de documento inválido
// @Failure 404 No se encontraron Franjas para el documento especificado
// @Failure 500 Error interno del servidor
// @router /documento/:doc [get]
func (c *SupervisorController) GetByDocumento() {
	documento, err := c.pathParam(":doc")
	if err != nil {
		c.AbortOnError(http.StatusBadRequest, err, "GetByDocumento")
		return
	}
	v, err := services.GetSupervisorByDocumento(c.Ctx.Request.Context(), documento)
	if err != nil {
		c.AbortOnError(http.StatusNotFound, err, "GetByDocumento")
		return
	}
	c.Responder(200, "Franjas del supervisor encontrados exitosamente", v)

}
