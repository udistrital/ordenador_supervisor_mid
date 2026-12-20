package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/udistrital/ordenador_supervisor_mid/models"
	"github.com/udistrital/utils_oas/v2/errorctrl"
)

type Respuesta struct {
	Success bool
	Status  int
	Message string
	Data    any
}

type BaseController struct {
	beego.Controller
}

func (c *BaseController) Responder(status int, mensaje string, data any) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = Respuesta{Success: true, Status: status, Message: mensaje, Data: data}
	_ = c.ServeJSON()
}

func (c *BaseController) AbortOnError(status int, err error, funcion string) {
	logs.Error("Error en %s: %v", funcion, err)

	var errorExterno *models.ErrorServicioExterno
	if errors.As(err, &errorExterno) {
		status = statusFromUpstream(errorExterno.Status)
	}

	c.Data["data"] = err.Error()
	c.Data["message"] = "Error service " + funcion + ": The request contains an incorrect parameter or no record exists"
	c.Abort(strconv.Itoa(status))
}

func (c *BaseController) HandlerFunc(nombre string) bool {
	defer func() {
		errorctrl.ErrorControlController(c.Controller, nombre)
	}()
	return c.Controller.HandlerFunc(nombre)
}

// pathParam lee el parámetro :pathParam de la ruta.
func (c *BaseController) pathParam(nombre string) (int, error) {
	id, err := strconv.Atoi(c.Ctx.Input.Param(nombre))
	if err != nil || id < 1 {
		return 0, errors.New(nombre + " debe ser un número entero positivo")
	}
	return id, nil
}

// Param lee el parámetro de tipo query de la ruta.
func (c *BaseController) Param(nombre string) (string, error) {
	param := c.GetString(nombre)
	if param == "" {
		return "", errors.New("El parámetro " + nombre + " es requerido")
	}
	return param, nil
}

func statusFromUpstream(code int) int {
	switch code {
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return http.StatusGatewayTimeout
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusBadGateway
	}
}
