package services

import (
	"errors"
	"net/http"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/udistrital/ordenador_supervisor_mid/models"
)

func getEndpoint(name string) (string, error) {
	endpoint, err := beego.AppConfig.String(name)
	if err != nil {
		return "", &models.ErrorServicioExterno{
			Err:    errors.New("No se pudo cargar el endpoint para " + name),
			Status: http.StatusBadGateway,
		}
	}
	if len(endpoint) == 0 {
		return "", &models.ErrorServicioExterno{
			Err:    errors.New("No se encontró el endpoint para " + name),
			Status: http.StatusBadGateway,
		}
	}
	return endpoint, nil
}
