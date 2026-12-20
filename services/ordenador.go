package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/udistrital/ordenador_supervisor_mid/models"
	"github.com/udistrital/utils_oas/v2/request"
)

const (
	ordenadores    = "ordenadores"
	rolOrdenador   = "rol_ordenador"
	ordenadorFecha = "ordenador_fecha"
)

func GetOrdenadorById(ctx context.Context, id int) (*models.OrdenadorResponse, error) {
	endpoint, err := getEndpoint("ordenador_supervisor")

	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/%s/%d", endpoint, ordenadores, id)

	var data *models.OrdenadorResponse
	if status, err := request.GetWithContext(ctx, url, &data); err != nil {
		return nil, &models.ErrorServicioExterno{
			Status: status,
			Err:    err,
		}
	}
	if data == nil || data.Ordenadores == nil || len(data.Ordenadores.Ordenador) == 0 {
		return nil, errors.New("No se encontró el ordenador con ID: " + strconv.Itoa(id))
	}

	return data, nil
}

func GetRolOrdenadores(ctx context.Context) (*models.Rol, error) {
	endpoint, err := getEndpoint("ordenador_supervisor")
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/%s", endpoint, rolOrdenador)

	var data *models.RolOrdenadorResponse
	if status, err := request.GetWithContext(ctx, url, &data); err != nil {
		return nil, &models.ErrorServicioExterno{
			Status: status,
			Err:    err,
		}
	}

	if data == nil || data.Rol == nil || len(data.Rol.Ordenador) == 0 {
		return nil, errors.New("No se encontraron roles de ordenador")
	}

	roles := data.Rol

	return roles, nil
}

func GetOrdenadorActual(ctx context.Context, rol string) ([]models.Ordenador, error) {
	endpoint, err := getEndpoint("ordenador_supervisor")
	if err != nil {
		return nil, err
	}
	fecheActual := time.Now().Format(time.DateOnly)
	url := fmt.Sprintf("%s/%s?fecha_fin=%s&rol_id=%s", endpoint, ordenadorFecha, fecheActual, rol)

	var data *models.RolFechasResponse
	if status, err := request.GetWithContext(ctx, url, &data); err != nil {
		return nil, &models.ErrorServicioExterno{
			Status: status,
			Err:    err,
		}
	}

	if data == nil || data.Ordenador == nil || len(data.Ordenador.Fechas) == 0 {
		return nil, errors.New("No se encontró el ordenador actual para el rol: " + rol)
	}

	ordenadoresArray := data.Ordenador.Fechas

	for i := range ordenadoresArray {
		terceroInfo, err := GetTerceros(ctx, ordenadoresArray[i].Documento)
		if err != nil {
			return nil, err
		}
		if len(terceroInfo) != 0 {
			ordenadoresArray[i].TerceroId = terceroInfo[0].Tercero.Id
		}
	}

	return ordenadoresArray, nil
}
