package actaspdf

import (
	"context"
	"fmt"

	"github.com/udistrital/novedades_mid/models"
)

type GeneradorCesion struct{}

func (GeneradorCesion) Generar(ctx context.Context, datos interface{}) ([]byte, error) {
	d, ok := datos.(*models.CesionActa)
	if !ok {
		return nil, fmt.Errorf("payload de cesión inválido")
	}
	doc, err := DocumentoPara(ctx, models.TipoActaCesion, &d.ActaBase, nil)
	if err != nil {
		return nil, err
	}
	c := ContextoComun(&d.ActaBase)
	agregarPersona(c, "cesionario", &d.Cesionario)
	c["fecha_cesion"] = FechaLetras(d.FechaCesion)
	c["fecha_terminacion_cedente"] = FechaLetras(d.FechaTerminacionCedente)
	c["valor_desembolsado"] = Moneda(d.ValorDesembolsado)
	c["valor_desembolsado_letras"] = MonedaLetras(d.ValorDesembolsado)
	c["valor_a_favor"] = Moneda(d.ValorAFavor)
	c["valor_a_favor_letras"] = MonedaLetras(d.ValorAFavor)
	c["valor_cesionario"] = Moneda(d.ValorCesionario)
	c["valor_cesionario_letras"] = MonedaLetras(d.ValorCesionario)
	c["plazo_cedente_letras"] = EscapeTextoUsuario(d.PlazoCedente)
	c["dias_pago_cedente_letras"] = EscapeTextoUsuario(d.DiasPagoCedente)
	c["plazo_cesionario"] = EscapeTextoUsuario(d.PlazoCesionario)
	c["plazo_cesionario_letras"] = EscapeTextoUsuario(d.PlazoCesionario)
	c["numero_oficio_supervisor"] = EscapeTextoUsuario(d.NumeroOficioSupervisor)
	c["fecha_oficio_supervisor"] = FechaLetras(d.FechaOficioSupervisor)
	c["numero_solicitud"] = EscapeTextoUsuario(OVacio(d.NumeroSolicitud))
	c["fecha_solicitud"] = FechaLetras(d.FechaSolicitud)
	c["texto_clausula_15"] = TextoClausula15Cesion

	doc.Titulo("ACTA DE CESIÓN")
	doc.InfoTabla([][2]string{
		{"CONTRATO", c["tipo_contrato"]},
		{"No. CONTRATO", T("{numero_contrato}, suscrito el {fecha_suscripcion}", c)},
		{"PLAZO", c["plazo"]},
		{"FECHA DE SUSCRIPCIÓN", c["fecha_suscripcion"]},
		{"FECHA DE INICIO", c["fecha_inicio"]},
		{"ORDENADOR DEL GASTO", T("{ordenador_nombre}, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} expedida en {ordenador_ciudad}", c)},
		{"SUPERVISOR", T("{supervisor_nombre}, identificado(a) con {supervisor_tipo_doc} No. {supervisor_documento} expedida en {supervisor_ciudad}", c)},
		{"CDP", c["cdp_numero"]}, {"CRP", c["rp_numero"]},
		{"CEDENTE", T("{contratista_nombre}, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} expedida en {contratista_ciudad}", c)},
		{"CESIONARIO", T("{cesionario_nombre}, identificado(a) con {cesionario_tipo_doc} No. {cesionario_documento} expedida en {cesionario_ciudad}", c)},
	})
	doc.Parrafo(T("Entre los suscritos a saber, <b>{ordenador_nombre}</b>, mayor de edad, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} de {ordenador_ciudad}, quien actúa en calidad de {ordenador_rol} según {ordenador_resolucion}, debidamente autorizado para contratar según Acuerdo Nro. 03 de 2015 (Estatuto de Contratación de la Universidad Distrital Francisco José de Caldas), {resolucion_rectoria}, y, de otra <b>{contratista_nombre}</b>, mayor de edad, e identificado(a) con {contratista_tipo_doc} No. {contratista_documento} de {contratista_ciudad} quien actúa en calidad de <b>CONTRATISTA CEDENTE</b>, y <b>{cesionario_nombre}</b> con {cesionario_tipo_doc} No. {cesionario_documento}, como <b>CONTRATISTA CESIONARIO</b>, acordamos suscribir la presente \"acta de cesión de contrato\", previas las siguientes consideraciones:", c))
	considerations := []string{
		"Que entre la {universidad} y {contratista_nombre}, se suscribió el {tipo_contrato} No. {numero_contrato} de {vigencia}, cuyo objeto es \"{objeto_contrato}\".",
		"Que la cláusula 3 del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece como valor del contrato \"(...) El valor del presente Contrato corresponde a la suma de {valor_letras} MONEDA CORRIENTE (${valor} M/CTE) incluido IVA, así como todos los impuestos y retenciones legalmente (...)\".",
		"Que la cláusula 6 del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece como plazo del contrato \"El plazo de ejecución del Contrato es {plazo}, contados a partir del cumplimiento de los requisitos de ejecución\", esto es, según el acta de inicio el {fecha_inicio}.",
		"Que la cláusula 15 del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece que \"{texto_clausula_15}\".",
	}
	if d.SuspensionPrevia != nil {
		c["fecha_acta_suspension_previa"] = FechaLetras(d.SuspensionPrevia.FechaActa)
		c["fecha_inicio_suspension"] = FechaLetras(d.SuspensionPrevia.FechaInicioSuspension)
		c["fecha_fin_suspension"] = FechaLetras(d.SuspensionPrevia.FechaFinSuspension)
		considerations = append(considerations, "Que, mediante acta con fecha de suscripción del {fecha_acta_suspension_previa}, se suspendió el {tipo_contrato} No. {numero_contrato} de {vigencia} durante el periodo comprendido entre el {fecha_inicio_suspension} y el día {fecha_fin_suspension}.")
	}
	if d.ReinicioPrevio != nil {
		c["fecha_acta_reinicio_previo"] = FechaLetras(d.ReinicioPrevio.FechaActa)
		considerations = append(considerations, "Que, mediante acta con fecha de suscripción del {fecha_acta_reinicio_previo}, se reinició el {tipo_contrato} No. {numero_contrato} de {vigencia}.")
	}
	if d.AdicionPrevia != nil {
		a := d.AdicionPrevia
		c["fecha_prorroga"] = FechaLetras(a.Fecha)
		c["valor_adicion"] = Moneda(a.ValorAdicion)
		c["valor_adicion_letras"] = MonedaLetras(a.ValorAdicion)
		c["plazo_prorroga_letras"] = PlazoLetras(a.ProrrogaMeses, a.ProrrogaDias)
		c["fecha_oficio_adicion"] = FechaLetrasPtr(a.FechaOficio)
		c["numero_solicitud_adicion"] = EscapeTextoUsuario(OVacio(a.NumeroSolicitud))
		c["fecha_solicitud_adicion"] = FechaLetrasPtr(a.FechaSolicitud)
		considerations = append(considerations, "Que el día {fecha_prorroga}, se realizó la modificación en adición y prórroga, al {tipo_contrato} No. {numero_contrato} de {vigencia}, en su orden por la suma de {valor_adicion_letras} MONEDA CORRIENTE (${valor_adicion} M/CTE), y prórroga en tiempo por {plazo_prorroga_letras}, en atención a la solicitud recibida por correo electrónico, de fecha {fecha_oficio_adicion}, por medio de la cual, el {ordenador_rol}, solicitó la citada modificación; cuya justificación se encuentra descrita en la solicitud de necesidad No. {numero_solicitud_adicion} del {fecha_solicitud_adicion}, con respaldo del CDP {cdp_numero} de {cdp_vigencia}.")
	}
	considerations = append(considerations,
		"Que, mediante escrito de fecha {fecha_solicitud}, el(la) Contratista {contratista_nombre} (cedente), solicita a {supervisor_nombre} quien cumple la función de supervisor, la autorización para realizar la Cesión del {tipo_contrato} a partir del día {fecha_cesion}.",
		"Que mediante oficio {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor}, el supervisor del {tipo_contrato} No. {numero_contrato} de {vigencia}, le comunicó al señor(a) {ordenador_nombre} en calidad de Ordenador del Gasto del citado contrato, la autorización para ceder el mismo, a partir del día {fecha_cesion} a {cesionario_nombre} quien cumple con las calidades y competencias para desarrollar el objeto del Contrato.",
		"Que por medio del oficio {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor}, recibido por la Oficina de Contratación, {ordenador_nombre}, como Ordenador del Gasto, solicitó la elaboración del acta de cesión del {tipo_contrato} No. {numero_contrato} de {vigencia} a partir del día {fecha_cesion}, a nombre de {cesionario_nombre} (CESIONARIO), y aportó un estado financiero expedido por la Unidad de Presupuesto, en donde informa lo siguiente:",
	)
	if d.NuevoConsiderando != nil {
		considerations = append(considerations, EscapeTextoUsuario(*d.NuevoConsiderando))
	}
	doc.Considerandos(considerations, c)
	doc.ParrafoSangria(T("– Por los servicios prestados por {contratista_nombre} hasta el día {fecha_terminacion_cedente}, se reconoció un valor total de {valor_desembolsado_letras} MONEDA CORRIENTE (${valor_desembolsado} M/CTE), y ejecutó un plazo de {plazo_cedente_letras}.", c))
	doc.ParrafoSangria(T("– Existe un valor pendiente por cancelar al CEDENTE por {valor_a_favor_letras} MONEDA CORRIENTE (${valor_a_favor} M/CTE), correspondiente al plazo ejecutado de {dias_pago_cedente_letras}.", c))
	doc.ParrafoSangria(T("– La suma a ceder a {cesionario_nombre} es de {valor_cesionario_letras} MONEDA CORRIENTE (${valor_cesionario} M/CTE), por un plazo de {plazo_cesionario_letras}.", c))
	doc.Seccion(CierreAcuerdo)
	clauses := AgregarNuevaClausula([]Clausula{
		{Encabezado: "EL CEDENTE.", Cuerpo: "{contratista_nombre} cede el {tipo_contrato} No. {numero_contrato}, suscrito el día {fecha_suscripcion}, a nombre de {cesionario_nombre} <b>(CESIONARIO)</b>, en todas las obligaciones, términos y condiciones pactadas en el contrato, con efectos legales a partir del día {fecha_cesion}."},
		{Cuerpo: "El valor a ceder del contrato corresponde a la suma de {valor_cesionario_letras} MONEDA CORRIENTE (${valor_cesionario} M/CTE)."},
		{Encabezado: "EL CESIONARIO", Cuerpo: "acepta todos los derechos y obligaciones que se desprenden del {tipo_contrato} No. {numero_contrato} de {vigencia} a partir de la fecha {fecha_cesion} por un plazo de {plazo_cesionario}."},
		{Encabezado: "GARANTÍA.", Cuerpo: "<b>EL CESIONARIO</b> se compromete a modificar la Póliza de Cumplimiento con sus amparos, expedida en virtud del {tipo_contrato} No. {numero_contrato} de {vigencia} o a expedir una nueva de conformidad con la suscripción del presente documento."},
		{Encabezado: "PUBLICACIÓN.", Cuerpo: "En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y las normas vigentes, se procederá a la publicación del presente documento de cesión en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."},
	}, d.NuevaClausula)
	doc.Clausulas(clauses, c, 0)
	doc.Parrafo(T("En constancia de lo consignado, se firma en "+CiudadFirmaDefecto+", el día {fecha_expedicion_acta}.", c))
	doc.Firmas([][2]string{{c["ordenador_nombre"], "Ordenador del Gasto"}, {c["supervisor_nombre"], "Supervisor"}, {c["contratista_nombre"], "Cedente"}, {c["cesionario_nombre"], "Cesionario"}})
	doc.AgregarRevision(&d.ActaBase, c)
	return doc.Bytes()
}
