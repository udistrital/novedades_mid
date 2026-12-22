package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

const formatoFechaActa = "2006-01-02"

type TipoActa string

const (
	TipoActaSuspension             TipoActa = "suspension"
	TipoActaReinicio               TipoActa = "reinicio"
	TipoActaAdicionProrroga        TipoActa = "adicion_prorroga"
	TipoActaCesion                 TipoActa = "cesion"
	TipoActaTerminacionLiquidacion TipoActa = "terminacion_liquidacion"
)

func (t TipoActa) Valido() bool {
	switch t {
	case TipoActaSuspension, TipoActaReinicio, TipoActaAdicionProrroga,
		TipoActaCesion, TipoActaTerminacionLiquidacion:
		return true
	default:
		return false
	}
}

// FechaActa mantiene el contrato YYYY-MM-DD sin introducir zonas horarias.
type FechaActa struct {
	time.Time
}

func (f *FechaActa) UnmarshalJSON(data []byte) error {
	if string(data) == "null" || string(data) == `""` {
		f.Time = time.Time{}
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("la fecha debe ser una cadena YYYY-MM-DD: %w", err)
	}
	parsed, err := time.Parse(formatoFechaActa, value)
	if err != nil {
		return fmt.Errorf("fecha %q inválida; use YYYY-MM-DD", value)
	}
	f.Time = parsed
	return nil
}

func (f FechaActa) MarshalJSON() ([]byte, error) {
	if f.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(f.Format(formatoFechaActa))
}

func (f FechaActa) AddDias(dias int) FechaActa {
	return FechaActa{Time: f.AddDate(0, 0, dias)}
}

type GenerarActaRequest struct {
	TipoActa TipoActa        `json:"tipo_acta" required:"true" description:"Tipo de acta: suspension, reinicio, adicion_prorroga, cesion o terminacion_liquidacion."`
	Datos    json.RawMessage `json:"datos" required:"true" description:"Objeto específico para el tipo de acta. Consulte los ejemplos completos en examples/actas."`
}

type PersonaActa struct {
	Nombre          string  `json:"nombre"`
	Documento       string  `json:"documento"`
	TipoDocumento   string  `json:"tipo_documento,omitempty"`
	CiudadDocumento string  `json:"ciudad_documento,omitempty"`
	Apellidos       *string `json:"apellidos,omitempty"`
	Rol             *string `json:"rol,omitempty"`
	Resolucion      *string `json:"resolucion,omitempty"`
}

func (p PersonaActa) NombreCompleto() string {
	nombre := strings.TrimSpace(p.Nombre)
	if p.Apellidos != nil {
		nombre = strings.TrimSpace(nombre + " " + strings.TrimSpace(*p.Apellidos))
	}
	return nombre
}

type ContratoActa struct {
	NumeroContrato   string          `json:"numero_contrato"`
	Vigencia         int             `json:"vigencia"`
	TipoContrato     string          `json:"tipo_contrato,omitempty"`
	ObjetoContrato   string          `json:"objeto_contrato"`
	ValorContrato    decimal.Decimal `json:"valor_contrato"`
	Plazo            string          `json:"plazo"`
	PlazoDias        *int            `json:"plazo_dias,omitempty"`
	FechaSuscripcion FechaActa       `json:"fecha_suscripcion"`
	FechaInicio      FechaActa       `json:"fecha_inicio"`
	CDPNumero        *string         `json:"cdp_numero,omitempty"`
	RPNumero         *string         `json:"rp_numero,omitempty"`
	CDPVigencia      *int            `json:"cdp_vigencia,omitempty"`
	UnidadEjecutora  *int            `json:"unidad_ejecutora,omitempty"`
	Contratista      PersonaActa     `json:"contratista"`
	Supervisor       *PersonaActa    `json:"supervisor,omitempty"`
	Ordenador        *PersonaActa    `json:"ordenador,omitempty"`
}

type ActaBase struct {
	Contrato            ContratoActa `json:"contrato"`
	FechaExpedicionActa FechaActa    `json:"fecha_expedicion_acta,omitempty"`
	Elaboro             *string      `json:"elaboro,omitempty"`
	JefeJuridicaNombre  *string      `json:"jefe_juridica_nombre,omitempty"`
	NuevaClausula       *string      `json:"nueva_clausula,omitempty"`
	TamanoLetra         *int         `json:"tamano_letra,omitempty"`
}

