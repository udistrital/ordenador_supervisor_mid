package models

import "fmt"

type ErrorServicioExterno struct {
	Status int
	Err    error
}

func (e *ErrorServicioExterno) Error() string {
	return fmt.Sprintf("falló el servicio externo con status %d: %v", e.Status, e.Err)
}

func (e *ErrorServicioExterno) Unwrap() error {
	return e.Err
}
