package actaspdf

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"regexp"
	"strings"
	"sync"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/draw"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
)

//go:embed assets/logo.png
var logoPNG []byte

//go:embed assets/fonts/Roboto-Regular.ttf
var robotoRegular []byte

//go:embed assets/fonts/Roboto-Medium.ttf
var robotoMedium []byte

//go:embed assets/fonts/Roboto-Italic.ttf
var robotoItalic []byte

//go:embed assets/prorroga_logo_mascara.png
var logoProrrogaMascara []byte

//go:embed assets/prorroga_logo_rgb.png
var logoProrrogaRGB []byte

var (
	logoImpresionBytes []byte
	logoImpresionOnce  sync.Once
	logoProrrogaBytes  []byte
	logoProrrogaOnce   sync.Once
)

const (
	pageWidth   = 215.9
	pageHeight  = 279.4
	leftMargin  = 18.0
	rightMargin = 18.0
	bodyWidth   = pageWidth - leftMargin - rightMargin
)

type Documento struct {
	ctx         context.Context
	pdf         *fpdf.Fpdf
	formato     Formato
	fontSize    float64
	lineHeight  float64
	piedepagina []string
	cabecera    string
}

func NuevoDocumento(ctx context.Context, formato Formato, tamanoLetra int, pie []string) (*Documento, error) {
	if tamanoLetra < 1 || tamanoLetra > 50 {
		return nil, fmt.Errorf("tamaño de letra fuera de rango")
	}
	pdf := fpdf.New("P", "mm", "Letter", "")
	if formato.Diseno != nil {
		pdf.AddUTF8FontFromBytes("Roboto", "", robotoRegular)
		pdf.AddUTF8FontFromBytes("Roboto", "B", robotoMedium)
		pdf.AddUTF8FontFromBytes("Roboto", "I", robotoItalic)
		pdf.SetMargins(formato.Diseno.MargenHorizontal, formato.Diseno.MargenSuperior, formato.Diseno.MargenDerecho)
		pdf.SetAutoPageBreak(true, formato.Diseno.MargenInferior)
	} else {
		pdf.AddUTF8FontFromBytes("Go", "", goregular.TTF)
		pdf.AddUTF8FontFromBytes("Go", "B", gobold.TTF)
		pdf.AddUTF8FontFromBytes("Go", "I", goitalic.TTF)
		pdf.AddUTF8FontFromBytes("Go", "BI", gobolditalic.TTF)
		pdf.SetMargins(leftMargin, 43, rightMargin)
		pdf.SetAutoPageBreak(true, 20+float64(len(pie))*3.2)
	}
	pdf.SetTitle(formato.Titulo, true)
	pdf.SetAuthor(Universidad, true)
	pdf.SetSubject(formato.Codigo, true)
	pdf.SetCreator("novedades_mid", true)
	doc := &Documento{
		ctx: ctx, pdf: pdf, formato: formato, fontSize: float64(tamanoLetra),
		lineHeight: float64(tamanoLetra) * 0.46, piedepagina: pie,
	}
	if formato.Diseno != nil {
		doc.lineHeight = formato.Diseno.Interlineado
		doc.cabecera = formato.Titulo
		if formato.Cabecera != "" {
			doc.cabecera = formato.Cabecera
		}
	}
	pdf.SetHeaderFunc(doc.dibujarCabecera)
	pdf.SetFooterFunc(doc.dibujarPie)
	pdf.AddPage()
	if formato.Diseno != nil {
		pdf.SetFont(formato.Diseno.Fuente, "", doc.fontSize)
	} else {
		pdf.SetFont("Go", "", doc.fontSize)
	}
	if err := pdf.Error(); err != nil {
		return nil, err
	}
	return doc, nil
}

func (d *Documento) comprobarContexto() error {
	select {
	case <-d.ctx.Done():
		return d.ctx.Err()
	default:
		return nil
	}
}

