package actaspdf

import (
	"context"
	"fmt"

	"github.com/udistrital/novedades_mid/models"
)

type GeneradorTerminacionLiquidacion struct{}

func (GeneradorTerminacionLiquidacion) Generar(ctx context.Context, datos interface{}) ([]byte, error) {
	d, ok := datos.(*models.TerminacionLiquidacionActa)
	if !ok {
		return nil, fmt.Errorf("payload de terminación y liquidación inválido")
	}
	doc, err := DocumentoPara(ctx, models.TipoActaTerminacionLiquidacion, &d.ActaBase, nil)
	if err != nil {
		return nil, err
	}
	c := ContextoComun(&d.ActaBase)
	c["fecha_terminacion_anticipada"] = FechaLetras(d.FechaTerminacionAnticipada)
	c["valor_desembolsado"] = Moneda(d.ValorDesembolsado)
	c["valor_desembolsado_letras"] = MonedaLetras(d.ValorDesembolsado)
	c["saldo_contratista"] = Moneda(d.SaldoContratista)
	c["saldo_contratista_letras"] = MonedaLetras(d.SaldoContratista)
	c["saldo_universidad"] = Moneda(*d.SaldoUniversidad)
	c["saldo_universidad_letras"] = MonedaLetras(*d.SaldoUniversidad)
	c["fecha_certificacion"] = FechaLetras(d.FechaCertificacion)
	c["numero_oficio_supervisor"] = EscapeTextoUsuario(d.NumeroOficioSupervisor)
	c["fecha_oficio_supervisor"] = FechaLetras(d.FechaOficioSupervisor)
	c["numero_oficio_ordenador"] = EscapeTextoUsuario(d.NumeroOficioOrdenador)
	c["fecha_oficio_ordenador"] = FechaLetras(d.FechaOficioOrdenador)
	c["fecha_efectos_legales"] = FechaLetras(d.FechaEfectosLegales)
	c["texto_clausula_17"] = TextoClausula17Terminacion

	doc.Titulo("ACTA DE TERMINACIÓN Y LIQUIDACIÓN BILATERAL")
	doc.InfoTabla([][2]string{
		{"CONTRATO", c["tipo_contrato"]},
		{"CONTRATO No.", T("{numero_contrato}, suscrito el {fecha_suscripcion}", c)},
		{"CONTRATANTE", Universidad},
		{"CONTRATISTA", T("{contratista_nombre}, identificado(a) con {contratista_tipo_doc} No. {contratista_documento} expedida en {contratista_ciudad}", c)},
		{"SUPERVISOR", T("{supervisor_nombre}, identificado(a) con {supervisor_tipo_doc} No. {supervisor_documento} expedida en {supervisor_ciudad}", c)},
		{"PLAZO", c["plazo"]},
		{"VALOR", T("{valor_letras} MONEDA CORRIENTE (${valor} M/CTE)", c)},
		{"CDP", c["cdp_numero"]}, {"CRP", c["rp_numero"]}, {"FECHA DE INICIO", c["fecha_inicio"]},
	})
	doc.Parrafo(T("Entre los suscritos a saber, <b>{ordenador_nombre}</b>, mayor de edad, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} de {ordenador_ciudad} quien actúa en calidad de {ordenador_rol} según {ordenador_resolucion} y ordenador del gasto, y por la otra <b>{contratista_nombre}</b>, mayor de edad, e identificado(a) con {contratista_tipo_doc} No. {contratista_documento} de {contratista_ciudad} quien actúa en calidad de contratista, hemos convenido en <b>TERMINAR ANTICIPADAMENTE Y POR MUTUO ACUERDO</b> y en consecuencia, <b>LIQUIDAR BILATERALMENTE</b> el {tipo_contrato} No. {numero_contrato} del año {vigencia} suscrito el día {fecha_suscripcion}, previas las siguientes <b>CONSIDERACIONES:</b>", c))
	considerations := []string{
		"El día {fecha_suscripcion}, LA UNIVERSIDAD y EL CONTRATISTA suscribieron el {tipo_contrato} No. {numero_contrato} de {vigencia}, cuyo objeto es \"{objeto_contrato}\".",
		"Que el plazo de ejecución del contrato se estableció por {plazo} contados a partir de la suscripción de la correspondiente Acta de inicio, lo cual tuvo lugar el día {fecha_inicio}.",
		"Que se pactó como valor del contrato la suma de {valor_letras} MONEDA CORRIENTE (${valor} M/Cte.).",
		"Que la cláusula 17 del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece que <b>\"{texto_clausula_17}\"</b>.",
		"Que el contratista mediante oficio de fecha {fecha_oficio_supervisor}, solicita la Terminación Anticipada y Liquidación Bilateral del {tipo_contrato} No. {numero_contrato} de {vigencia} al supervisor a partir del día {fecha_terminacion_anticipada}.",
		"Que según certificación de fecha {fecha_certificacion}, expedida por el Líder de la Unidad de Presupuesto, el {tipo_contrato} No. {numero_contrato} de {vigencia} presenta un saldo a la fecha de {saldo_contratista_letras} MONEDA CORRIENTE (${saldo_contratista} M/CTE).",
		"Que mediante oficio No. {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor} el supervisor del {tipo_contrato} No. {numero_contrato} de {vigencia}, le comunicó a {ordenador_nombre} en calidad de Ordenador del Gasto, la autorización para la terminación anticipada del mismo, a partir del {fecha_terminacion_anticipada}.",
		"Que por medio del oficio No. {numero_oficio_ordenador} de fecha {fecha_oficio_ordenador}, recibido por la Oficina de Contratación, {ordenador_nombre} como Ordenador del Gasto, solicitó la elaboración del acta de terminación anticipada y liquidación bilateral del {tipo_contrato} No. {numero_contrato} de {vigencia} a partir del {fecha_terminacion_anticipada}.",
	}
	if d.AdicionPrevia != nil {
		a := d.AdicionPrevia
		c["fecha_prorroga"] = FechaLetras(a.Fecha)
		c["valor_adicion_letras"] = MonedaLetras(a.ValorAdicion)
		c["valor_adicion"] = Moneda(a.ValorAdicion)
		c["plazo_prorroga_letras"] = PlazoLetras(a.ProrrogaMeses, a.ProrrogaDias)
		considerations = append(considerations, "Que el día {fecha_prorroga} se realizó la modificación en adición y prórroga al {tipo_contrato} No. {numero_contrato} de {vigencia}, en su orden por la suma de {valor_adicion_letras} MONEDA CORRIENTE (${valor_adicion} M/CTE), y prórroga en tiempo por {plazo_prorroga_letras}.")
	}
	doc.Considerandos(considerations, c)
	doc.Seccion(CierreAcuerdo)
	doc.Parrafo(T("<b>CLÁUSULA PRIMERA: TERMINAR DE MANERA ANTICIPADA Y LIQUIDAR BILATERALMENTE</b> el contrato No. {numero_contrato} de {vigencia}, a partir del {fecha_terminacion_anticipada}, de la siguiente manera:", c))
	doc.Tabla([]string{"Concepto", "Valor"}, [][]string{
		{"Valor del contrato", "$" + c["valor"]},
		{"Valor desembolsado", "$" + c["valor_desembolsado"]},
		{"Saldo a favor del contratista", "$" + c["saldo_contratista"]},
		{"Saldo a favor de la Universidad", "$" + c["saldo_universidad"]},
	})
	clauses := AgregarNuevaClausula([]Clausula{
		{Cuerpo: "Teniendo en cuenta que el Contratista ejecutó los servicios hasta el día {fecha_terminacion_anticipada}, queda un saldo pendiente a su favor, por la suma de {saldo_contratista_letras} <b>M/CTE (${saldo_contratista} M/CTE)</b>, en atención a que es un valor no ejecutado en el contrato."},
		{Encabezado: "ORDENAR", Cuerpo: "liberar el saldo a favor de la <b>UNIVERSIDAD DISTRITAL FRANCISCO JOSÉ DE CALDAS</b> por valor de {saldo_universidad_letras} <b>M/CTE (${saldo_universidad} M/CTE)</b>, en atención a que es un valor no ejecutado en el contrato."},
		{Cuerpo: "Las partes manifiestan que aceptan la Terminación Anticipada y Liquidación Bilateral del {tipo_contrato} No. {numero_contrato} del día {fecha_suscripcion}, con efectos legales a partir del \"{fecha_efectos_legales}\" y se liberan mutuamente de cualquier otra obligación que pueda derivarse del mismo, declarándose a paz y salvo por todo concepto una vez se compruebe el pago de la cláusula segunda de la presente Acta."},
		{Encabezado: "PUBLICACIÓN.", Cuerpo: "En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y las normas vigentes, se procederá a la publicación del presente documento en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."},
	}, d.NuevaClausula)
	doc.Clausulas(clauses, c, 1)
	doc.Parrafo(T("En constancia de lo consignado, se firma en "+CiudadFirmaDefecto+", el día {fecha_expedicion_acta}.", c))
	doc.Firmas([][2]string{{c["ordenador_nombre"], "Ordenador del Gasto"}, {c["supervisor_nombre"], "Supervisor"}, {c["contratista_nombre"], "Contratista"}})
	doc.AgregarRevision(&d.ActaBase, c)
	return doc.Bytes()
}
