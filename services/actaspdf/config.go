package actaspdf

type Formato struct {
	Titulo          string
	Cabecera        string
	Codigo          string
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
			},
		},
	},
	"reinicio": {
		Titulo: "ACTA DE REINICIO", Codigo: "GC-PR-014-FR-053", Version: "02",
		FechaAprobacion: "22/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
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
	},
	"terminacion_liquidacion": {
		Titulo: "ACTA DE TERMINACIÓN Y LIQUIDACIÓN BILATERAL", Codigo: "GC-PR-014-FR-057", Version: "02",
		FechaAprobacion: "22/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
	},
}

const (
	Universidad                  = "Universidad Distrital Francisco José de Caldas"
	NITUniversidad               = "899.999.230-7"
	CiudadFirmaDefecto           = "Bogotá D.C."
	AcuerdoEstatuto              = "Acuerdo 003 de 2015"
	ResolucionRectoria           = "Resolución de Rectoría 262 de 2015"
	CircularColombiaCompra       = "Circular No. 001 de 2019"
	LimiteAdicionPorcentaje      = 50
	CierreAcuerdo                = "Por lo anterior las partes acuerdan las siguientes <b>CLÁUSULAS:</b>"
	TextoClausula19Suspension    = "Las partes contratantes podrán suspender la ejecución del contrato, mediante suscripción de un acta en donde conste tal evento, cuando medie alguna de las siguientes causales. 1) por circunstancias de fuerza mayor o caso fortuito, debidamente comprobadas, que imposibiliten su ejecución. 2) por solicitud debidamente sustentada, elevada por una de las partes. El término de la suspensión no será computable para efecto del plazo de ejecución del contrato, ni dará derecho a exigir indemnización, sobre costos o reajustes, ni a reclamar gastos diferentes a los pactados en el contrato."
	ContratanteTablaSuspension   = "Universidad Distrital Francísco José de Caldas"
	TextoConsiderando5Suspension = "Que mediante oficio No. {numero_oficio_supervisor} de fecha {fecha_oficio_supervisor}, el supervisor del contrato {tipo_contrato} No. {numero_contrato} del año {vigencia}, le comunicó a {ordenador_nombre} en calidad de Ordenador del Gasto del citado contrato, la autorización para suspender el mismo, durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}."
	TextoConsiderando6Suspension = "Que por medio del oficio No. {numero_oficio_ordenador} de fecha {fecha_oficio_ordenador}, recibido por la Oficina de Contratación, {ordenador_nombre}, como Ordenador del Gasto, solicitó la elaboración del acta de suspensión del contrato {tipo_contrato} No. {numero_contrato} del año {vigencia}, durante el período comprendido entre el día {fecha_inicio_suspension} y el día {fecha_fin_suspension}."
	TextoClausula2Suspension     = "EL CONTRATISTA una vez se reinicie el contrato, deberá aportar una póliza de garantías donde se amplía el plazo de ejecución."
	TextoClausula3Suspension     = "En virtud de lo dispuesto en el Estatuto de Contratación – {acuerdo} y las normas vigentes, se procederá a la publicación del presente documento en el SECOP II que administra la Agencia Nacional de Contratación Pública – Colombia Compra Eficiente."
	TextoParagrafo19Garantia     = "PARÁGRAFO. En caso de operar la suspensión del contrato, <b>EL CONTRATISTA</b> se compromete a presentar certificado de modificación de la garantía única, ampliando su vigencia por el término que dure la suspensión"
	TextoClausula17Terminacion   = "Terminación. Serán causales de terminación del contrato el común acuerdo de las partes al respecto, la ocurrencia de cualquier circunstancia de fuerza mayor o caso fortuito que impida la ejecución del contrato, así como el cumplimiento del plazo pactado para su ejecución. Adicionalmente, dará lugar a la terminación anticipada del contrato el incumplimiento de sus obligaciones, por parte de EL CONTRATISTA, debidamente comprobado, que impida continuar con su ejecución"
	TextoClausula15Cesion        = "El Contratista no puede ceder parcial ni totalmente sus obligaciones o derechos derivados del presente Contrato, sin la autorización previa y por escrito de <b>LA UNIVERSIDAD</b>"
	TextoClausula16Modificacion  = "El contrato solo podrá ser modificado, adicionado y/o prorrogado de mutuo acuerdo entre las partes, mediante OTROSI, el cual hará parte integral del presente contrato"
	TextoClausula16Prorroga      = "El contrato solo podrá ser modificado, adicionado y/ o prorrogado de mutuo acuerdo entre las partes, mediante OTROSI, el cual hará parte integral del presente contrato"
	TextoConsiderando6Prorroga   = "Que la presente adición no supera el {limite_adicion}% del valor inicialmente pactado, por lo que la solicitud se ajusta a lo consagrado en el inciso 2º del artículo 86 de la Resolución de Rectoría 262 de 2015 (Procedimiento para Adición, Prórroga o Modificación del Contrato), resultando procedente suscribir el presente documento."
	TextoConsiderando9Prorroga   = "Que el acto aquí planteado es jurídicamente viable, de acuerdo con lo establecido en las normas civiles y comerciales pertinentes, y, en especial, en el Estatuto de Contratación de la Universidad Distrital Francisco José de Caldas y demás normas reglamentarias pertinentes y vigentes."
	TextoClausula6Prorroga       = "La presente prórroga y adición requiere para su perfeccionamiento y legalización, la suscripción de la misma por las partes, la actualización y aprobación de la garantía única y la expedición del Registro Presupuestal."
	TextoClausula7Prorroga       = "De conformidad con lo establecido en la {circular}, proferida por Colombia Compra Eficiente, y en atención a lo establecido en al {acuerdo} - Estatuto de Contratación de la Universidad Distrital- la presente Adición y Prórroga se deberá publicar en el portal SECOP II, una vez esté suscrita por las partes, y sea devuelta a la Oficina de Contratación para el archivo correspondiente."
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
