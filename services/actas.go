package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/udistrital/novedades_mid/models"
	"github.com/udistrital/novedades_mid/services/actaspdf"
)

var slugActa = regexp.MustCompile(`[^A-Za-z0-9]+`)

func GenerarActa(ctx context.Context, request models.GenerarActaRequest) (*models.ActaResponse, error) {
	if !request.TipoActa.Valido() {
		return nil, errorValidacion("tipo_acta", "tipo de acta no soportado")
	}
	if len(request.Datos) == 0 || string(request.Datos) == "null" {
		return nil, errorValidacion("datos", "los datos del acta son obligatorios")
	}

	payload, base, generator, err := prepararActa(request.TipoActa, request.Datos)
	if err != nil {
		return nil, err
	}
	if err := validarBase(base); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	pdfBytes, err := generator.Generar(ctx, payload)
	if err != nil {
		return nil, fmt.Errorf("construir acta %s: %w", request.TipoActa, err)
	}
	if len(pdfBytes) < 5 || string(pdfBytes[:5]) != "%PDF-" {
		return nil, fmt.Errorf("el generador produjo un documento PDF inválido")
	}
	format := actaspdf.Formatos[string(request.TipoActa)]
	contractSlug := strings.Trim(slugActa.ReplaceAllString(base.Contrato.NumeroContrato, "_"), "_")
	if contractSlug == "" {
		contractSlug = "sn"
	}
	return &models.ActaResponse{
		Success:    true,
		Filename:   fmt.Sprintf("acta_%s_contrato_%s_%d.pdf", request.TipoActa, strings.ToLower(contractSlug), base.Contrato.Vigencia),
		FileBase64: base64.StdEncoding.EncodeToString(pdfBytes),
		Metadata: models.ActaMetadata{
			TipoActa: request.TipoActa, CodigoFormato: format.Codigo,
			VersionFormato: format.Version, NumeroContrato: base.Contrato.NumeroContrato,
			Vigencia: base.Contrato.Vigencia, FechaGeneracion: time.Now().UTC().Format(time.RFC3339),
			SizeBytes: len(pdfBytes),
		},
	}, nil
}

func prepararActa(tipo models.TipoActa, raw json.RawMessage) (interface{}, *models.ActaBase, actaspdf.GeneradorActa, error) {
	switch tipo {
	case models.TipoActaSuspension:
		var value models.SuspensionActa
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, nil, nil, errorJSONDatos(err)
		}
		value.AplicarValoresPorDefecto()
		if value.Motivo == "" {
			value.Motivo = "________"
		}
		if value.CiudadFirma == "" {
			value.CiudadFirma = actaspdf.CiudadFirmaDefecto
		}
		value.FechaReinicio = value.FechaFinSuspension.AddDias(1)
		if err := validarSuspension(&value); err != nil {
			return nil, nil, nil, err
		}
		return &value, &value.ActaBase, actaspdf.GeneradorSuspension{}, nil
	case models.TipoActaReinicio:
		var value models.ReinicioActa
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, nil, nil, errorJSONDatos(err)
		}
		value.AplicarValoresPorDefecto()
		if value.FechaReinicio == nil || value.FechaReinicio.IsZero() {
			calculated := value.SuspensionPrevia.FechaFinSuspension.AddDias(1)
			value.FechaReinicio = &calculated
		}
		if err := validarReinicio(&value); err != nil {
			return nil, nil, nil, err
		}
		return &value, &value.ActaBase, actaspdf.GeneradorReinicio{}, nil
	case models.TipoActaAdicionProrroga:
		var value models.AdicionProrrogaActa
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, nil, nil, errorJSONDatos(err)
		}
		value.AplicarValoresPorDefecto()
		var datosOriginales struct {
			Contrato struct {
				TipoContrato *string `json:"tipo_contrato"`
			} `json:"contrato"`
		}
		_ = json.Unmarshal(raw, &datosOriginales)
		if datosOriginales.Contrato.TipoContrato == nil || strings.TrimSpace(*datosOriginales.Contrato.TipoContrato) == "" {
			value.Contrato.TipoContrato = "Contrato de Prestación de Servicios Profesionales o Apoyo a la Gestión"
		}
		value.NuevoValorTotal = value.Contrato.ValorContrato.Add(value.ValorAdicion)
		if err := validarAdicionProrroga(&value); err != nil {
			return nil, nil, nil, err
		}
		return &value, &value.ActaBase, actaspdf.GeneradorAdicionProrroga{}, nil
	case models.TipoActaCesion:
		var value models.CesionActa
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, nil, nil, errorJSONDatos(err)
		}
		value.AplicarValoresPorDefecto()
		personaDefaultsServicio(&value.Cesionario)
		value.ValorCesionario = value.Contrato.ValorContrato.Sub(value.ValorDesembolsado.Add(value.ValorAFavor))
		if err := validarCesion(&value); err != nil {
			return nil, nil, nil, err
		}
		return &value, &value.ActaBase, actaspdf.GeneradorCesion{}, nil
	case models.TipoActaTerminacionLiquidacion:
		var value models.TerminacionLiquidacionActa
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, nil, nil, errorJSONDatos(err)
		}
		value.AplicarValoresPorDefecto()
		if value.FechaTerminacionOficio == nil && !value.FechaTerminacionAnticipada.IsZero() {
			fecha := value.FechaTerminacionAnticipada
			value.FechaTerminacionOficio = &fecha
		}
		if value.SaldoUniversidad == nil {
			calculated := value.Contrato.ValorContrato.Sub(value.ValorDesembolsado).Sub(value.SaldoContratista)
			value.SaldoUniversidad = &calculated
		}
		if err := validarTerminacion(&value); err != nil {
			return nil, nil, nil, err
		}
		return &value, &value.ActaBase, actaspdf.GeneradorTerminacionLiquidacion{}, nil
	default:
		return nil, nil, nil, errorValidacion("tipo_acta", "tipo de acta no soportado")
	}
}

