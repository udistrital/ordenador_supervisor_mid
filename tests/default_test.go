package test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/udistrital/ordenador_supervisor_mid/models"
	"github.com/udistrital/ordenador_supervisor_mid/services"
)

func init() {
	_, file, _, _ := runtime.Caller(0)
	appPath, err := filepath.Abs(filepath.Dir(filepath.Join(file, ".."+string(filepath.Separator))))
	if err != nil {
		panic(err)
	}
	beego.TestBeegoInit(appPath)
}

func setEndpoint(t *testing.T, name, endpoint string) {
	t.Helper()
	if err := beego.AppConfig.Set(name, endpoint); err != nil {
		t.Fatalf("no se pudo configurar %s: %v", name, err)
	}
}

func respondJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = fmt.Fprint(w, body)
}

func newTercerosServer(t *testing.T, expectedDocument string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tercero/identificacion" {
			t.Errorf("ruta inesperada de terceros: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("query"); got != expectedDocument {
			t.Errorf("documento consultado = %q; se esperaba %q", got, expectedDocument)
		}
		respondJSON(w, http.StatusOK, `[{"Tercero":{"Id":987}}]`)
	}))
	t.Cleanup(server.Close)
	setEndpoint(t, "terceros", server.URL+"/")
	return server
}

func TestGetOrdenadorById(t *testing.T) {
	t.Run("devuelve el ordenador", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/ordenadores/42" {
				t.Errorf("ruta = %q; se esperaba /ordenadores/42", r.URL.Path)
			}
			respondJSON(w, http.StatusOK, `{"ordenadores":{"ordenador":[{"id":"42"}]}}`)
		}))
		t.Cleanup(server.Close)
		setEndpoint(t, "ordenador_supervisor", server.URL)

		result, err := services.GetOrdenadorById(context.Background(), 42)
		if err != nil {
			t.Fatalf("GetOrdenadorById devolvió error: %v", err)
		}
		if got := result.Ordenadores.Ordenador[0].Id; got != "42" {
			t.Fatalf("id = %q; se esperaba 42", got)
		}
	})

	t.Run("rechaza una respuesta sin ordenador", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			respondJSON(w, http.StatusOK, `{"ordenadores":{"ordenador":[]}}`)
		}))
		t.Cleanup(server.Close)
		setEndpoint(t, "ordenador_supervisor", server.URL)

		if _, err := services.GetOrdenadorById(context.Background(), 42); err == nil {
			t.Fatal("se esperaba error para una respuesta vacía")
		}
	})

	t.Run("conserva el status del servicio externo", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			respondJSON(w, http.StatusServiceUnavailable, `{"error":"unavailable"}`)
		}))
		t.Cleanup(server.Close)
		setEndpoint(t, "ordenador_supervisor", server.URL)

		_, err := services.GetOrdenadorById(context.Background(), 42)
		var upstreamErr *models.ErrorServicioExterno
		if !errors.As(err, &upstreamErr) {
			t.Fatalf("se esperaba ErrorServicioExterno, se obtuvo %v", err)
		}
		if upstreamErr.Status != http.StatusServiceUnavailable {
			t.Fatalf("status = %d; se esperaba %d", upstreamErr.Status, http.StatusServiceUnavailable)
		}
	})
}

func TestGetRolOrdenadores(t *testing.T) {
	t.Run("devuelve los roles", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/rol_ordenador" {
				t.Errorf("ruta inesperada: %s", r.URL.Path)
			}
			respondJSON(w, http.StatusOK, `{"rol":{"ordenador":[{"id":"1","rol":"Rector"}]}}`)
		}))
		t.Cleanup(server.Close)
		setEndpoint(t, "ordenador_supervisor", server.URL)

		result, err := services.GetRolOrdenadores(context.Background())
		if err != nil {
			t.Fatalf("GetRolOrdenadores devolvió error: %v", err)
		}
		if len(result.Ordenador) != 1 || result.Ordenador[0].Rol != "Rector" {
			t.Fatalf("resultado inesperado: %+v", result)
		}
	})

	t.Run("rechaza una respuesta nula", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			respondJSON(w, http.StatusOK, `null`)
		}))
		t.Cleanup(server.Close)
		setEndpoint(t, "ordenador_supervisor", server.URL)

		if _, err := services.GetRolOrdenadores(context.Background()); err == nil {
			t.Fatal("se esperaba error para una respuesta nula")
		}
	})
}