func (d *Documento) dibujarCabecera() {
	p := d.pdf
	if diseno := d.formato.Diseno; diseno != nil {
		if diseno.CabeceraTabla != nil {
			d.dibujarCabeceraSuspension()
			return
		}
		if diseno.LogoAncho > 0 {
			options := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: false}
			p.RegisterImageOptionsReader("logo-prorroga", options, bytes.NewReader(logoProrroga()))
			p.ImageOptions("logo-prorroga", (pageWidth-diseno.LogoAncho)/2, diseno.LogoY, diseno.LogoAncho, diseno.LogoAlto, false, options, 0, "")
		}
		p.SetFont(diseno.Fuente, "B", diseno.TituloTamano)
		p.SetXY(diseno.MargenHorizontal, diseno.TituloY)
		p.MultiCell(pageWidth-2*diseno.MargenHorizontal, diseno.TituloPaso, d.cabecera, "", "C", false)
		p.SetY(diseno.CuerpoY)
		return
	}
	p.SetDrawColor(0, 0, 0)
	p.SetLineWidth(0.15)
	x, y := leftMargin, 7.5
	logoW, metaW, codeW, height := 24.0, bodyWidth-24-50, 50.0, 27.0
	p.Rect(x, y, logoW, height, "D")
	p.Rect(x+logoW, y, metaW, 9, "D")
	p.Rect(x+logoW, y+9, metaW, 9, "D")
	p.Rect(x+logoW, y+18, metaW, 9, "D")
	p.Rect(x+logoW+metaW, y, codeW, 9, "D")
	p.Rect(x+logoW+metaW, y+9, codeW, 9, "D")
	p.Rect(x+logoW+metaW, y+18, codeW, 9, "D")
	if logo := logoImpresion(); len(logo) > 0 {
		options := fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}
		p.RegisterImageOptionsReader("logo-actas", options, bytes.NewReader(logo))
		p.ImageOptions("logo-actas", x+3, y+2, logoW-6, height-4, false, options, 0, "")
	}
	p.SetFont("Go", "", 7.3)
	d.headerCell(x+logoW+1, y+1, metaW-2, 7, "Macroproceso: "+d.formato.Macroproceso, "L")
	d.headerCell(x+logoW+1, y+10, metaW-2, 7, "Proceso: "+d.formato.Proceso, "L")
	p.SetFont("Go", "B", 7.3)
	d.headerCell(x+logoW+1, y+19, metaW-2, 7, d.formato.Titulo, "C")
	p.SetFont("Go", "", 7.3)
	d.headerCell(x+logoW+metaW+1, y+1, codeW-2, 7, "Código: "+d.formato.Codigo, "L")
	d.headerCell(x+logoW+metaW+1, y+10, codeW-2, 7, "Versión: "+d.formato.Version, "L")
	d.headerCell(x+logoW+metaW+1, y+19, codeW-2, 7, "Fecha: "+d.formato.FechaAprobacion, "L")
	p.SetY(43)
}

func (d *Documento) headerCell(x, y, width, height float64, text, align string) {
	d.pdf.SetXY(x, y)
	d.pdf.MultiCell(width, height/2, text, "", align, false)
}

func (d *Documento) dibujarPie() {
	p := d.pdf
	if diseno := d.formato.Diseno; diseno != nil {
		if diseno.SinPie {
			return
		}
		p.SetY(diseno.PieY)
		p.SetFont(diseno.Fuente, "", diseno.PieTamano)
		for _, line := range d.piedepagina {
			p.CellFormat(0, diseno.PiePaso, line, "", 1, "C", false, 0, "")
		}
		if !diseno.OcultarFolio {
			p.SetY(-8)
			p.CellFormat(0, 4, fmt.Sprintf("Página %d", p.PageNo()), "", 0, "R", false, 0, "")
		}
		return
	}
	p.SetY(-12 - float64(len(d.piedepagina))*3.2)
	p.SetFont("Go", "", 6.5)
	for _, line := range d.piedepagina {
		p.CellFormat(0, 3.2, line, "", 1, "C", false, 0, "")
	}
	p.SetY(-8)
	p.CellFormat(0, 4, fmt.Sprintf("Página %d", p.PageNo()), "", 0, "R", false, 0, "")
}

func (d *Documento) Titulo(text string) {
	d.pdf.SetFont("Go", "B", d.fontSize*1.1)
	d.pdf.MultiCell(0, d.lineHeight*1.05, plainText(text), "", "C", false)
	d.pdf.Ln(3)
}

func (d *Documento) Seccion(text string) {
	d.pdf.Ln(2)
	d.pdf.SetFont("Go", "B", d.fontSize)
	d.pdf.MultiCell(0, d.lineHeight, plainText(text), "", "C", false)
	d.pdf.Ln(2)
}

func (d *Documento) Parrafo(text string) {
	d.pdf.SetX(leftMargin)
	d.pdf.SetFont("Go", "", d.fontSize)
	writer := d.pdf.HTMLBasicNew()
	writer.Write(d.lineHeight, text)
	d.pdf.Ln(d.lineHeight * 0.65)
}

func (d *Documento) ParrafoSangria(text string) {
	d.pdf.SetLeftMargin(leftMargin + 6)
	d.pdf.SetX(leftMargin + 6)
	d.Parrafo(text)
	d.pdf.SetLeftMargin(leftMargin)
}

func (d *Documento) Espacio(height float64) {
	d.pdf.Ln(height)
}

func (d *Documento) InfoTabla(rows [][2]string) {
	keyWidth := 47.0
	for _, row := range rows {
		d.tableRow([]string{row[0], plainText(row[1])}, []float64{keyWidth, bodyWidth - keyWidth}, true)
	}
	d.pdf.Ln(3)
}

func (d *Documento) Tabla(headers []string, rows [][]string) {
	widths := make([]float64, len(headers))
	for i := range widths {
		widths[i] = bodyWidth / float64(len(headers))
	}
	d.tableRow(headers, widths, true)
	for _, row := range rows {
		d.tableRow(row, widths, false)
	}
	d.pdf.Ln(3)
}