func validarBase(base *models.ActaBase) error {
	details := make([]models.DetalleValidacionActa, 0)
	required(&details, "datos.contrato.numero_contrato", base.Contrato.NumeroContrato)
	if base.Contrato.Vigencia < 1990 || base.Contrato.Vigencia > 2100 {
		addDetail(&details, "datos.contrato.vigencia", "debe estar entre 1990 y 2100")
	}
	required(&details, "datos.contrato.objeto_contrato", base.Contrato.ObjetoContrato)
	if !base.Contrato.ValorContrato.GreaterThan(decimal.Zero) {
		addDetail(&details, "datos.contrato.valor_contrato", "debe ser mayor que cero")
	}
	required(&details, "datos.contrato.plazo", base.Contrato.Plazo)
	dateRequired(&details, "datos.contrato.fecha_suscripcion", base.Contrato.FechaSuscripcion)
	dateRequired(&details, "datos.contrato.fecha_inicio", base.Contrato.FechaInicio)
	validarPersona(&details, "datos.contrato.contratista", &base.Contrato.Contratista)
	if base.Contrato.PlazoDias != nil && *base.Contrato.PlazoDias < 0 {
		addDetail(&details, "datos.contrato.plazo_dias", "no puede ser negativo")
	}
	if base.Contrato.CDPVigencia != nil && (*base.Contrato.CDPVigencia < 1990 || *base.Contrato.CDPVigencia > 2100) {
		addDetail(&details, "datos.contrato.cdp_vigencia", "debe estar entre 1990 y 2100")
	}
	if base.TamanoLetra == nil || *base.TamanoLetra < 1 || *base.TamanoLetra > 50 {
		addDetail(&details, "datos.tamano_letra", "debe estar entre 1 y 50")
	}
	return detailsError(details)
}

func validarSuspension(value *models.SuspensionActa) error {
	details := make([]models.DetalleValidacionActa, 0)
	validarPersona(&details, "datos.contrato.supervisor", value.Contrato.Supervisor)
	validarPersona(&details, "datos.contrato.ordenador", value.Contrato.Ordenador)
	dateRequired(&details, "datos.fecha_inicio_suspension", value.FechaInicioSuspension)
	dateRequired(&details, "datos.fecha_fin_suspension", value.FechaFinSuspension)
	dateRequired(&details, "datos.fecha_solicitud", value.FechaSolicitud)
	dateRequired(&details, "datos.fecha_oficio_supervisor", value.FechaOficioSupervisor)
	dateRequired(&details, "datos.fecha_oficio_ordenador", value.FechaOficioOrdenador)
	required(&details, "datos.numero_oficio_supervisor", value.NumeroOficioSupervisor)
	required(&details, "datos.numero_oficio_ordenador", value.NumeroOficioOrdenador)
	if !value.FechaFinSuspension.IsZero() && value.FechaFinSuspension.Before(value.FechaInicioSuspension.Time) {
		addDetail(&details, "datos.fecha_fin_suspension", "no puede ser anterior a fecha_inicio_suspension")
	}
	if !value.FechaInicioSuspension.IsZero() && value.FechaInicioSuspension.Before(value.Contrato.FechaInicio.Time) {
		addDetail(&details, "datos.fecha_inicio_suspension", "la suspensión no puede iniciar antes del inicio del contrato")
	}
	return detailsError(details)
}

