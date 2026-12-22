package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/udistrital/novedades_mid/models"
	"github.com/udistrital/novedades_mid/services/actaspdf"
)

func personaPrueba(nombre string) map[string]interface{} {
	return map[string]interface{}{
		"nombre": nombre, "documento": "1010101010", "tipo_documento": "C.C.",
		"ciudad_documento": "Bogotá", "rol": "Director", "resolucion": "Resolución 262-2025",
	}
}

func contratoPrueba() map[string]interface{} {
	return map[string]interface{}{
		"numero_contrato": "1234", "vigencia": 2024,
		"tipo_contrato":   "Contrato de Prestación de Servicios",
		"objeto_contrato": "Prestar servicios profesionales de apoyo administrativo",
		"valor_contrato":  "10000000", "plazo": "tres (3) meses", "plazo_dias": 90,
		"fecha_suscripcion": "2024-02-05", "fecha_inicio": "2024-03-01",
		"cdp_numero": "CDP-001", "rp_numero": "RP-001", "cdp_vigencia": 2024,
		"unidad_ejecutora": 1, "contratista": personaPrueba("Juan Pérez"),
		"supervisor": personaPrueba("María Supervisor"), "ordenador": personaPrueba("Ana Ordenador"),
	}
}

func datosPorTipo(tipo models.TipoActa) map[string]interface{} {
	base := map[string]interface{}{
		"contrato": contratoPrueba(), "fecha_expedicion_acta": "2024-04-09",
		"elaboro": "Laura Niño", "jefe_juridica_nombre": "Ana Torres", "tamano_letra": 10,
	}
	switch tipo {
	case models.TipoActaSuspension:
		base["fecha_inicio_suspension"] = "2024-04-10"
		base["fecha_fin_suspension"] = "2024-04-30"
		base["motivo"] = "Fuerza mayor"
		base["fecha_solicitud"] = "2024-04-05"
		base["numero_oficio_supervisor"] = "OF-456"
		base["fecha_oficio_supervisor"] = "2024-04-06"
		base["numero_oficio_ordenador"] = "OF-789"
		base["fecha_oficio_ordenador"] = "2024-04-08"
	case models.TipoActaReinicio:
		base["suspension_previa"] = map[string]interface{}{
			"fecha_acta": "2024-04-09", "fecha_inicio_suspension": "2024-04-10", "fecha_fin_suspension": "2024-04-30",
		}
	case models.TipoActaAdicionProrroga:
		base["valor_adicion"] = 2000000
		base["prorroga_meses"] = 2
		base["prorroga_dias"] = 15
		base["numero_oficio"] = "OF-321"
		base["fecha_oficio"] = "2024-05-15"
		base["numero_solicitud"] = "SN-123"
		base["fecha_solicitud"] = "2024-05-14"
	case models.TipoActaCesion:
		base["cesionario"] = personaPrueba("Pedro Díaz López")
		base["fecha_cesion"] = "2024-06-25"
		base["fecha_terminacion_cedente"] = "2024-06-24"
		base["valor_desembolsado"] = "5000000"
		base["valor_a_favor"] = 1000000
		base["plazo_cedente"] = "un (1) mes"
		base["dias_pago_cedente"] = "quince (15) días"
		base["plazo_cesionario"] = "dos (2) meses"
		base["numero_oficio_supervisor"] = "OF-456"
		base["fecha_oficio_supervisor"] = "2024-06-20"
		base["fecha_solicitud"] = "2024-06-18"
	case models.TipoActaTerminacionLiquidacion:
		base["fecha_terminacion_anticipada"] = "2024-06-30"
		base["valor_desembolsado"] = "5000000"
		base["saldo_contratista"] = 3000000
		base["fecha_certificacion"] = "2024-06-28"
		base["numero_oficio_supervisor"] = "OF-456"
		base["fecha_oficio_supervisor"] = "2024-06-20"
		base["numero_oficio_ordenador"] = "OF-789"
		base["fecha_oficio_ordenador"] = "2024-06-22"
		base["fecha_efectos_legales"] = "2024-07-01"
	}
	return base
}

func requestPrueba(t *testing.T, tipo models.TipoActa, datos map[string]interface{}) models.GenerarActaRequest {
	t.Helper()
	raw, err := json.Marshal(datos)
	if err != nil {
		t.Fatal(err)
	}
	return models.GenerarActaRequest{TipoActa: tipo, Datos: raw}
}

func assertValidation(t *testing.T, err error) {
	t.Helper()
	var validation *models.ErrorValidacionActa
	if !errors.As(err, &validation) {
		t.Fatalf("se esperaba ErrorValidacionActa, se obtuvo %T: %v", err, err)
	}
}

func TestGenerarCincoTiposDeActa(t *testing.T) {
	types := []models.TipoActa{
		models.TipoActaSuspension, models.TipoActaReinicio, models.TipoActaAdicionProrroga,
		models.TipoActaCesion, models.TipoActaTerminacionLiquidacion,
	}
	for _, tipo := range types {
		t.Run(string(tipo), func(t *testing.T) {
			response, err := GenerarActa(context.Background(), requestPrueba(t, tipo, datosPorTipo(tipo)))
			if err != nil {
				t.Fatal(err)
			}
			pdf, err := base64.StdEncoding.DecodeString(response.FileBase64)
			if err != nil {
				t.Fatalf("base64 inválido: %v", err)
			}
			if !strings.HasPrefix(string(pdf), "%PDF-") {
				t.Fatal("el contenido no empieza con %PDF-")
			}
			if len(pdf) != response.Metadata.SizeBytes {
				t.Fatalf("size_bytes=%d, tamaño real=%d", response.Metadata.SizeBytes, len(pdf))
			}
			if len(pdf) < 2000 {
				t.Fatalf("PDF demasiado pequeño: %d bytes", len(pdf))
			}
			if !strings.HasSuffix(response.Filename, ".pdf") {
				t.Fatalf("nombre inesperado: %s", response.Filename)
			}
		})
	}
}

