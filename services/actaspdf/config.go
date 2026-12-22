package actaspdf

type Formato struct {
	Titulo          string
	Cabecera        string
	Codigo          string
	CodigoCabecera  string
	Version         string
	FechaAprobacion string
	Macroproceso    string
	Proceso         string
	Diseno          *DisenoPDF
}

// DisenoPDF permite reproducir un formato oficial sin cambiar las demás actas.
type DisenoPDF struct {
	MargenHorizontal    float64
	MargenDerecho       float64
	MargenSuperior      float64
	MargenInferior      float64
	Interlineado        float64
	SangriaConsiderando float64
	NumeralX            float64
	BaseTexto           float64
	TituloY             float64
	TituloTamano        float64
	TituloPaso          float64
	CuerpoY             float64
	PieY                float64
	PieTamano           float64
	PiePaso             float64
	LogoY               float64
	LogoAncho           float64
	LogoAlto            float64
	Fuente              string
	OcultarFolio        bool
	SinPie              bool
	CabeceraTabla       *CabeceraTablaPDF
}

type CabeceraTablaPDF struct {
	X, Y, Borde                               float64
	Anchos                                    [4]float64
	Alturas                                   [3]float64
	EscudoX, EscudoY, EscudoAncho, EscudoAlto float64
	MarcaX, MarcaY, MarcaAncho, MarcaAlto     float64
	MarcaImagen                               []byte
}

var Formatos = map[string]Formato{
	"suspension": {
		Titulo: "ACTA DE SUSPENSIÓN", Codigo: "GC-PR-014-FR-054", Version: "02",
		FechaAprobacion: "22/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
		Diseno: &DisenoPDF{
			MargenHorizontal: 17.64, MargenDerecho: 16.58, MargenSuperior: 38.70, MargenInferior: 20,
			Interlineado: 4.13, SangriaConsiderando: 3.76, BaseTexto: 3.35,
			Fuente: "Roboto", SinPie: true,
			CabeceraTabla: &CabeceraTablaPDF{
				X: 14.11, Y: 10.58, Borde: 0.35,
				Anchos:  [4]float64{20.81, 89.61, 49.04, 27.87},
				Alturas: [3]float64{5.49, 6.90, 9.55},
				EscudoX: 17.11, EscudoY: 11.64, EscudoAncho: 15.17, EscudoAlto: 15.23,
				MarcaX: 175.15, MarcaY: 11.64, MarcaAncho: 22.93, MarcaAlto: 6.13,
				MarcaImagen: logoSIGUD,
			},
		},
	},
	"reinicio": {
		Titulo: "ACTA DE REINICIO", Codigo: "GC-PR-014-FR-053", Version: "02",
		FechaAprobacion: "22/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
		Diseno: &DisenoPDF{
			MargenHorizontal: 26.46, MargenDerecho: 25.40, MargenSuperior: 38.70, MargenInferior: 12,
			Interlineado: 4.13, SangriaConsiderando: 3.76, NumeralX: 26.58, BaseTexto: 3.35,
			Fuente: "Roboto", SinPie: true,
			CabeceraTabla: &CabeceraTablaPDF{
				X: 14.11, Y: 10.58, Borde: 0.35,
				Anchos:  [4]float64{20.81, 89.61, 49.04, 27.87},
				Alturas: [3]float64{5.49, 6.90, 9.55},
				EscudoX: 17.11, EscudoY: 11.64, EscudoAncho: 15.17, EscudoAlto: 15.23,
				MarcaX: 175.15, MarcaY: 11.64, MarcaAncho: 22.93, MarcaAlto: 6.13,
				MarcaImagen: logoSIGUDCesion,
			},
		},
	},
	"adicion_prorroga": {
		Titulo: "MODIFICACIÓN: ADICIÓN Y PRÓRROGA", Codigo: "GC-PR-014", Version: "02",
		FechaAprobacion: "22/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
		Diseno: &DisenoPDF{
			MargenHorizontal: 26.46, MargenDerecho: 26.46, MargenSuperior: 44.10, MargenInferior: 25.0,
			Interlineado: 4.13, SangriaConsiderando: 3.88, BaseTexto: 3.35,
			TituloY: 28.89, TituloTamano: 9, TituloPaso: 3.72,
			CuerpoY: 44.10, PieY: 254.77, PieTamano: 6, PiePaso: 3.89,
			LogoY: 0.706, LogoAncho: 26.46, LogoAlto: 26.57,
			Fuente: "Roboto", OcultarFolio: true,
		},
	},
	"cesion": {
		Titulo: "ACTA DE CESIÓN", Codigo: "GC-PR-014-FR-052", Version: "02",
		FechaAprobacion: "29/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
		Diseno: &DisenoPDF{
			MargenHorizontal: 26.46, MargenDerecho: 25.40, MargenSuperior: 38.70, MargenInferior: 12,
			Interlineado: 4.13, SangriaConsiderando: 7.29, BaseTexto: 3.35,
			Fuente: "Roboto", SinPie: true,
			CabeceraTabla: &CabeceraTablaPDF{
				X: 14.11, Y: 10.58, Borde: 0.35,
				Anchos:  [4]float64{20.81, 89.61, 49.04, 27.87},
				Alturas: [3]float64{5.49, 6.90, 9.55},
				EscudoX: 17.11, EscudoY: 11.64, EscudoAncho: 15.17, EscudoAlto: 15.23,
				MarcaX: 175.15, MarcaY: 11.64, MarcaAncho: 22.93, MarcaAlto: 6.13,
				MarcaImagen: logoSIGUDCesion,
			},
		},
	},
	"terminacion_liquidacion": {
		Titulo: "ACTA DE TERMINACIÓN Y LIQUIDACIÓN BILATERAL", Codigo: "GC-PR-014-FR-057", Version: "02",
		CodigoCabecera: "GC-PR-014- FR-057", FechaAprobacion: "2025/09/22", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
		Diseno: &DisenoPDF{
			MargenHorizontal: 26.46, MargenDerecho: 25.40, MargenSuperior: 42.93, MargenInferior: 12,
			Interlineado: 4.13, SangriaConsiderando: 7.29, BaseTexto: 3.35,
			Fuente: "Roboto", SinPie: true,
			CabeceraTabla: &CabeceraTablaPDF{
				X: 14.11, Y: 10.58, Borde: 0.35,
				Anchos:  [4]float64{20.81, 89.61, 49.04, 27.87},
				Alturas: [3]float64{5.49, 6.90, 9.55},
				EscudoX: 17.11, EscudoY: 11.64, EscudoAncho: 15.17, EscudoAlto: 15.23,
				MarcaX: 175.15, MarcaY: 11.64, MarcaAncho: 22.93, MarcaAlto: 6.13,
				MarcaImagen: logoSIGUDCesion,
			},
		},
	},
}