func (b *ActaBase) AplicarValoresPorDefecto() {
	if strings.TrimSpace(b.Contrato.TipoContrato) == "" {
		b.Contrato.TipoContrato = "Contrato de Prestación de Servicios"
	}
	if b.Contrato.UnidadEjecutora == nil {
		value := 1
		b.Contrato.UnidadEjecutora = &value
	}
	if b.FechaExpedicionActa.IsZero() {
		now := time.Now().UTC()
		b.FechaExpedicionActa = FechaActa{Time: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)}
	}
	if b.TamanoLetra == nil {
		value := 10
		b.TamanoLetra = &value
	}
	personaDefaults(&b.Contrato.Contratista)
	if b.Contrato.Supervisor != nil {
		personaDefaults(b.Contrato.Supervisor)
	}
	if b.Contrato.Ordenador != nil {
		personaDefaults(b.Contrato.Ordenador)
	}
}

func personaDefaults(p *PersonaActa) {
	if strings.TrimSpace(p.TipoDocumento) == "" {
		p.TipoDocumento = "C.C."
	}
	if strings.TrimSpace(p.CiudadDocumento) == "" {
		p.CiudadDocumento = "Bogotá"
	}
}

type SuspensionPrevia struct {
	FechaActa             FechaActa `json:"fecha_acta"`
	FechaInicioSuspension FechaActa `json:"fecha_inicio_suspension"`
	FechaFinSuspension    FechaActa `json:"fecha_fin_suspension"`
}

type ReinicioPrevio struct {
	FechaActa FechaActa `json:"fecha_acta"`
}

type AdicionPrevia struct {
	Fecha           FechaActa       `json:"fecha"`
	ValorAdicion    decimal.Decimal `json:"valor_adicion"`
	ProrrogaMeses   int             `json:"prorroga_meses,omitempty"`
	ProrrogaDias    int             `json:"prorroga_dias,omitempty"`
	NumeroSolicitud *string         `json:"numero_solicitud,omitempty"`
	FechaSolicitud  *FechaActa      `json:"fecha_solicitud,omitempty"`
	FechaOficio     *FechaActa      `json:"fecha_oficio,omitempty"`
}

type CesionPrevia struct {
	FechaCesion   FechaActa `json:"fecha_cesion"`
	CedenteNombre string    `json:"cedente_nombre"`
}

type SuspensionActa struct {
	ActaBase
	FechaInicioSuspension  FechaActa `json:"fecha_inicio_suspension"`
	FechaFinSuspension     FechaActa `json:"fecha_fin_suspension"`
	Motivo                 string    `json:"motivo,omitempty"`
	FechaSolicitud         FechaActa `json:"fecha_solicitud"`
	NumeroOficioSupervisor string    `json:"numero_oficio_supervisor"`
	FechaOficioSupervisor  FechaActa `json:"fecha_oficio_supervisor"`
	NumeroOficioOrdenador  string    `json:"numero_oficio_ordenador"`
	FechaOficioOrdenador   FechaActa `json:"fecha_oficio_ordenador"`
	CiudadFirma            string    `json:"ciudad_firma,omitempty"`
	FechaReinicio          FechaActa `json:"-"`
}

type ReinicioActa struct {
	ActaBase
	SuspensionPrevia SuspensionPrevia `json:"suspension_previa"`
	FechaReinicio    *FechaActa       `json:"fecha_reinicio,omitempty"`
}

type AdicionProrrogaActa struct {
	ActaBase
	ValorAdicion       decimal.Decimal `json:"valor_adicion"`
	ProrrogaMeses      int             `json:"prorroga_meses,omitempty"`
	ProrrogaDias       int             `json:"prorroga_dias,omitempty"`
	NuevoPlazoContrato *string         `json:"nuevo_plazo_contrato,omitempty"`
	NumeroOficio       string          `json:"numero_oficio"`
	FechaOficio        FechaActa       `json:"fecha_oficio"`
	NumeroSolicitud    string          `json:"numero_solicitud"`
	FechaSolicitud     FechaActa       `json:"fecha_solicitud"`
	CesionPrevia       *CesionPrevia   `json:"cesion_previa,omitempty"`
	NuevoValorTotal    decimal.Decimal `json:"-"`
}