func validarReinicio(value *models.ReinicioActa) error {
	details := make([]models.DetalleValidacionActa, 0)
	validarPersona(&details, "datos.contrato.supervisor", value.Contrato.Supervisor)
	dateRequired(&details, "datos.suspension_previa.fecha_acta", value.SuspensionPrevia.FechaActa)
	dateRequired(&details, "datos.suspension_previa.fecha_inicio_suspension", value.SuspensionPrevia.FechaInicioSuspension)
	dateRequired(&details, "datos.suspension_previa.fecha_fin_suspension", value.SuspensionPrevia.FechaFinSuspension)
	if value.FechaReinicio == nil || value.FechaReinicio.IsZero() {
		addDetail(&details, "datos.fecha_reinicio", "es obligatoria o debe poder calcularse")
	} else if !value.FechaReinicio.After(value.SuspensionPrevia.FechaInicioSuspension.Time) {
		addDetail(&details, "datos.fecha_reinicio", "debe ser posterior al inicio de la suspensión")
	}
	return detailsError(details)
}

func validarAdicionProrroga(value *models.AdicionProrrogaActa) error {
	details := make([]models.DetalleValidacionActa, 0)
	validarPersona(&details, "datos.contrato.ordenador", value.Contrato.Ordenador)
	if !value.ValorAdicion.GreaterThan(decimal.Zero) {
		addDetail(&details, "datos.valor_adicion", "debe ser mayor que cero")
	}
	limit := value.Contrato.ValorContrato.Mul(decimal.NewFromInt(actaspdf.LimiteAdicionPorcentaje)).Div(decimal.NewFromInt(100))
	if value.ValorAdicion.GreaterThan(limit) {
		addDetail(&details, "datos.valor_adicion", fmt.Sprintf("la adición supera el 50%% del valor inicial (tope %s)", limit.String()))
	}
	if value.ProrrogaMeses < 0 || value.ProrrogaDias < 0 {
		addDetail(&details, "datos.prorroga", "meses y días no pueden ser negativos")
	}
	if value.ProrrogaMeses == 0 && value.ProrrogaDias == 0 {
		addDetail(&details, "datos.prorroga", "la prórroga es obligatoria: indique prorroga_meses y/o prorroga_dias")
	}
	required(&details, "datos.numero_oficio", value.NumeroOficio)
	required(&details, "datos.numero_solicitud", value.NumeroSolicitud)
	dateRequired(&details, "datos.fecha_oficio", value.FechaOficio)
	dateRequired(&details, "datos.fecha_solicitud", value.FechaSolicitud)
	return detailsError(details)
}

func validarCesion(value *models.CesionActa) error {
	details := make([]models.DetalleValidacionActa, 0)
	validarPersona(&details, "datos.contrato.supervisor", value.Contrato.Supervisor)
	validarPersona(&details, "datos.contrato.ordenador", value.Contrato.Ordenador)
	validarPersona(&details, "datos.cesionario", &value.Cesionario)
	dateRequired(&details, "datos.fecha_cesion", value.FechaCesion)
	dateRequired(&details, "datos.fecha_terminacion_cedente", value.FechaTerminacionCedente)
	dateRequired(&details, "datos.fecha_oficio_supervisor", value.FechaOficioSupervisor)
	dateRequired(&details, "datos.fecha_solicitud", value.FechaSolicitud)
	nonNegative(&details, "datos.valor_desembolsado", value.ValorDesembolsado)
	nonNegative(&details, "datos.valor_a_favor", value.ValorAFavor)
	if value.ValorDesembolsado.Add(value.ValorAFavor).GreaterThan(value.Contrato.ValorContrato) {
		addDetail(&details, "datos.valor_desembolsado", "valor_desembolsado + valor_a_favor no puede superar el valor del contrato")
	}
	required(&details, "datos.plazo_cedente", value.PlazoCedente)
	required(&details, "datos.dias_pago_cedente", value.DiasPagoCedente)
	required(&details, "datos.plazo_cesionario", value.PlazoCesionario)
	required(&details, "datos.numero_oficio_supervisor", value.NumeroOficioSupervisor)
	return detailsError(details)
}

