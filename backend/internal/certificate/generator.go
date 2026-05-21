package certificate

import (
	"bytes"
	"fmt"
	"time"

	"github.com/jung-kurt/gofpdf"
)

func GenerateCertificatePDF(recipientName, courseTitle, certCode string, startDate, endDate time.Time) (*bytes.Buffer, error) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.AddPage()

	// 1. Draw elegant border
	width, height := pdf.GetPageSize()
	pdf.SetLineWidth(1.0)
	pdf.SetDrawColor(180, 140, 60) // Gold line border
	pdf.Rect(6, 6, width-12, height-12, "D")

	pdf.SetLineWidth(0.3)
	pdf.Rect(8, 8, width-16, height-16, "D")

	// 2. Decorative Corner elements
	// Draw elegant small squares inside corners
	pdf.SetFillColor(180, 140, 60)
	pdf.Rect(8, 8, 4, 4, "F")
	pdf.Rect(width-12, 8, 4, 4, "F")
	pdf.Rect(8, height-12, 4, 4, "F")
	pdf.Rect(width-12, height-12, 4, 4, "F")

	// 3. Institution Logo Text
	pdf.SetTextColor(63, 43, 99) // Indigo/Purple
	pdf.SetFont("Times", "B", 24)
	pdf.CellFormat(0, 20, "S T T A R", "0", 1, "C", false, 0, "")
	pdf.SetFont("Times", "I", 10)
	pdf.CellFormat(0, 4, "Saamarthya Teachers Training Academy of Research", "0", 1, "C", false, 0, "")
	pdf.Ln(10)

	// 4. Main Certificate Header
	pdf.SetTextColor(180, 140, 60) // Gold
	pdf.SetFont("Times", "B", 26)
	pdf.CellFormat(0, 15, "CERTIFICATE OF EXCELLENCE", "0", 1, "C", false, 0, "")
	pdf.Ln(5)

	// 5. Presentation Text
	pdf.SetTextColor(60, 60, 60) // Charcoal
	pdf.SetFont("Times", "", 12)
	pdf.CellFormat(0, 8, "This is proudly presented to", "0", 1, "C", false, 0, "")
	pdf.Ln(4)

	// 6. Recipient Name
	pdf.SetTextColor(63, 43, 99) // Indigo
	pdf.SetFont("Times", "B", 22)
	pdf.CellFormat(0, 10, recipientName, "0", 1, "C", false, 0, "")
	pdf.Ln(6)

	// 7. Course details
	pdf.SetTextColor(60, 60, 60)
	pdf.SetFont("Times", "", 11)
	pdf.CellFormat(0, 6, "for successfully completing the professional certification module", "0", 1, "C", false, 0, "")
	pdf.Ln(2)

	pdf.SetTextColor(20, 20, 20)
	pdf.SetFont("Times", "B", 14)
	pdf.CellFormat(0, 10, fmt.Sprintf("\" %s \"", courseTitle), "0", 1, "C", false, 0, "")
	pdf.Ln(4)

	// Dates
	dateStr := fmt.Sprintf("conducted from %s to %s", startDate.Format("January 2, 2006"), endDate.Format("January 2, 2006"))
	pdf.SetTextColor(60, 60, 60)
	pdf.SetFont("Times", "I", 11)
	pdf.CellFormat(0, 6, dateStr, "0", 1, "C", false, 0, "")
	pdf.Ln(20)

	// 8. Signatures Line Row
	pdf.SetLineWidth(0.4)
	pdf.SetDrawColor(120, 120, 120)
	
	// Left stub - Director STTAR
	pdf.Line(40, height-50, 100, height-50)
	// Right stub - Program Coordinator
	pdf.Line(width-100, height-50, width-40, height-50)

	pdf.SetFont("Times", "", 10)
	pdf.SetTextColor(80, 80, 80)
	pdf.SetY(height - 48)
	
	// Left text
	pdf.SetX(40)
	pdf.CellFormat(60, 5, "DIRECTOR, STTAR", "0", 0, "C", false, 0, "")
	
	// Right text
	pdf.SetX(width - 100)
	pdf.CellFormat(60, 5, "PROGRAM COORDINATOR", "0", 1, "C", false, 0, "")

	// 9. Code and Validation Stamp at Bottom Center
	pdf.SetY(height - 25)
	pdf.SetTextColor(120, 120, 120)
	pdf.SetFont("Courier", "", 9)
	pdf.CellFormat(0, 5, fmt.Sprintf("Certificate ID: %s", certCode), "0", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, fmt.Sprintf("Issued on: %s", time.Now().Format("2006-01-02")), "0", 1, "C", false, 0, "")

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}

	return &buf, nil
}