func (d *Documento) tableRow(cells []string, widths []float64, highlightFirst bool) {
	p := d.pdf
	lineHeight := 3.8 * d.fontSize / 10
	if lineHeight < 3.2 {
		lineHeight = 3.2
	}
	maxLines := 1
	lines := make([][]string, len(cells))
	for i, cell := range cells {
		lines[i] = p.SplitText(plainText(cell), widths[i]-3)
		if len(lines[i]) > maxLines {
			maxLines = len(lines[i])
		}
	}
	height := float64(maxLines)*lineHeight + 2
	if p.GetY()+height > pageHeight-24-float64(len(d.piedepagina))*3.2 {
		p.AddPage()
	}
	x, y := leftMargin, p.GetY()
	for i, cellLines := range lines {
		if highlightFirst && i == 0 {
			p.SetFillColor(235, 235, 235)
			p.Rect(x, y, widths[i], height, "FD")
			p.SetFont("Go", "B", d.fontSize*0.82)
		} else {
			p.Rect(x, y, widths[i], height, "D")
			p.SetFont("Go", "", d.fontSize*0.82)
		}
		p.SetXY(x+1.5, y+1)
		p.MultiCell(widths[i]-3, lineHeight, strings.Join(cellLines, "\n"), "", "L", false)
		x += widths[i]
	}
	p.SetXY(leftMargin, y+height)
}

func (d *Documento) Firmas(signatures [][2]string) {
	d.pdf.Ln(6)
	for i := 0; i < len(signatures); i += 2 {
		row := make([]string, 2)
		for col := 0; col < 2; col++ {
			if i+col < len(signatures) {
				row[col] = "_______________________________\n" + signatures[i+col][0] + "\n" + signatures[i+col][1]
			}
		}
		d.tableRow(row, []float64{bodyWidth / 2, bodyWidth / 2}, false)
	}
	d.pdf.Ln(3)
}

func (d *Documento) Revision(elaboro, cargoElaboro, aprobo, cargoAprobo string) {
	d.Tabla([]string{"Acción", "Nombre", "Cargo"}, [][]string{
		{"Proyectó", elaboro, cargoElaboro},
		{"Revisó y Aprobó", aprobo, cargoAprobo},
	})
}

func (d *Documento) Bytes() ([]byte, error) {
	if err := d.comprobarContexto(); err != nil {
		return nil, err
	}
	var output bytes.Buffer
	if err := d.pdf.Output(&output); err != nil {
		return nil, fmt.Errorf("generar PDF: %w", err)
	}
	return output.Bytes(), nil
}

func EscapeTextoUsuario(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "<", "‹")
	value = strings.ReplaceAll(value, ">", "›")
	return value
}

func logoImpresion() []byte {
	logoImpresionOnce.Do(func() {
		source, err := png.Decode(bytes.NewReader(logoPNG))
		if err != nil {
			return
		}
		bounds := source.Bounds()
		width, height := bounds.Dx(), bounds.Dy()
		const maximum = 300
		if width <= maximum && height <= maximum {
			logoImpresionBytes = logoPNG
			return
		}
		if width >= height {
			height = height * maximum / width
			width = maximum
		} else {
			width = width * maximum / height
			height = maximum
		}
		destination := image.NewRGBA(image.Rect(0, 0, width, height))
		draw.CatmullRom.Scale(destination, destination.Bounds(), source, bounds, draw.Over, nil)
		var output bytes.Buffer
		if err := png.Encode(&output, destination); err == nil {
			logoImpresionBytes = output.Bytes()
		}
	})
	return logoImpresionBytes
}

func logoProrroga() []byte {
	logoProrrogaOnce.Do(func() {
		mascara, err := png.Decode(bytes.NewReader(logoProrrogaMascara))
		if err != nil {
			return
		}
		origen, err := png.Decode(bytes.NewReader(logoProrrogaRGB))
		if err != nil {
			return
		}
		bounds := mascara.Bounds()
		logo := image.NewNRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				luminancia, _, _, _ := mascara.At(x, y).RGBA()
				colorOrigen, _, _, _ := origen.At(x, y).RGBA()
				alpha := uint8((luminancia >> 8) * (255 - (colorOrigen >> 8)) / 255)
				logo.SetNRGBA(x, y, color.NRGBA{A: alpha})
			}
		}
		var output bytes.Buffer
		if err := png.Encode(&output, logo); err == nil {
			logoProrrogaBytes = output.Bytes()
		}
	})
	return logoProrrogaBytes
}

var htmlTags = regexp.MustCompile(`(?i)<[^>]+>`)

func plainText(value string) string {
	value = strings.ReplaceAll(value, "<br/>", "\n")
	value = strings.ReplaceAll(value, "<br>", "\n")
	return html.UnescapeString(htmlTags.ReplaceAllString(value, ""))
}
