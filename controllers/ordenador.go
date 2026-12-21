package controllers

import (
	"net/http"

	"github.com/udistrital/ordenador_supervisor_mid/services"
)

// OrdenadorController operations for Ordenador
type OrdenadorController struct {
	BaseController
}

// URLMapping ...
func (c *OrdenadorController) URLMapping() {
	c.Mapping("GetOne", c.GetOne)
}

// GetOne ...
// @Title GetOne
// @Description Obtener ordenador Argo por ID
// @Param	id		path 	string	true		"ID ordenador Argo"
// @Success 200 {object} models.Ordenador "Ordenador encontrado exitosamente"
// @Failure 400 Id inválido
// @Failure 404 Ordenador no encontrado
// @Failure 500 Error interno del servidor
// @router /:id [get]
func (c *OrdenadorController) GetOne() {
	id, err := c.pathParam(":id")
	if err != nil {
		c.AbortOnError(http.StatusBadRequest, err, "GetOne")
		return
	}
	v, err := services.GetOrdenadorById(c.Ctx.Request.Context(), id)
	if err != nil {
		c.AbortOnError(http.StatusNotFound, err, "GetOne")
		return
	}
	c.Responder(http.StatusOK, "Ordenador encontrado exitosamente", v.Ordenadores.Ordenador[0])
}
