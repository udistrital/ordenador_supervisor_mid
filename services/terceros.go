package services

import (
	"context"
	"fmt"

	"github.com/udistrital/ordenador_supervisor_mid/models"
	"github.com/udistrital/utils_oas/v2/request"
)

func GetTerceros(ctx context.Context, documento string) ([]models.TercerosResponse, error) {
	endpoint, err := getEndpoint("terceros")
	if err != nil {
		return nil, err
	}

	//Esa query se ve mal pero asi es como funciona el endpoint de terceros, no se puede cambiar
	url := fmt.Sprintf("%s/v1/tercero/identificacion?query=%s", endpoint, documento)

	var data []models.TercerosResponse
	if status, err := request.GetWithContext(ctx, url, &data); err != nil {
		return nil, &models.ErrorServicioExterno{
			Status: status,
			Err:    err,
		}
	}

	return data, nil
}