const (
	Universidad                   = "Universidad Distrital Francisco José de Caldas"
	NITUniversidad                = "899.999.230-7"
	CiudadFirmaDefecto            = "Bogotá D.C."
	AcuerdoEstatuto               = "Acuerdo 003 de 2015"
	ResolucionRectoria            = "Resolución de Rectoría 262 de 2015"
	CircularColombiaCompra        = "Circular No. 001 de 2019"
	LimiteAdicionPorcentaje       = 50
	CierreAcuerdo                 = "Por lo anterior las partes acuerdan las siguientes <b>CLÁUSULAS:</b>"
	TextoClausula19Suspension     = "Las partes contratantes podrán suspender la ejecución del contrato, mediante suscripción de un acta en donde conste tal evento, cuando medie alguna de las siguientes causales. 1) por circunstancias de fuerza mayor o caso fortuito, debidamente comprobadas, que imposibiliten su ejecución. 2) por solicitud debidamente sustentada, elevada por una de las partes. El término de la suspensión no será computable para efecto del plazo de ejecución del contrato, ni dará derecho a exigir indemnización, sobre costos o reajustes, ni a reclamar gastos diferentes a los pactados en el contrato."
	ContratanteTablaSuspension    = "Universidad Distrital Francísco José de Caldas"
	TextoConsiderando5Suspension  = "Que mediante oficio No. {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor}, el supervisor del contrato {tipo_contrato} No. {numero_contrato} del año {vigencia}, le comunicó a {ordenador_nombre} en calidad de Ordenador del Gasto del citado contrato, la autorización para suspender el mismo, durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}."
	TextoConsiderando6Suspension  = "Que por medio del oficio No. {numero_oficio_ordenador} de fecha {fecha_oficio_ordenador}, recibido por la Oficina de Contratación, {ordenador_nombre}, como Ordenador del Gasto, solicitó la elaboración del acta de suspensión del contrato {tipo_contrato} No. {numero_contrato} del año {vigencia}, durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}."
	TextoClausula2Suspension      = "EL CONTRATISTA una vez se reinicie el contrato, deberá aportar una póliza de garantías donde se amplía el plazo de ejecución."
	TextoClausula3Suspension      = "En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y las normas vigentes, se procederá a la publicación del presente documento en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."
	TextoParagrafo19Garantia      = "PARÁGRAFO. En caso de operar la suspensión del contrato, <b>EL CONTRATISTA</b> se compromete a presentar certificado de modificación de la garantía única, ampliando su vigencia por el término que dure la suspensión"
	TextoComparecenciaReinicio    = "Entre los suscritos, a saber, {supervisor_nombre} , identificado con {supervisor_tipo_doc} No. {supervisor_documento} de {supervisor_ciudad} , en su calidad de {supervisor_rol} , y {contratista_nombre} , identificado con {contratista_tipo_doc} No. {contratista_documento} de {contratista_ciudad} , en su calidad de contratista, se ha determinado <b>REINICIAR</b> el Contrato de {tipo_contrato} No. {numero_contrato} del año {vigencia}, previas las siguientes consideraciones:"
	TextoConsiderando1Reinicio    = "Que entre la {universidad} y {contratista_nombre}, se suscribió el CPS No. {numero_contrato} del año {vigencia} , cuyo objeto es “ {objeto_contrato}”."
	TextoConsiderando2Reinicio    = "Que mediante acta de fecha {fecha_acta_suspension} , se suspendió el Contrato No. {numero_contrato} del año {vigencia} , durante el periodo comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension} del año {vigencia}."
	TextoConsiderando3Reinicio    = "Que de conformidad con el parágrafo de la cláusula 19- Suspensión. del CPS No. {numero_contrato} del año {vigencia}, la cual establece que: “PARÁGRAFO. En caso de operar la suspensión del contrato, <b>EL CONTRATISTA</b> se compromete a presentar certificado de modificación de la garantía única, ampliando su vigencia por el término que dure la suspensión”, se hace necesario que el contratista amplíe las garantías requeridas con la suscripción del contrato por el término de duración de la suspensión."
	TextoAcuerdoReinicio          = "<b>Por lo anterior las partes acuerdan las siguientes CLÁUSULAS:</b>"
	TextoClausula1Reinicio        = "<b>CLÁUSULA PRIMERA: REINICIAR.</b> El Contrato No. {numero_contrato} del año {vigencia} suscrito con {contratista_nombre}, a partir del día {fecha_reinicio}."
	TextoClausula2Reinicio        = "<b>CLÁUSULA SEGUNDA: GARANTÍA. EL CONTRATISTA</b> se compromete a modificar la Póliza de Cumplimiento expedida en virtud del Contrato {tipo_contrato} No. {numero_contrato} del año {vigencia}, de conformidad con la suscripción del presente documento."
	TextoClausula3Reinicio        = "<b>CLÁUSULA TERCERA: PUBLICACIÓN.</b> En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y en concordancia con la normatividad vigente, por medio de la cual se reglamenta el uso del SECOP II en la Universidad, se procederá a la publicación del presente documento de reinicio en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."
	TextoClausula17Terminacion    = "Terminación. Serán causales de terminación del contrato el común acuerdo de las partes al respecto, la ocurrencia de cualquier circunstancia de fuerza mayor o caso fortuito que impida la ejecución del contrato, así como el cumplimiento del plazo pactado para su ejecución. Adicionalmente, dará lugar a la terminación anticipada del contrato el incumplimiento de sus obligaciones, por parte de EL CONTRATISTA, debidamente comprobado, que impida continuar con su ejecución"
	TextoComparecenciaTerminacion = "Entre los suscritos a saber, {ordenador_nombre}, mayor de edad, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} de {ordenador_ciudad} quien actúa en calidad de {ordenador_rol} según {ordenador_resolucion} y ordenador del gasto, y por la otra {contratista_nombre}, mayor de edad, e identificado(a) con {contratista_tipo_doc} No. {contratista_documento} de {contratista_ciudad} quíén actúa en calidad de contratista, hemos convenido en <b>TERMINAR ANTICIPADAMENTE Y POR MUTUO ACUERDO</b> y en consecuencia, <b>LIQUIDAR BILATERALMENTE</b> el {tipo_contrato} No. {numero_contrato} del año {vigencia} Suscrito el día {fecha_suscripcion}, previas las siguientes <b>CONSIDERACIONES:</b>"
	TextoConsiderando1Terminacion = "El día {fecha_suscripcion}, LA UNIVERSIDAD y EL CONTRATISTA suscribieron el {tipo_contrato} No. {numero_contrato} de {vigencia}, cuyo objeto es: \"{objeto_contrato}\"."
	TextoConsiderando2Terminacion = "Que el plazo de ejecución del contrato se estableció por {plazo} contados a partir de la suscripción de la correspondiente Acta de inicio, lo cual tuvo lugar el día {fecha_inicio}."
	TextoConsiderando3Terminacion = "Que se pactó como valor del citado contrato, la suma de {valor_letras} MODENA CORRIENTE (${valor} M/Cte.)."
	TextoConsiderando4Terminacion = "Que la cláusula 17 del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece que <i>\"{texto_clausula_17}”.</i>"
	TextoConsiderando5Terminacion = "Que el contratista mediante oficio de fecha {fecha_oficio_supervisor}, solicita la Terminación Anticipada y Liquidación Bilateral del {tipo_contrato} No. {numero_contrato} de {vigencia} al supervisor a partir del día {fecha_terminacion_anticipada}."
	TextoConsiderando6Terminacion = "Que según certificación de fecha {fecha_certificacion}, expedida por el Líder de la Unidad de Presupuesto, el {tipo_contrato} No. {numero_contrato} de {vigencia} presenta un saldo a la fecha de {saldo_contratista_letras} MONEDA CORRIENTE (${saldo_contratista} M/CTE)."
	TextoConsiderando7Terminacion = "Que por mediante oficio No. {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor} el supervisor del {tipo_contrato} No. {numero_contrato} de {vigencia}, le comunicó a {ordenador_nombre} en calidad de Ordenador el Gasto, la autorización para la terminación anticipada del mismo, a partir del {fecha_terminacion_oficio}."
	TextoConsiderando8Terminacion = "Que por medio del oficio No. {numero_oficio_ordenador} de fecha {fecha_oficio_ordenador}, recibido por la Oficina de Contratación, {ordenador_nombre} como Ordenador del Gasto, solicitó la elaboración del acta de terminación anticipada y liquidación bilateral del {tipo_contrato} No. {numero_contrato} de {vigencia} a partir del {fecha_terminacion_anticipada}."
	TextoClausula1Terminacion     = "<b>CLÁUSULA PRIMERA: TERMINAR DE MANERA ANTICIPADA Y LIQUIDAR BILATERALMENTE el contrato No. {numero_contrato} de {vigencia},</b> a partir del {fecha_terminacion_anticipada} de la siguiente manera:"
	TextoClausula2Terminacion     = "<b>CLÁUSULA SEGUNDA :</b> Teniendo en cuenta que el Contratista ejecutó los servicios hasta el día {fecha_terminacion_anticipada}, queda un saldo pendiente a su favor, por la suma de <b>{saldo_contratista_letras} M/CTE (${saldo_contratista}</b> M/CTE), en atención a que es un valor no ejecutado en el contrato."
	TextoClausula3Terminacion     = "<b>CLÁUSULA TERCERA: ORDENAR</b> liberar el saldo a favor de la UNIVERSIDAD DISTRITAL FRANCISCO JOSÉ DE CALDAS por valor de <b>{saldo_universidad_letras} M/CTE (${saldo_universidad}</b> M/CTE), en atención a que es un valor no ejecutado en el contrato."
	TextoClausula4Terminacion     = "<b>CLÁUSULA CUARTA :</b> Las partes manifiestan que aceptan la Terminación Anticipada y liquidación Bilateral del {tipo_contrato} No. {numero_contrato} del día {fecha_suscripcion}, con efectos legales a partir del \"{fecha_efectos_legales} y se liberan mutuamente de cualquier otra obligación que pueda derivarse del mismo, declarándose a paz y salvo por todo concepto una vez se compruebe el pago de la cláusula segunda de la presente Acta."
	TextoClausula5Terminacion     = "<b>CLAUSULA QUINTA: PUBLICACIÓN.</b> - En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y las normas vigentes, se procederá a la publicación del presente documento en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."
	TextoClausula15Cesion         = "El Contratista no puede ceder parcial ni totalmente sus obligaciones o derechos derivados del presente Contrato, sin la autorización previa y por escrito de <b>LA UNIVERSIDAD</b>"
	ResolucionRectoriaCesion      = "Resolución de Rectoría Nro. 262-2025"
	TextoComparecenciaCesion      = "Entre los suscritos a saber, {ordenador_nombre}, mayor de edad, identificado(a) con {ordenador_tipo_doc} No. {ordenador_documento} de {ordenador_ciudad}, quien actúa en calidad de {ordenador_rol} según {ordenador_resolucion} debidamente autorizado para contratar según Acuerdo Nro. 03 de 2015 ( Estatuto de Contratación de la Universidad Distrital Francisco José de Caldas), {resolucion_rectoria_cesion} , y, de otra {contratista_nombre}, mayor de edad, e identificado(a) con {contratista_tipo_doc} No. {contratista_documento} de {contratista_ciudad} quien actúa en calidad de <b>CONTRATISTA CEDENTE</b>, y {cesionario_nombre} con {cesionario_tipo_doc} No. {cesionario_documento}, como <b>CONTRATISTA CESIONARIO</b> , acordamos suscribir la presente “acta de cesión de contrato”, previas las siguientes consideraciones:"
	TextoConsiderando1Cesion      = "Que entre la {universidad} y el señor {contratista_nombre}, se suscribió el {tipo_contrato} No. {numero_contrato} de {vigencia}, cuyo objeto es “{objeto_contrato}”"
	TextoConsiderando2Cesion      = "Que la cláusula 3 del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece como valor del contrato <i>“(...) El valor del presente Contrato corresponde a la suma de <b>{valor_letras} MONEDA CORRIENTE (${valor} M/CTE)</b> incluido IVA, así como todos los impuestos y retenciones legalmente (...)“.</i>"
	TextoConsiderando3Cesion      = "Que la cláusula 6 del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece como plazo del contrato <i>“El plazo de ejecución del Contrato es <b>{plazo}</b>, contados a partir del cumplimiento de los requisitos de ejecución“, esto es, según el acta de inicio el {fecha_inicio}.</i>"
	TextoConsiderando4Cesion      = "Que la cláusula 15 del {tipo_contrato} No. {numero_contrato} de {vigencia}, establece que <i>“{texto_clausula_15}\"</i>"
	TextoConsiderando5Cesion      = "Que, mediante escrito de fecha {fecha_solicitud}, el(la) Contratista {contratista_nombre} (cedente), solicita a {supervisor_nombre} quien cumple la función de supervisor, la autorización para realizar la Cesión del {tipo_contrato} a partir del día {fecha_cesion}."
	TextoConsiderando6Cesion      = "Que mediante oficio {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor}, el supervisor del {tipo_contrato} No. {numero_contrato} de {vigencia}, le comunicó al señor(a) {ordenador_nombre} en calidad de Ordenador del Gasto del citado contrato, la autorización para ceder el mismo, a partir del día {fecha_cesion} a {cesionario_nombre} quien cumple con las calidades y competencias para desarrollar el objeto del Contrato."
	TextoConsiderando7Cesion      = "Que por medio del oficio {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor}, recibido por la Oficina de Contratación, {ordenador_nombre}, como Ordenador del Gasto, solicitó la elaboración del acta de cesión del {tipo_contrato} No. {numero_contrato} de {vigencia} a partir del día {fecha_cesion}, a nombre de {cesionario_nombre}(CESIONARIO) , y aportó un estado financiero expedido por la Unidad de Presupuesto, en donde informa lo siguiente.:"
	TextoFinanciero1Cesion        = "Por los servicios prestados por el señor(a) {contratista_nombre} (CONTRATISTA CEDENTE), hasta el día {fecha_terminacion_cedente}, se reconoció un valor total de {valor_desembolsado_letras} MONEDA CORRIENTE (${valor_desembolsado} M/CTE), y ejecuto del contrato un plazo de {plazo_cedente_letras}."
	TextoFinanciero2Cesion        = "Existe un valor pendiente por cancelar al señor(a) {contratista_nombre}<b>(CEDENTE)</b>, por valor de {valor_a_favor_letras} MONEDA CORRIENTE (${valor_a_favor} M/CTE), correspondiente al plazo ejecutado de {dias_pago_cedente_letras}."
	TextoFinanciero3Cesion        = "La suma a ceder al señor(a) {cesionario_nombre} <b>(CESIONARIO)</b> es de {valor_cesionario_letras} MONEDA CORRIENTE (${valor_cesionario} M/CTE), por un plazo de {plazo_cesionario}."
	TextoClausula1Cesion          = "<b>CLÁUSULA PRIMERA: EL CEDENTE</b> {contratista_nombre} cede el {tipo_contrato} No. {numero_contrato}, suscrito el día {fecha_suscripcion}, a nombre de {cesionario_nombre} <b>(CESIONARIO)</b> , en todas las obligaciones, términos y condiciones pactadas en el contrato, con efectos legales a partir del día {fecha_cesion}."
	TextoClausula2Cesion          = "<b>CLAUSULA SEGUNDA:</b> El valor a ceder del contrato corresponde a la suma de {valor_cesionario_letras} MONEDA CORRIENTE (${valor_cesionario} M/CTE). ."
	TextoClausula3Cesion          = "<b>CLAUSULA TERCERA: EL CESIONARIO</b> acepta todos los derechos y obligaciones que se desprenden del {tipo_contrato} No. {numero_contrato} de {vigencia} a partir de la fecha {fecha_cesion} por un plazo de {plazo_cesionario}."
	TextoClausula4Cesion          = "<b>CLAUSULA CUARTA: GARANTÍA. EL CESIONARIO</b> se compromete a modificar la Póliza de Cumplimiento con sus amparos, expedida en virtud del {tipo_contrato} No. {numero_contrato} de {vigencia}o a expedir una nueva de conformidad con la suscripción del presente documento."
	TextoClausula5Cesion          = "<b>CLAUSULA QUINTA: PUBLICACIÓN.</b> - En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y las normas vigentes, se procederá a la publicación del presente documento de cesión en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."
	TextoClausula16Modificacion   = "El contrato solo podrá ser modificado, adicionado y/o prorrogado de mutuo acuerdo entre las partes, mediante OTROSI, el cual hará parte integral del presente contrato"
	TextoClausula16Prorroga       = "El contrato solo podrá ser modificado, adicionado y/ o prorrogado de mutuo acuerdo entre las partes, mediante OTROSI, el cual hará parte integral del presente contrato"
	TextoConsiderando6Prorroga    = "Que la presente adición no supera el {limite_adicion}% del valor inicialmente pactado, por lo que la solicitud se ajusta a lo consagrado en el inciso 2º del artículo 86 de la Resolución de Rectoría 262 de 2015 (Procedimiento para Adición, Prórroga o Modificación del Contrato), resultando procedente suscribir el presente documento."
	TextoConsiderando9Prorroga    = "Que el acto aquí planteado es jurídicamente viable, de acuerdo con lo establecido en las normas civiles y comerciales pertinentes, y, en especial, en el Estatuto de Contratación de la Universidad Distrital Francisco José de Caldas y demás normas reglamentarias pertinentes y vigentes."
	TextoClausula6Prorroga        = "La presente prórroga y adición requiere para su perfeccionamiento y legalización, la suscripción de la misma por las partes, la actualización y aprobación de la garantía única y la expedición del Registro Presupuestal."
	TextoClausula7Prorroga        = "De conformidad con lo establecido en la {circular}, proferida por Colombia Compra Eficiente, y en atención a lo establecido en al {acuerdo} - Estatuto de Contratación de la Universidad Distrital- la presente Adición y Prórroga se deberá publicar en el portal SECOP II, una vez esté suscrita por las partes, y sea devuelta a la Oficina de Contratación para el archivo correspondiente."
)

var ordinales = []string{
	"PRIMERA", "SEGUNDA", "TERCERA", "CUARTA", "QUINTA", "SEXTA", "SÉPTIMA",
	"OCTAVA", "NOVENA", "DÉCIMA", "UNDÉCIMA", "DUODÉCIMA",
}

var PieOficinaContratacion = []string{
	"UNIVERSIDAD DISTRITAL FRANCISCO JOSÉ DE CALDAS",
	"OFICINA DE CONTRATACIÓN",
	"CARRERA 7 No. 40B-53, Piso 9",
	"Teléfono 33393300, Ext. 1911 y 1912",
	"Bogotá D.C.",
}