type CesionActa struct {
	ActaBase
	Cesionario              PersonaActa       `json:"cesionario"`
	FechaCesion             FechaActa         `json:"fecha_cesion"`
	FechaTerminacionCedente FechaActa         `json:"fecha_terminacion_cedente"`
	ValorDesembolsado       decimal.Decimal   `json:"valor_desembolsado"`
	ValorAFavor             decimal.Decimal   `json:"valor_a_favor"`
	PlazoCedente            string            `json:"plazo_cedente"`
	DiasPagoCedente         string            `json:"dias_pago_cedente"`
	PlazoCesionario         string            `json:"plazo_cesionario"`
	NumeroOficioSupervisor  string            `json:"numero_oficio_supervisor"`
	FechaOficioSupervisor   FechaActa         `json:"fecha_oficio_supervisor"`
	NumeroSolicitud         *string           `json:"numero_solicitud,omitempty"`
	FechaSolicitud          FechaActa         `json:"fecha_solicitud"`
	SuspensionPrevia        *SuspensionPrevia `json:"suspension_previa,omitempty"`
	ReinicioPrevio          *ReinicioPrevio   `json:"reinicio_previo,omitempty"`
	AdicionPrevia           *AdicionPrevia    `json:"adicion_previa,omitempty"`
	NuevoConsiderando       *string           `json:"nuevo_considerando,omitempty"`
	ValorCesionario         decimal.Decimal   `json:"-"`
}

type TerminacionLiquidacionActa struct {
	ActaBase
	FechaTerminacionAnticipada FechaActa        `json:"fecha_terminacion_anticipada"`
	FechaTerminacionOficio     *FechaActa       `json:"fecha_terminacion_oficio,omitempty"`
	ValorDesembolsado          decimal.Decimal  `json:"valor_desembolsado"`
	SaldoContratista           decimal.Decimal  `json:"saldo_contratista"`
	SaldoUniversidad           *decimal.Decimal `json:"saldo_universidad,omitempty"`
	FechaCertificacion         FechaActa        `json:"fecha_certificacion"`
	NumeroOficioSupervisor     string           `json:"numero_oficio_supervisor"`
	FechaOficioSupervisor      FechaActa        `json:"fecha_oficio_supervisor"`
	NumeroOficioOrdenador      string           `json:"numero_oficio_ordenador"`
	FechaOficioOrdenador       FechaActa        `json:"fecha_oficio_ordenador"`
	FechaEfectosLegales        FechaActa        `json:"fecha_efectos_legales"`
	AdicionPrevia              *AdicionPrevia   `json:"adicion_previa,omitempty"`
}

type ActaMetadata struct {
	TipoActa        TipoActa `json:"tipo_acta"`
	CodigoFormato   string   `json:"codigo_formato"`
	VersionFormato  string   `json:"version_formato"`
	NumeroContrato  string   `json:"numero_contrato"`
	Vigencia        int      `json:"vigencia"`
	FechaGeneracion string   `json:"fecha_generacion"`
	SizeBytes       int      `json:"size_bytes"`
}

type ActaResponse struct {
	Success    bool         `json:"success" required:"true" description:"Indica que el PDF se generó correctamente." example:"true"`
	Filename   string       `json:"filename" required:"true" description:"Nombre del archivo PDF generado."`
	FileBase64 string       `json:"file_base64" required:"true" description:"Contenido del PDF codificado en base64."`
	Metadata   ActaMetadata `json:"metadata" required:"true" description:"Metadatos del formato y del contrato incluidos en el acta."`
}

type DetalleValidacionActa struct {
	Campo   string `json:"campo"`
	Mensaje string `json:"mensaje"`
}

type ErrorActaResponse struct {
	Success bool                    `json:"success"`
	Error   string                  `json:"error"`
	Detail  []DetalleValidacionActa `json:"detail,omitempty"`
}

type ErrorValidacionActa struct {
	Detalles []DetalleValidacionActa
}

func (e *ErrorValidacionActa) Error() string {
	if len(e.Detalles) == 0 {
		return "datos del acta inválidos"
	}
	return e.Detalles[0].Mensaje
}
