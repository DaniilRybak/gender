package export

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
)

// Report represents a single prediction/report row that can be exported.
type Report struct {
	ID         string
	Name       string
	Gender     string
	Confidence float64
	Time       time.Time
	// Evidence contains URLs to images or other artefacts that justify the prediction.
	Evidence []string
}

var csvWrite = func(w *csv.Writer, record []string) error {
	return w.Write(record)
}

// csvFlush isolates flush+error check to allow tests to simulate flush errors.
var csvFlush = func(w *csv.Writer) error {
	w.Flush()
	return w.Error()
}

// ExportCSV writes reports as CSV to provided writer. The format has header:
// id,name,gender,confidence,time
func ExportCSV(w io.Writer, reports []Report) error {
	cw := csv.NewWriter(w)
	defer cw.Flush()

	header := []string{"id", "name", "gender", "confidence", "time", "evidence"}
	if err := csvWrite(cw, header); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	if err := csvFlush(cw); err != nil {
		return fmt.Errorf("flush header: %w", err)
	}

	for _, r := range reports {
		row := []string{
			r.ID,
			r.Name,
			r.Gender,
			fmt.Sprintf("%.4f", r.Confidence),
			r.Time.Format(time.RFC3339),
			strings.Join(r.Evidence, ";"),
		}
		if err := csvWrite(cw, row); err != nil {
			return fmt.Errorf("write row: %w", err)
		}

		if err := csvFlush(cw); err != nil {
			return fmt.Errorf("flush row: %w", err)
		}
	}

	if err := csvFlush(cw); err != nil {
		return fmt.Errorf("flush: %w", err)
	}
	return nil
}

type Fetcher func(ref string) (io.ReadCloser, error)

func ExportPDF(w io.Writer, reports []Report) error {
	return ExportPDFEmbed(w, reports, false, 0, nil)
}

func ExportPDFEmbed(w io.Writer, reports []Report, embedImages bool, maxPerReport int, fetcher Fetcher) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("Reports", false)
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(40, 10, "Reports")
	pdf.Ln(12)

	// Table header
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(30, 7, "ID", "1", 0, "L", false, 0, "")
	pdf.CellFormat(50, 7, "Name", "1", 0, "L", false, 0, "")
	pdf.CellFormat(30, 7, "Gender", "1", 0, "L", false, 0, "")
	pdf.CellFormat(30, 7, "Confidence", "1", 0, "R", false, 0, "")
	pdf.CellFormat(40, 7, "Time", "1", 0, "L", false, 0, "")
	pdf.CellFormat(60, 7, "Evidence", "1", 0, "L", false, 0, "")
	pdf.Ln(-1)

	pdf.SetFont("Arial", "", 9)

	fetchAndRegister := func(ref string, idx int) (string, error) {
		var rc io.ReadCloser
		var err error
		if fetcher != nil {
			rc, err = fetcher(ref)
		} else {
			rc, err = os.Open(ref)
		}
		if err != nil {
			return "", err
		}
		defer rc.Close()

		buf := &bytes.Buffer{}
		_, err = io.Copy(buf, rc)
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("img_%d_%d", time.Now().UnixNano(), idx)
		reader := bytes.NewReader(buf.Bytes())

		_, format, err := image.DecodeConfig(bytes.NewReader(buf.Bytes()))
		imgType := "JPG"
		if err == nil {
			if format == "png" {
				imgType = "PNG"
			} else if format == "jpeg" {
				imgType = "JPG"
			}
		}
		_ = pdf.RegisterImageOptionsReader(name, gofpdf.ImageOptions{ImageType: imgType}, reader)
		return name, nil
	}

	for ri, r := range reports {
		evidenceText := strings.Join(r.Evidence, ";")
		if embedImages && len(r.Evidence) > 0 {
			limit := maxPerReport
			if limit <= 0 {
				limit = len(r.Evidence)
			}
			for i, url := range r.Evidence {
				if i >= limit {
					break
				}
				if name, err := fetchAndRegister(url, ri*100+i); err == nil && name != "" {

					_ = pdf.RegisterImageOptionsReader(name, gofpdf.ImageOptions{ImageType: "JPG"}, bytes.NewReader([]byte{}))
					pdf.ImageOptions(name, pdf.GetX(), pdf.GetY(), 15, 15, false, gofpdf.ImageOptions{}, 0, "")
					pdf.SetX(pdf.GetX() + 16)
				} else {
					_ = err
				}
			}
			evidenceText = strings.Join(r.Evidence[:min(len(r.Evidence), maxPerReportOrLen(maxPerReport, len(r.Evidence)))], ";")
		}

		pdf.CellFormat(30, 6, r.ID, "1", 0, "L", false, 0, "")
		pdf.CellFormat(50, 6, r.Name, "1", 0, "L", false, 0, "")
		pdf.CellFormat(30, 6, r.Gender, "1", 0, "L", false, 0, "")
		pdf.CellFormat(30, 6, fmt.Sprintf("%.4f", r.Confidence), "1", 0, "R", false, 0, "")
		pdf.CellFormat(40, 6, r.Time.Format(time.RFC3339), "1", 0, "L", false, 0, "")
		pdf.CellFormat(60, 6, evidenceText, "1", 0, "L", false, 0, "")
		pdf.Ln(-1)
	}

	return pdf.Output(w)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxPerReportOrLen(maxPerReport, l int) int {
	if maxPerReport <= 0 {
		return l
	}
	if maxPerReport < l {
		return maxPerReport
	}
	return l
}