func TestGetSupervisorByDocumentoOrdenaYEnriquece(t *testing.T) {
	newTercerosServer(t, "123")

	supervisoresServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/supervisor_contrato_por_documento/123" {
			t.Errorf("ruta inesperada: %s", r.URL.Path)
		}
		respondJSON(w, http.StatusOK,
			`{"supervisor":{"contrato":[`+
				`{"documento":"123","fecha_inicio":"2023-01-10+00:00"},`+
				`{"documento":"123","fecha_inicio":"2024-01-10+00:00"}`+
				`]}}`,
		)
	}))
	t.Cleanup(supervisoresServer.Close)
	setEndpoint(t, "ordenador_supervisor", supervisoresServer.URL)

	result, err := services.GetSupervisorByDocumento(context.Background(), 123)
	if err != nil {
		t.Fatalf("GetSupervisorByDocumento devolvió error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("se recibieron %d contratos; se esperaban 2", len(result))
	}
	if result[0].FechaInicio != "2024-01-10+00:00" {
		t.Errorf("el contrato más reciente quedó primero con fecha %q", result[0].FechaInicio)
	}
	for _, contrato := range result {
		if contrato.TerceroId != 987 {
			t.Errorf("TerceroId = %d; se esperaba 987", contrato.TerceroId)
		}
	}
}

func TestGetSupervisorByDependencia(t *testing.T) {
	t.Run("consulta dependencia y enriquece tercero", func(t *testing.T) {
		newTercerosServer(t, "456")
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/supervisor_contrato_dependencia/DEP12/2024-05-01" {
				t.Errorf("ruta inesperada: %s", r.URL.Path)
			}
			respondJSON(w, http.StatusOK,
				`{"supervisor":{"dependencia":[{"documento":"456","nombre":"Supervisor"}]}}`,
			)
		}))
		t.Cleanup(server.Close)
		setEndpoint(t, "ordenador_supervisor", server.URL)

		result, err := services.GetSupervisorByDependencia(context.Background(), "122", "2024-05-01")
		if err != nil {
			t.Fatalf("GetSupervisorByDependencia devolvió error: %v", err)
		}
		if len(result) != 1 || result[0].TerceroId != 987 {
			t.Fatalf("resultado inesperado: %+v", result)
		}
	})

	t.Run("rechaza dependencia sin mapeo", func(t *testing.T) {
		setEndpoint(t, "ordenador_supervisor", "http://127.0.0.1")
		if _, err := services.GetSupervisorByDependencia(context.Background(), "999", "2024-05-01"); err == nil {
			t.Fatal("se esperaba error para una dependencia sin mapeo")
		}
	})
}

func TestGetOrdenadorActual(t *testing.T) {
	newTercerosServer(t, "789")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ordenador_fecha" {
			t.Errorf("ruta inesperada: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("rol_id"); got != "Rector" {
			t.Errorf("rol_id = %q; se esperaba Rector", got)
		}
		if got := r.URL.Query().Get("fecha_fin"); got != time.Now().Format(time.DateOnly) {
			t.Errorf("fecha_fin = %q; no corresponde a la fecha actual", got)
		}
		respondJSON(w, http.StatusOK,
			`{"ordenador":{"fechas":[{"documento":"789","id":"ordenador-1"}]}}`,
		)
	}))
	t.Cleanup(server.Close)
	setEndpoint(t, "ordenador_supervisor", server.URL)

	result, err := services.GetOrdenadorActual(context.Background(), "Rector")
	if err != nil {
		t.Fatalf("GetOrdenadorActual devolvió error: %v", err)
	}
	if len(result) != 1 || result[0].TerceroId != 987 {
		t.Fatalf("resultado inesperado: %+v", result)
	}
}

func TestGetTerceros(t *testing.T) {
	newTercerosServer(t, "321")

	result, err := services.GetTerceros(context.Background(), "321")
	if err != nil {
		t.Fatalf("GetTerceros devolvió error: %v", err)
	}
	if len(result) != 1 || result[0].Tercero.Id != 987 {
		t.Fatalf("resultado inesperado: %+v", result)
	}
}
