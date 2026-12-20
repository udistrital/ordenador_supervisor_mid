package controllers

import (
	"net/http"

	"github.com/udistrital/ordenador_supervisor_mid/services"
)

// RolOrdenadorController operations for RolOrdenador
type RolOrdenadorController struct {
	BaseController
}

// URLMapping ...
func (c *RolOrdenadorController) URLMapping() {
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("GetActual", c.GetActual)
}

// GetAll ...
// @Title GetAll
// @Description Consulta roles de ordenadores
// @Success 200 {object} []models.OrdenadorRol
// @Failure 403
// @router / [get]
func (c *RolOrdenadorController) GetAll() {
	v, err := services.GetRolOrdenadores(c.Ctx.Request.Context())
	if err != nil {
		c.AbortOnError(http.StatusNotFound, err, "GetAll")
		return
	}
	c.Responder(http.StatusOK, "Roles de ordenadores recuperados exitosamente", v.Ordenador)
}

// GetActual ...
// @Title GetActual
// @Description Consulta el ordenador actual por cargo
// @Param	rol		path 	string	true		"Id del rol del ordenador"
// @Success 200 {object} models.Ordenador "Roles de ordenadores recuperados exitosamente"
// @Failure 400 Solicitud incorrecta
// @Failure 404 Ordenador no encontrado
// @Failure 500 Error interno del servidor
// @router /actual [get]
func (c *RolOrdenadorController) GetActual() {
	rol, err := c.Param("rol")
	if err != nil {
		c.AbortOnError(http.StatusBadRequest, err, "GetActual")
		return
	}
	v, err := services.GetOrdenadorActual(c.Ctx.Request.Context(), rol)
	if err != nil {
		c.AbortOnError(http.StatusNotFound, err, "GetActual")
		return
	}
	c.Responder(http.StatusOK, "Roles de ordenadores recuperados exitosamente", v)
}
