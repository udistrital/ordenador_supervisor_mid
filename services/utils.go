package services

import (
	"errors"

	beego "github.com/beego/beego/v2/server/web"
)

func getEndpoint(name string) (string, error) {
	endpoint, err := beego.AppConfig.String(name)
	if err != nil {
		return "", errors.New("No se encontró el endpoint para " + name)
	}
	return endpoint, nil
}