func validarTerminacion(value *models.TerminacionLiquidacionActa) error {
	details := make([]models.DetalleValidacionActa, 0)
	validarPersona(&details, "datos.contrato.supervisor", value.Contrato.Supervisor)
	validarPersona(&details, "datos.contrato.ordenador", value.Contrato.Ordenador)
	dateRequired(&details, "datos.fecha_terminacion_anticipada", value.FechaTerminacionAnticipada)
	if value.FechaTerminacionOficio != nil && value.FechaTerminacionOficio.IsZero() {
		addDetail(&details, "datos.fecha_terminacion_oficio", "debe ser una fecha válida")
	}
	dateRequired(&details, "datos.fecha_certificacion", value.FechaCertificacion)
	dateRequired(&details, "datos.fecha_oficio_supervisor", value.FechaOficioSupervisor)
	dateRequired(&details, "datos.fecha_oficio_ordenador", value.FechaOficioOrdenador)
	dateRequired(&details, "datos.fecha_efectos_legales", value.FechaEfectosLegales)
	nonNegative(&details, "datos.valor_desembolsado", value.ValorDesembolsado)
	nonNegative(&details, "datos.saldo_contratista", value.SaldoContratista)
	if value.SaldoUniversidad == nil {
		addDetail(&details, "datos.saldo_universidad", "no pudo calcularse")
	} else {
		nonNegative(&details, "datos.saldo_universidad", *value.SaldoUniversidad)
		total := value.ValorDesembolsado.Add(value.SaldoContratista).Add(*value.SaldoUniversidad)
		if !total.Equal(value.Contrato.ValorContrato) {
			addDetail(&details, "datos.saldo_universidad", "el balance no cuadra con el valor del contrato")
		}
	}
	required(&details, "datos.numero_oficio_supervisor", value.NumeroOficioSupervisor)
	required(&details, "datos.numero_oficio_ordenador", value.NumeroOficioOrdenador)
	return detailsError(details)
}

func personaDefaultsServicio(person *models.PersonaActa) {
	if person.TipoDocumento == "" {
		person.TipoDocumento = "C.C."
	}
	if person.CiudadDocumento == "" {
		person.CiudadDocumento = "Bogotá"
	}
}

func validarPersona(details *[]models.DetalleValidacionActa, field string, person *models.PersonaActa) {
	if person == nil {
		addDetail(details, field, "es obligatorio")
		return
	}
	required(details, field+".nombre", person.Nombre)
	required(details, field+".documento", person.Documento)
}

func required(details *[]models.DetalleValidacionActa, field, value string) {
	if strings.TrimSpace(value) == "" {
		addDetail(details, field, "es obligatorio")
	}
}

func dateRequired(details *[]models.DetalleValidacionActa, field string, value models.FechaActa) {
	if value.IsZero() {
		addDetail(details, field, "es obligatoria y debe usar YYYY-MM-DD")
	}
}

func nonNegative(details *[]models.DetalleValidacionActa, field string, value decimal.Decimal) {
	if value.IsNegative() {
		addDetail(details, field, "no puede ser negativo")
	}
}

func addDetail(details *[]models.DetalleValidacionActa, field, message string) {
	*details = append(*details, models.DetalleValidacionActa{Campo: field, Mensaje: message})
}

func detailsError(details []models.DetalleValidacionActa) error {
	if len(details) == 0 {
		return nil
	}
	return &models.ErrorValidacionActa{Detalles: details}
}

func errorValidacion(field, message string) error {
	return &models.ErrorValidacionActa{Detalles: []models.DetalleValidacionActa{{Campo: field, Mensaje: message}}}
}

func errorJSONDatos(err error) error {
	return errorValidacion("datos", "estructura inválida: "+err.Error())
}
