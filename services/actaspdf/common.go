package actaspdf

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/udistrital/novedades_mid/models"
)

type GeneradorActa interface {
	Generar(ctx context.Context, datos interface{}) ([]byte, error)
}

type Contexto map[string]string

var marcador = regexp.MustCompile(`\{[a-zA-Z0-9_]+\}`)

func T(template string, ctx Contexto) string {
	result := template
	for key, value := range ctx {
		result = strings.ReplaceAll(result, "{"+key+"}", value)
	}
	return marcador.ReplaceAllString(result, vacio)
}

func ContextoComun(base *models.ActaBase) Contexto {
	k := base.Contrato
	ctx := Contexto{
		"numero_contrato":       EscapeTextoUsuario(k.NumeroContrato),
		"vigencia":              fmt.Sprint(k.Vigencia),
		"tipo_contrato":         EscapeTextoUsuario(k.TipoContrato),
		"objeto_contrato":       EscapeTextoUsuario(k.ObjetoContrato),
		"valor":                 Moneda(k.ValorContrato),
		"valor_letras":          MonedaLetras(k.ValorContrato),
		"plazo":                 EscapeTextoUsuario(k.Plazo),
		"plazo_dias":            OVacio(k.PlazoDias),
		"fecha_suscripcion":     FechaLetras(k.FechaSuscripcion),
		"fecha_inicio":          FechaLetras(k.FechaInicio),
		"cdp_numero":            EscapeTextoUsuario(OVacio(k.CDPNumero)),
		"rp_numero":             EscapeTextoUsuario(OVacio(k.RPNumero)),
		"cdp_vigencia":          OVacio(k.CDPVigencia),
		"universidad":           Universidad,
		"nit":                   NITUniversidad,
		"acuerdo":               AcuerdoEstatuto,
		"resolucion_rectoria":   ResolucionRectoria,
		"fecha_expedicion_acta": FechaLetras(base.FechaExpedicionActa),
		"elaboro":               EscapeTextoUsuario(OVacio(base.Elaboro)),
		"jefe_juridica_nombre":  EscapeTextoUsuario(OVacio(base.JefeJuridicaNombre)),
	}
	agregarPersona(ctx, "contratista", &k.Contratista)
	agregarPersona(ctx, "supervisor", k.Supervisor)
	agregarPersona(ctx, "ordenador", k.Ordenador)
	return ctx
}

func agregarPersona(ctx Contexto, prefix string, person *models.PersonaActa) {
	if person == nil {
		return
	}
	ctx[prefix+"_nombre"] = EscapeTextoUsuario(person.NombreCompleto())
	ctx[prefix+"_documento"] = EscapeTextoUsuario(person.Documento)
	ctx[prefix+"_tipo_doc"] = EscapeTextoUsuario(person.TipoDocumento)
	ctx[prefix+"_ciudad"] = EscapeTextoUsuario(person.CiudadDocumento)
	ctx[prefix+"_rol"] = EscapeTextoUsuario(OVacio(person.Rol))
	ctx[prefix+"_resolucion"] = EscapeTextoUsuario(OVacio(person.Resolucion))
}

func (d *Documento) Considerandos(items []string, ctx Contexto) {
	for index, item := range items {
		d.Parrafo(fmt.Sprintf("<b>%d.</b> %s", index+1, T(item, ctx)))
	}
}

type Clausula struct {
	Encabezado string
	Cuerpo     string
}

func (d *Documento) Clausulas(items []Clausula, ctx Contexto, desde int) {
	for index, item := range items {
		ordinalIndex := index + desde
		ordinal := fmt.Sprintf("%d", ordinalIndex+1)
		if ordinalIndex >= 0 && ordinalIndex < len(ordinales) {
			ordinal = ordinales[ordinalIndex]
		}
		prefix := fmt.Sprintf("<b>CLÁUSULA %s.</b>", ordinal)
		if strings.TrimSpace(item.Encabezado) != "" {
			prefix = fmt.Sprintf("<b>CLÁUSULA %s: %s</b>", ordinal, item.Encabezado)
		}
		d.Parrafo(prefix + " " + T(item.Cuerpo, ctx))
	}
}

func AgregarNuevaClausula(items []Clausula, clause *string) []Clausula {
	if clause == nil || strings.TrimSpace(*clause) == "" {
		return items
	}
	return append(items, Clausula{Cuerpo: EscapeTextoUsuario(*clause)})
}

func (d *Documento) AgregarRevision(base *models.ActaBase, ctx Contexto) {
	cargoElaboro := "Abogado Oficina de Contratación"
	cargoAprobo := "Jefe Oficina de Contratación"
	approved := ctx["jefe_juridica_nombre"]
	if base.Contrato.UnidadEjecutora == nil || *base.Contrato.UnidadEjecutora != 1 {
		cargoElaboro = "CPS Coordinadora Legal - Ofex"
		cargoAprobo = "Jefe Oficina de Extensión y Supervisor - Ofex"
		if approved == vacio {
			approved = ctx["ordenador_nombre"]
		}
	}
	d.Revision(ctx["elaboro"], cargoElaboro, approved, cargoAprobo)
}

func DocumentoPara(ctx context.Context, tipo models.TipoActa, base *models.ActaBase, pie []string) (*Documento, error) {
	format, ok := Formatos[string(tipo)]
	if !ok {
		return nil, fmt.Errorf("formato no configurado para %s", tipo)
	}
	if base.TamanoLetra == nil {
		return nil, fmt.Errorf("tamaño de letra no configurado")
	}
	return NuevoDocumento(ctx, format, *base.TamanoLetra, pie)
}
