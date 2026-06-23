package certgen

import (
	"bytes"
	"fmt"
	"time"

	"github.com/jung-kurt/gofpdf"
)

type CertData struct {
	StudentName string
	CourseTitle string
	CompletedAt time.Time
	CertID      string
	IssuedAt    time.Time
	Message     string
}

func mm(px float64) float64 { return px * 297.0 / 680.0 }

func pt(px float64) float64 { return px * 0.75 }

func Generate(data CertData) ([]byte, error) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(0, 0, 0)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()

	w, h := 297.0, 210.0

	pdf.SetFillColor(13, 13, 13)
	pdf.Rect(0, 0, w, h, "F")

	cx := w / 2

	// Outer border
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetLineWidth(mm(2))
	pdf.Rect(mm(10), mm(10), mm(660), mm(460), "D")

	// Inner border (translucent)
	pdf.SetAlpha(0.2, "Normal")
	pdf.SetLineWidth(mm(0.8))
	pdf.Rect(mm(18), mm(18), mm(644), mm(444), "D")
	pdf.SetAlpha(1.0, "Normal")

	// Corner ornaments
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetAlpha(0.5, "Normal")
	pdf.SetLineWidth(mm(0.8))
	pdf.Line(mm(10), mm(60), mm(60), mm(10))
	pdf.Line(mm(670), mm(60), mm(620), mm(10))
	pdf.Line(mm(10), mm(420), mm(60), mm(470))
	pdf.Line(mm(670), mm(420), mm(620), mm(470))
	pdf.SetAlpha(0.25, "Normal")
	pdf.SetLineWidth(mm(0.4))
	pdf.Line(mm(10), mm(80), mm(80), mm(10))
	pdf.Line(mm(670), mm(80), mm(600), mm(10))
	pdf.Line(mm(10), mm(400), mm(80), mm(470))
	pdf.Line(mm(670), mm(400), mm(600), mm(470))
	pdf.SetAlpha(1.0, "Normal")

	// Concentric circles
	ccy := mm(52)
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetAlpha(0.3, "Normal")
	pdf.SetLineWidth(mm(1.5))
	pdf.Circle(cx, ccy, mm(28), "D")
	pdf.SetAlpha(0.4, "Normal")
	pdf.SetLineWidth(mm(0.8))
	pdf.Circle(cx, ccy, mm(20), "D")
	pdf.SetAlpha(0.15, "Normal")
	pdf.SetFillColor(191, 255, 0)
	pdf.Circle(cx, ccy, mm(10), "F")
	pdf.SetAlpha(1.0, "Normal")
	pdf.SetFillColor(191, 255, 0)
	pdf.Circle(cx, ccy, mm(4), "F")

	// Initials
	pdf.SetFont("Helvetica", "B", pt(14))
	pdf.SetTextColor(191, 255, 0)
	pdf.SetXY(cx-mm(10), ccy-mm(4))
	pdf.CellFormat(mm(20), mm(8), "PC", "", 0, "C", false, 0, "")

	// Horizontal lines from circles to border
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetAlpha(0.3, "Normal")
	pdf.SetLineWidth(mm(0.5))
	pdf.Line(mm(38), ccy, mm(260), ccy)
	pdf.Line(mm(420), ccy, mm(642), ccy)
	pdf.SetAlpha(1.0, "Normal")

	// "PLATAFORMA DE CURSOS" with letter spacing
	pdf.SetFont("Helvetica", "", pt(11))
	pdf.SetTextColor(191, 255, 0)
	pdf.SetXY(0, mm(108))
	pdf.CellFormat(w, mm(8), "P L A T A F O R M A   D E   C U R S O S", "", 1, "C", false, 0, "")

	// Separator line
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetAlpha(0.5, "Normal")
	pdf.SetLineWidth(mm(0.5))
	pdf.Line(cx-mm(100), mm(120), cx+mm(100), mm(120))
	pdf.SetAlpha(1.0, "Normal")

	// "CERTIFICADO"
	pdf.SetFont("Times", "B", pt(28))
	pdf.SetTextColor(255, 255, 255)
	pdf.SetXY(0, mm(162))
	pdf.CellFormat(w, mm(14), "CERTIFICADO", "", 1, "C", false, 0, "")

	// "DE FINALIZACION" with letter spacing
	pdf.SetFont("Times", "", pt(14))
	pdf.SetTextColor(191, 255, 0)
	pdf.SetXY(0, mm(190))
	pdf.CellFormat(w, mm(8), "D E   F I N A L I Z A C I O N", "", 1, "C", false, 0, "")

	// Diamond separator
	dy := mm(210)
	ds := mm(3.5)
	pdf.SetFillColor(191, 255, 0)
	pdf.Polygon([]gofpdf.PointType{
		{X: cx, Y: dy - ds},
		{X: cx + ds, Y: dy},
		{X: cx, Y: dy + ds},
		{X: cx - ds, Y: dy},
	}, "F")

	// Side bars
	pdf.SetFillColor(191, 255, 0)
	pdf.SetAlpha(0.3, "Normal")
	pdf.Rect(mm(30), mm(190), mm(3), mm(100), "F")
	pdf.Rect(mm(647), mm(190), mm(3), mm(100), "F")
	pdf.SetAlpha(0.5, "Normal")
	pdf.Circle(mm(31.5), mm(188), mm(3), "F")
	pdf.Circle(mm(31.5), mm(292), mm(3), "F")
	pdf.Circle(mm(648.5), mm(188), mm(3), "F")
	pdf.Circle(mm(648.5), mm(292), mm(3), "F")
	pdf.SetAlpha(1.0, "Normal")

	// "Se certifica que"
	pdf.SetFont("Helvetica", "I", pt(12))
	pdf.SetTextColor(204, 204, 204)
	pdf.SetXY(0, mm(240))
	pdf.CellFormat(w, mm(8), "Se certifica que", "", 1, "C", false, 0, "")

	// Student name
	pdf.SetFont("Times", "B", pt(26))
	pdf.SetTextColor(191, 255, 0)
	pdf.SetXY(0, mm(272))
	pdf.CellFormat(w, mm(16), data.StudentName, "", 1, "C", false, 0, "")

	// Separator under name
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetAlpha(0.5, "Normal")
	pdf.SetLineWidth(mm(0.8))
	pdf.Line(cx-mm(80), mm(290), cx+mm(80), mm(290))
	pdf.SetAlpha(1.0, "Normal")

	// "ha completado satisfactoriamente"
	pdf.SetFont("Helvetica", "I", pt(11))
	pdf.SetTextColor(204, 204, 204)
	pdf.SetXY(0, mm(312))
	pdf.CellFormat(w, mm(8), "ha completado satisfactoriamente", "", 1, "C", false, 0, "")

	// Course title
	pdf.SetFont("Times", "B", pt(16))
	pdf.SetTextColor(255, 255, 255)
	pdf.SetXY(0, mm(340))
	pdf.CellFormat(w, mm(12), data.CourseTitle, "", 1, "C", false, 0, "")

	// Bottom separator
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetAlpha(0.3, "Normal")
	pdf.SetLineWidth(mm(0.5))
	pdf.Line(mm(80), mm(368), mm(597), mm(368))
	pdf.SetAlpha(1.0, "Normal")

	// Date
	pdf.SetFont("Helvetica", "", pt(9))
	pdf.SetTextColor(119, 119, 119)
	dateStr := data.CompletedAt.Format("2 Jan 2006")
	pdf.SetXY(mm(80), mm(392))
	pdf.CellFormat(mm(100), mm(7), fmt.Sprintf("FECHA: %s", dateStr), "", 0, "L", false, 0, "")

	// APROBADO circular stamp
	stampCX := cx
	stampCY := mm(400)
	stampR := mm(18)
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetAlpha(0.6, "Normal")
	pdf.SetLineWidth(mm(1.5))
	pdf.Circle(stampCX, stampCY, stampR, "D")
	pdf.SetAlpha(1.0, "Normal")
	pdf.SetFont("Helvetica", "B", pt(7))
	pdf.SetTextColor(191, 255, 0)
	pdf.SetXY(stampCX-mm(15), stampCY-mm(2))
	pdf.CellFormat(mm(30), mm(5), "APROBADO", "", 0, "C", false, 0, "")

	// ID
	pdf.SetFont("Helvetica", "", pt(9))
	pdf.SetTextColor(119, 119, 119)
	pdf.SetXY(mm(530), mm(392))
	pdf.CellFormat(mm(80), mm(7), fmt.Sprintf("ID: %s", data.CertID), "", 0, "R", false, 0, "")

	// Signature line
	pdf.SetDrawColor(191, 255, 0)
	pdf.SetAlpha(0.5, "Normal")
	pdf.SetLineWidth(mm(0.8))
	sigX1 := mm(240)
	sigX2 := mm(440)
	sigY := mm(430)
	pdf.Line(sigX1, sigY, sigX2, sigY)
	pdf.SetAlpha(1.0, "Normal")
	pdf.SetFont("Helvetica", "", pt(8))
	pdf.SetTextColor(170, 170, 170)
	pdf.SetXY(sigX1, sigY+mm(4))
	pdf.CellFormat(mm(200), mm(6), "Dr. Juan Perez — Director Academico", "", 0, "C", false, 0, "")

	// Footer
	pdf.SetFont("Helvetica", "", pt(7))
	pdf.SetTextColor(119, 119, 119)
	pdf.SetAlpha(0.5, "Normal")
	pdf.SetXY(0, mm(450))
	pdf.CellFormat(w, mm(5), fmt.Sprintf("Emitido el %s por Learn OS Platform", data.IssuedAt.Format("2 January 2006")), "", 1, "C", false, 0, "")
	pdf.SetAlpha(1.0, "Normal")

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("get pdf bytes: %w", err)
	}
	return buf.Bytes(), nil
}