func TestValidacionesDeNegocio(t *testing.T) {
	t.Run("tipo desconocido", func(t *testing.T) {
		_, err := GenerarActa(context.Background(), requestPrueba(t, "otro", datosPorTipo(models.TipoActaSuspension)))
		assertValidation(t, err)
	})
	t.Run("tamano de letra fuera de rango", func(t *testing.T) {
		data := datosPorTipo(models.TipoActaSuspension)
		data["tamano_letra"] = 0
		_, err := GenerarActa(context.Background(), requestPrueba(t, models.TipoActaSuspension, data))
		assertValidation(t, err)
	})
	t.Run("persona obligatoria", func(t *testing.T) {
		data := datosPorTipo(models.TipoActaSuspension)
		data["contrato"].(map[string]interface{})["ordenador"] = nil
		_, err := GenerarActa(context.Background(), requestPrueba(t, models.TipoActaSuspension, data))
		assertValidation(t, err)
	})
	t.Run("periodo de suspension invertido", func(t *testing.T) {
		data := datosPorTipo(models.TipoActaSuspension)
		data["fecha_inicio_suspension"] = "2024-04-30"
		data["fecha_fin_suspension"] = "2024-04-10"
		_, err := GenerarActa(context.Background(), requestPrueba(t, models.TipoActaSuspension, data))
		assertValidation(t, err)
	})
	t.Run("adicion superior al 50 por ciento", func(t *testing.T) {
		data := datosPorTipo(models.TipoActaAdicionProrroga)
		data["valor_adicion"] = "5000001"
		_, err := GenerarActa(context.Background(), requestPrueba(t, models.TipoActaAdicionProrroga, data))
		assertValidation(t, err)
	})
	t.Run("adicion sin prorroga", func(t *testing.T) {
		data := datosPorTipo(models.TipoActaAdicionProrroga)
		data["prorroga_meses"] = 0
		data["prorroga_dias"] = 0
		_, err := GenerarActa(context.Background(), requestPrueba(t, models.TipoActaAdicionProrroga, data))
		assertValidation(t, err)
	})
	t.Run("cesion supera contrato", func(t *testing.T) {
		data := datosPorTipo(models.TipoActaCesion)
		data["valor_desembolsado"] = "9000000"
		data["valor_a_favor"] = "2000000"
		_, err := GenerarActa(context.Background(), requestPrueba(t, models.TipoActaCesion, data))
		assertValidation(t, err)
	})
	t.Run("balance terminacion no cuadra", func(t *testing.T) {
		data := datosPorTipo(models.TipoActaTerminacionLiquidacion)
		data["saldo_universidad"] = "9999999"
		_, err := GenerarActa(context.Background(), requestPrueba(t, models.TipoActaTerminacionLiquidacion, data))
		assertValidation(t, err)
	})
}

func TestReinicioCalculado(t *testing.T) {
	request := requestPrueba(t, models.TipoActaReinicio, datosPorTipo(models.TipoActaReinicio))
	payload, _, _, err := prepararActa(request.TipoActa, request.Datos)
	if err != nil {
		t.Fatal(err)
	}
	value := payload.(*models.ReinicioActa)
	if value.FechaReinicio == nil || value.FechaReinicio.Format("2006-01-02") != "2024-05-01" {
		t.Fatalf("fecha de reinicio inesperada: %#v", value.FechaReinicio)
	}
}

func TestFechaTerminacionOficio(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		fecha  string
		espera string
	}{
		{"valor por defecto", "", "2024-06-30"},
		{"fecha distinta", "2024-07-01", "2024-07-01"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			datos := datosPorTipo(models.TipoActaTerminacionLiquidacion)
			if caso.fecha != "" {
				datos["fecha_terminacion_oficio"] = caso.fecha
			}
			solicitud := requestPrueba(t, models.TipoActaTerminacionLiquidacion, datos)
			payload, _, _, err := prepararActa(solicitud.TipoActa, solicitud.Datos)
			if err != nil {
				t.Fatal(err)
			}
			fecha := payload.(*models.TerminacionLiquidacionActa).FechaTerminacionOficio
			if fecha == nil || fecha.Format("2006-01-02") != caso.espera {
				t.Fatalf("fecha del oficio inesperada: %#v", fecha)
			}
		})
	}
}

func TestEscapeTextoUsuario(t *testing.T) {
	escaped := actaspdf.EscapeTextoUsuario("A & B <script>alert(1)</script>")
	if strings.Contains(escaped, "<script>") || !strings.Contains(escaped, "A & B") {
		t.Fatalf("escape inesperado: %s", escaped)
	}
}

func TestGeneracionNoDependeDelDirectorioDeTrabajo(t *testing.T) {
	current, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(current) })
	_, err = GenerarActa(context.Background(), requestPrueba(t, models.TipoActaSuspension, datosPorTipo(models.TipoActaSuspension)))
	if err != nil {
		t.Fatal(err)
	}
}
