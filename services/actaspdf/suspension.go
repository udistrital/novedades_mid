package actaspdf

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/udistrital/novedades_mid/models"
)

type GeneradorSuspension struct{}

func tituloPalabrasSuspension(valor string) string {
	palabras := strings.Fields(strings.ToLower(valor))
	for i, palabra := range palabras {
		runas := []rune(palabra)
		runas[0] = unicode.ToUpper(runas[0])
		palabras[i] = string(runas)
	}
	return strings.ReplaceAll(strings.Join(palabras, " "), " Y Uno Pesos", " Y Un Pesos")
}

func (GeneradorSuspension) Generar(ctx context.Context, datos interface{}) ([]byte, error) {
	d, ok := datos.(*models.SuspensionActa)
	if !ok {
		return nil, fmt.Errorf("payload de suspensión inválido")
	}
	if d.TamanoLetra == nil {
		return nil, fmt.Errorf("tamaño de letra no configurado")
	}
	c := ContextoComun(&d.ActaBase)
	c["fecha_inicio_suspension"] = FechaLetras(d.FechaInicioSuspension)
	c["fecha_fin_suspension"] = FechaLetras(d.FechaFinSuspension)
	c["fecha_reinicio"] = FechaLetras(d.FechaReinicio)
	c["motivo"] = EscapeTextoUsuario(OVacio(d.Motivo))
	c["fecha_solicitud"] = FechaLetras(d.FechaSolicitud)
	c["numero_oficio_supervisor"] = EscapeTextoUsuario(OVacio(d.NumeroOficioSupervisor))
	c["fecha_oficio_supervisor"] = FechaLetras(d.FechaOficioSupervisor)
	c["numero_oficio_ordenador"] = EscapeTextoUsuario(OVacio(d.NumeroOficioOrdenador))
	c["fecha_oficio_ordenador"] = FechaLetras(d.FechaOficioOrdenador)
	c["ciudad_firma"] = EscapeTextoUsuario(OVacio(d.CiudadFirma))
	c["texto_clausula_19"] = TextoClausula19Suspension
	c["valor"] = strings.ReplaceAll(c["valor"], ".", ",")
	c["valor_letras"] = tituloPalabrasSuspension(c["valor_letras"])
	formato := Formatos[string(models.TipoActaSuspension)]
	doc, err := NuevoDocumento(ctx, formato, *d.TamanoLetra, nil)
	if err != nil {
		return nil, err
	}
	doc.tablaSuspension([]filaSuspension{
		{"CONTRATO", c["tipo_contrato"], false},
		{"No. CONTRATO", T("{numero_contrato} suscrito el {fecha_suscripcion}", c), false},
		{"CONTRATANTE", ContratanteTablaSuspension, false},
		{"CONTRATISTA", T("{contratista_nombre}, mayor de edad, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} Expedida en {contratista_ciudad}", c), false},
		{"OBJETO", c["objeto_contrato"], false},
		{"VALOR", T("{valor_letras} MONEDA CORRIENTE (${valor} M/CTE)", c), false},
		{"CDP", c["cdp_numero"], true},
		{"CRP", c["rp_numero"], true},
		{"FECHA DE INICIO", c["fecha_inicio"], false},
		{"PERIODO SUSPENSIÓN", T("Del día {fecha_inicio_suspension} al {fecha_fin_suspension}", c), false},
		{"FECHA DE REINICIO", c["fecha_reinicio"], false},
	})
	doc.parrafoReferencia(T("Entre los suscritos, de una parte, {ordenador_nombre}, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} de {ordenador_ciudad} quien actúa en calidad de {ordenador_rol} y ordenador del gasto, de otra, {contratista_nombre} mayor de edad, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} de {contratista_ciudad}, en su calidad de contratista, hemos acordado SUSPENDER el Contrato {tipo_contrato} No. {numero_contrato} del año {vigencia} durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}, previas las siguientes consideraciones:", c), 0, doc.lineHeight)
	considerandosIniciales := []string{
		"Que entre la {universidad} y {contratista_nombre}, se suscribió el Contrato {tipo_contrato} No. {numero_contrato} del año {vigencia}, cuyo objeto es “{objeto_contrato}.”",
		"Que el plazo de ejecución del contrato se estableció por {plazo} contados a partir de la suscripción de la correspondiente Acta de inicio, lo cual tuvo lugar el día {fecha_inicio}.",
		"Que la cláusula 19- Suspensión del Contrato {tipo_contrato} No. {numero_contrato} del año {vigencia}, establece que <i>“{texto_clausula_19}”.</i>",
		"Que, mediante escrito de fecha {fecha_solicitud}, el Contratista {contratista_nombre}, solicita a {supervisor_nombre}, quien cumple la función de supervisor, la autorización para realizar la Suspensión del Contrato {tipo_contrato} No. {numero_contrato} de {vigencia} durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}.",
	}
	for i, considerando := range considerandosIniciales {
		doc.parrafoReferencia(T(considerando, c), i+1, doc.lineHeight)
	}
	doc.pdf.AddPage()
	doc.pdf.SetY(formato.Diseno.MargenSuperior)
	doc.parrafoReferencia("<b>MOTIVO DE LA SUSPENSIÓN:</b>", -1, 0)
	doc.parrafoReferencia(c["motivo"], -1, doc.lineHeight)
	considerandosFinales := []string{
		TextoConsiderando5Suspension,
		TextoConsiderando6Suspension,
	}
	for i, considerando := range considerandosFinales {
		doc.parrafoReferencia(T(considerando, c), i+5, doc.lineHeight)
	}
	doc.parrafoReferencia("Por lo anterior las partes acuerdan las siguientes <b>CLÁUSULAS:</b>", 0, doc.lineHeight)
	clausulas := []string{
		"<b>CLÁUSULA PRIMERA: SUSPENDER</b> el Contrato {tipo_contrato} No. {numero_contrato} del año {vigencia}, durante el periodo comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}.",
		"<b>CLAUSULA SEGUNDA: GARANTÍAS Y MECANISMO DE COBERTURA DE RIESGO -</b> " + TextoClausula2Suspension,
		"<b>CLÁUSULA TERCERA: PUBLICACIÓN. -</b> " + TextoClausula3Suspension,
	}
	for _, clausula := range clausulas {
		doc.parrafoReferencia(T(clausula, c), 0, doc.lineHeight)
	}
	if d.NuevaClausula != nil && strings.TrimSpace(*d.NuevaClausula) != "" {
		doc.parrafoReferencia("<b>CLÁUSULA CUARTA:</b> "+EscapeTextoUsuario(*d.NuevaClausula), 0, doc.lineHeight)
	}
	doc.parrafoReferencia(T("En constancia de lo consignado en el presente documento, se firma en la ciudad de {ciudad_firma}, el día {fecha_expedicion_acta}.", c), 0, 0)
	doc.firmasSuspension(c["ordenador_nombre"], c["supervisor_nombre"], c["contratista_nombre"])
	doc.revisionSuspension(c["elaboro"], c["jefe_juridica_nombre"])
	return doc.Bytes()
}
