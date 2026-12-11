package actaspdf

import (
	"context"
	"fmt"

	"github.com/udistrital/novedades_mid/models"
)

type GeneradorSuspension struct{}

func (GeneradorSuspension) Generar(ctx context.Context, datos interface{}) ([]byte, error) {
	d, ok := datos.(*models.SuspensionActa)
	if !ok {
		return nil, fmt.Errorf("payload de suspensión inválido")
	}
	doc, err := DocumentoPara(ctx, models.TipoActaSuspension, &d.ActaBase, nil)
	if err != nil {
		return nil, err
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

	doc.Titulo("ACTA DE SUSPENSIÓN")
	doc.InfoTabla([][2]string{
		{"CONTRATO", T("{tipo_contrato}", c)},
		{"No. CONTRATO", T("{numero_contrato}, suscrito el {fecha_suscripcion}", c)},
		{"CONTRATANTE", Universidad},
		{"CONTRATISTA", T("{contratista_nombre}, mayor de edad, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} expedida en {contratista_ciudad}", c)},
		{"OBJETO", T("{objeto_contrato}", c)},
		{"VALOR", T("{valor_letras} MONEDA CORRIENTE (${valor} M/CTE)", c)},
		{"CDP", T("{cdp_numero}", c)},
		{"CRP", T("{rp_numero}", c)},
		{"FECHA DE INICIO", T("{fecha_inicio}", c)},
		{"PERIODO SUSPENSIÓN", T("Del día {fecha_inicio_suspension} al {fecha_fin_suspension}", c)},
		{"FECHA DE REINICIO", T("{fecha_reinicio}", c)},
	})
	doc.Parrafo(T("Entre los suscritos, de una parte, <b>{ordenador_nombre}</b>, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} de {ordenador_ciudad} quien actúa en calidad de {ordenador_rol} y ordenador del gasto, de otra, <b>{contratista_nombre}</b>, mayor de edad, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} de {contratista_ciudad}, en su calidad de contratista, hemos acordado <b>SUSPENDER</b> el {tipo_contrato} No. {numero_contrato} del año {vigencia} durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}, previas las siguientes consideraciones:", c))

	doc.Considerandos([]string{
		"Que entre la {universidad} y {contratista_nombre}, se suscribió el {tipo_contrato} No. {numero_contrato} del año {vigencia}, cuyo objeto es \"{objeto_contrato}\".",
		"Que el plazo de ejecución del contrato se estableció por {plazo} contados a partir de la suscripción de la correspondiente Acta de inicio, lo cual tuvo lugar el día {fecha_inicio}.",
		"Que la cláusula 19 - Suspensión del {tipo_contrato} No. {numero_contrato} del año {vigencia}, establece que <i>\"{texto_clausula_19}\"</i>.",
		"Que, mediante escrito de fecha {fecha_solicitud}, el Contratista {contratista_nombre}, solicita a {supervisor_nombre}, quien cumple la función de supervisor, la autorización para realizar la Suspensión del {tipo_contrato} No. {numero_contrato} de {vigencia} durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}.<br/><br/><b>MOTIVO DE LA SUSPENSIÓN:</b> {motivo}",
		"Que mediante oficio No. {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor}, el supervisor del {tipo_contrato} No. {numero_contrato} del año {vigencia}, le comunicó a {ordenador_nombre} en calidad de Ordenador del Gasto la autorización para suspender el mismo durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}.",
		"Que por medio del oficio No. {numero_oficio_ordenador} de fecha {fecha_oficio_ordenador}, recibido por la Oficina de Contratación, {ordenador_nombre}, como Ordenador del Gasto, solicitó la elaboración del acta de suspensión del {tipo_contrato} No. {numero_contrato} del año {vigencia}.",
	}, c)

	doc.Seccion(CierreAcuerdo)
	clauses := AgregarNuevaClausula([]Clausula{
		{Encabezado: "SUSPENDER", Cuerpo: "el {tipo_contrato} No. {numero_contrato} del año {vigencia}, durante el periodo comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}."},
		{Encabezado: "GARANTÍAS Y MECANISMO DE COBERTURA DE RIESGO -", Cuerpo: "EL CONTRATISTA una vez se reinicie el contrato, deberá aportar una póliza de garantías donde se amplía el plazo de ejecución."},
		{Encabezado: "PUBLICACIÓN. -", Cuerpo: "En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y las normas vigentes, se procederá a la publicación del presente documento en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."},
	}, d.NuevaClausula)
	doc.Clausulas(clauses, c, 0)
	doc.Parrafo(T("En constancia de lo consignado en el presente documento, se firma en la ciudad de {ciudad_firma}, el día {fecha_expedicion_acta}.", c))
	doc.Firmas([][2]string{
		{c["ordenador_nombre"], "Ordenador del Gasto"},
		{c["supervisor_nombre"], "Supervisor"},
		{c["contratista_nombre"], "Contratista"},
	})
	doc.AgregarRevision(&d.ActaBase, c)
	return doc.Bytes()
}
