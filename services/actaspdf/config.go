package actaspdf

type Formato struct {
	Titulo          string
	Codigo          string
	Version         string
	FechaAprobacion string
	Macroproceso    string
	Proceso         string
}

var Formatos = map[string]Formato{
	"suspension": {
		Titulo: "ACTA DE SUSPENSIÓN", Codigo: "GC-PR-014-FR-054", Version: "02",
		FechaAprobacion: "22/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
	},
	"reinicio": {
		Titulo: "ACTA DE REINICIO", Codigo: "GC-PR-014-FR-053", Version: "02",
		FechaAprobacion: "22/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
	},
	"adicion_prorroga": {
		Titulo: "MODIFICACIÓN: ADICIÓN Y PRÓRROGA", Codigo: "GC-PR-014", Version: "02",
		FechaAprobacion: "22/09/2025", Macroproceso: "Gestión de Recursos", Proceso: "Gestión de Contratación",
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
	Universidad                 = "Universidad Distrital Francisco José de Caldas"
	NITUniversidad              = "899.999.230-7"
	CiudadFirmaDefecto          = "Bogotá D.C."
	AcuerdoEstatuto             = "Acuerdo 003 de 2015"
	ResolucionRectoria          = "Resolución de Rectoría 262 de 2015"
	CircularColombiaCompra      = "Circular No. 001 de 2019"
	LimiteAdicionPorcentaje     = 50
	CierreAcuerdo               = "Por lo anterior las partes acuerdan las siguientes <b>CLÁUSULAS:</b>"
	TextoClausula19Suspension   = "Las partes contratantes podrán suspender la ejecución del contrato, mediante suscripción de un acta en donde conste tal evento, cuando medie alguna de las siguientes causales. 1) por circunstancias de fuerza mayor o caso fortuito, debidamente comprobadas, que imposibiliten su ejecución. 2) por solicitud debidamente sustentada, elevada por una de las partes. El término de la suspensión no será computable para efecto del plazo de ejecución del contrato, ni dará derecho a exigir indemnización, sobre costos o reajustes, ni a reclamar gastos diferentes a los pactados en el contrato."
	TextoParagrafo19Garantia    = "PARÁGRAFO. En caso de operar la suspensión del contrato, <b>EL CONTRATISTA</b> se compromete a presentar certificado de modificación de la garantía única, ampliando su vigencia por el término que dure la suspensión"
	TextoClausula17Terminacion  = "Terminación. Serán causales de terminación del contrato el común acuerdo de las partes al respecto, la ocurrencia de cualquier circunstancia de fuerza mayor o caso fortuito que impida la ejecución del contrato, así como el cumplimiento del plazo pactado para su ejecución. Adicionalmente, dará lugar a la terminación anticipada del contrato el incumplimiento de sus obligaciones, por parte de EL CONTRATISTA, debidamente comprobado, que impida continuar con su ejecución"
	TextoClausula15Cesion       = "El Contratista no puede ceder parcial ni totalmente sus obligaciones o derechos derivados del presente Contrato, sin la autorización previa y por escrito de <b>LA UNIVERSIDAD</b>"
	TextoClausula16Modificacion = "El contrato solo podrá ser modificado, adicionado y/o prorrogado de mutuo acuerdo entre las partes, mediante OTROSI, el cual hará parte integral del presente contrato"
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
