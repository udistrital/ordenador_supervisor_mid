package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/udistrital/ordenador_supervisor_mid/models"
	"github.com/udistrital/utils_oas/v2/request"
)

const (
	supervisorDocumentos  = "supervisor_contrato_por_documento"
	supervisorDependencia = "supervisor_contrato_dependencia"
)

// Mapeo de dependencias a sus códigos correspondientes
// Valores de ambiente de pruebas
var DEPENDENCIAS_MAPPING = map[string]string{
	"122": "DEP12",
	"95":  "DEP180",
}

func GetSupervisorByDocumento(ctx context.Context, documento int) ([]models.Contrato, error) {
	endpoint, err := getEndpoint("ordenador_supervisor")
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/%s/%d", endpoint, supervisorDocumentos, documento)

	var data *models.SupervisorDocumentoResponse
	if status, err := request.GetWithContext(ctx, url, &data); err != nil {
		return nil, &models.ErrorServicioExterno{
			Status: status,
			Err:    err,
		}
	}
	if data == nil || data.Supervisor == nil || len(data.Supervisor.Contrato) == 0 {
		return nil, errors.New("No se encontraron franjas para el documento especificado")
	}

	supervisoresArray := data.Supervisor.Contrato
	terceroInfo, err := GetTerceros(ctx, supervisoresArray[0].Documento)
	if err != nil {
		return nil, err
	}

	for i := range supervisoresArray {
		if len(terceroInfo) > 0 {
			supervisoresArray[i].TerceroId = terceroInfo[0].Tercero.Id
		}
	}

	return ordenarContratosPorFecha(supervisoresArray), nil
}

func GetSupervisorByDependencia(ctx context.Context, dependenciaId string, fecha string) ([]models.Dependencia, error) {
	endpoint, err := getEndpoint("ordenador_supervisor")
	if err != nil {
		return nil, err
	}

	dependenciaLegacy, ok := DEPENDENCIAS_MAPPING[dependenciaId]
	if !ok {
		return nil, errors.New("Dependencia no encontrada en el diccionario: " + dependenciaId)
	}

	url := fmt.Sprintf("%s/%s/%s/%s", endpoint, supervisorDependencia, dependenciaLegacy, fecha)

	var data *models.SupervisorDependenciaResponse
	if status, err := request.GetWithContext(ctx, url, &data); err != nil {
		return nil, &models.ErrorServicioExterno{
			Status: status,
			Err:    err,
		}
	}

	if data == nil || data.Supervisor == nil || len(data.Supervisor.Dependencia) == 0 {
		return nil, fmt.Errorf("No se encontraron supervisores para la dependencia %s en la fecha %s", dependenciaId, fecha)
	}

	dependencias := data.Supervisor.Dependencia
	for i := range dependencias {
		terceroInfo, err := GetTerceros(ctx, dependencias[i].Documento)
		if err != nil {
			return nil, err
		}
		if len(terceroInfo) > 0 {
			dependencias[i].TerceroId = terceroInfo[0].Tercero.Id
		}
	}

	return dependencias, nil
}

func ordenarContratosPorFecha(contratos []models.Contrato) []models.Contrato {
	const layout = "2006-01-02Z07:00"

	slices.SortFunc(contratos, func(a, b models.Contrato) int {
		fechaA, errA := time.Parse(layout, a.FechaInicio)
		fechaB, errB := time.Parse(layout, b.FechaInicio)

		// Si hay un formato inválido, enviarlo al final
		if errA != nil && errB != nil {
			return 0
		}
		if errA != nil {
			return 1
		}
		if errB != nil {
			return -1
		}
		return fechaB.Compare(fechaA)
	})

	return contratos
}
