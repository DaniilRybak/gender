package export

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

type failingWriter struct {
	failAfter int // number of successful writes before failing
	count     int
}

func (f *failingWriter) Write(p []byte) (int, error) {
	if f.count >= f.failAfter {
		return 0, errors.New("write failure")
	}
	f.count++
	return len(p), nil
}

// failingConn implements net.Conn with Write that fails after failAfter writes.
type failingConn struct {
	failAfter int
	count     int
}

func (f *failingConn) Write(p []byte) (int, error) {
	if f.count >= f.failAfter {
		return 0, errors.New("conn write failure")
	}
	f.count++
	return len(p), nil
}

func (f *failingConn) Read(p []byte) (int, error)         { return 0, io.EOF }
func (f *failingConn) Close() error                       { return nil }
func (f *failingConn) LocalAddr() net.Addr                { return nil }
func (f *failingConn) RemoteAddr() net.Addr               { return nil }
func (f *failingConn) SetDeadline(t time.Time) error      { return nil }
func (f *failingConn) SetReadDeadline(t time.Time) error  { return nil }
func (f *failingConn) SetWriteDeadline(t time.Time) error { return nil }

// copyFailingConn fails on io.Copy operations
type copyFailingConn struct{}

func (c *copyFailingConn) Write(p []byte) (int, error) {
	return 0, errors.New("copy fail")
}

func (c *copyFailingConn) Read(p []byte) (int, error)         { return 0, io.EOF }
func (c *copyFailingConn) Close() error                       { return nil }
func (c *copyFailingConn) LocalAddr() net.Addr                { return nil }
func (c *copyFailingConn) RemoteAddr() net.Addr               { return nil }
func (c *copyFailingConn) SetDeadline(t time.Time) error      { return nil }
func (c *copyFailingConn) SetReadDeadline(t time.Time) error  { return nil }
func (c *copyFailingConn) SetWriteDeadline(t time.Time) error { return nil }

// matchWriter returns an error when written bytes contain the match string.
type matchWriter struct{ match string }

func (m *matchWriter) Write(p []byte) (int, error) {
	if strings.Contains(string(p), m.match) {
		return 0, errors.New("write failure on match")
	}
	return len(p), nil
}

func TestExportCSV_SuccessAndEmpty(t *testing.T) {
	reports := []Report{
		{ID: "1", Name: "Chick A", Gender: "male", Confidence: 0.95, Time: time.Date(2025, 11, 28, 10, 0, 0, 0, time.UTC), Evidence: []string{"http://img/1.jpg"}},
		{ID: "2", Name: "Chick B", Gender: "female", Confidence: 0.87, Time: time.Date(2025, 11, 28, 10, 5, 0, 0, time.UTC), Evidence: []string{"http://img/2.jpg", "http://img/2b.jpg"}},
	}

	var b bytes.Buffer
	if err := ExportCSV(&b, reports); err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}
	s := b.String()
	if !strings.Contains(s, "id,name,gender,confidence,time") {
		t.Fatalf("missing header in csv: %q", s)
	}
	if !strings.Contains(s, "evidence") {
		t.Fatalf("missing evidence header in csv: %q", s)
	}
	if !strings.Contains(s, "Chick A") || !strings.Contains(s, "Chick B") {
		t.Fatalf("missing rows in csv: %q", s)
	}

	// empty reports should still produce header
	b.Reset()
	if err := ExportCSV(&b, []Report{}); err != nil {
		t.Fatalf("ExportCSV empty failed: %v", err)
	}
	if !strings.Contains(b.String(), "id,name,gender,confidence,time,evidence") {
		t.Fatalf("empty csv missing header: %q", b.String())
	}
}

func TestExportCSV_WriteError(t *testing.T) {
	// fail immediately: make header write fail
	fw := &failingWriter{failAfter: 0}
	if err := ExportCSV(fw, []Report{{ID: "1"}}); err == nil {
		t.Fatalf("expected error from ExportCSV when writer fails")
	}

	// fail deterministically when the row data is written: return error if
	// the writer receives bytes containing the row's ID or name.
	mw := &matchWriter{match: "x"}
	if err := ExportCSV(mw, []Report{{ID: "1", Name: "x"}}); err == nil {
		t.Fatalf("expected error from ExportCSV when row write fails")
	}
}

func TestExportPDF_SuccessAndError(t *testing.T) {
	reports := []Report{
		{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{"http://img/a.jpg"}},
	}

	var b bytes.Buffer
	if err := ExportPDF(&b, reports); err != nil {
		t.Fatalf("ExportPDF failed: %v", err)
	}
	out := b.Bytes()
	if len(out) == 0 {
		t.Fatalf("pdf output empty")
	}
	// PDF files start with %PDF
	if !bytes.HasPrefix(out, []byte("%PDF")) {
		t.Fatalf("pdf output does not start with %%PDF: %q", out[:8])
	}

	// simulate write failure
	fw := &failingWriter{failAfter: 0}
	if err := ExportPDF(fw, reports); err == nil {
		t.Fatalf("expected error from ExportPDF when writer fails")
	}
}

func TestExportPDFEmbed_WithImageServer(t *testing.T) {
	// in-memory fetcher returning a tiny PNG (no HTTP)
	img := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137, 0, 0, 0, 12, 73, 68, 65, 84, 8, 153, 99, 0, 1, 0, 0, 5, 0, 1, 13, 10, 34, 68, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	fetcher := func(ref string) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(img)), nil
	}

	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{"any-ref"}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, true, 1, fetcher); err != nil {
		t.Fatalf("ExportPDFEmbed failed: %v", err)
	}
	out := b.Bytes()
	if !bytes.HasPrefix(out, []byte("%PDF")) {
		t.Fatalf("pdf output does not start with %%PDF")
	}
}

func TestExportViaConn_Protocol(t *testing.T) {
	// use net.Pipe to simulate connection
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now()}}

	// server side
	go func() {
		_ = ExportViaConn(c1, reports, false, 0)
		c1.Close()
	}()

	// client side: read lines until BEGINPDF, then read length and bytes
	r := bufio.NewReader(c2)
	line, _ := r.ReadString('\n')
	if !strings.HasPrefix(line, "PROGRESS:started") {
		t.Fatalf("expected started, got %q", line)
	}
	line, _ = r.ReadString('\n')
	if !strings.HasPrefix(line, "PROGRESS:generating") {
		t.Fatalf("expected generating, got %q", line)
	}
	line, _ = r.ReadString('\n')
	if !strings.HasPrefix(line, "BEGINPDF") {
		t.Fatalf("expected BEGINPDF, got %q", line)
	}
	lenLine, _ := r.ReadString('\n')
	// parse length
	var l int
	_, err := fmt.Sscanf(lenLine, "%d\n", &l)
	if err != nil {
		t.Fatalf("invalid length line: %v", err)
	}
	data := make([]byte, l)
	if _, err := io.ReadFull(r, data); err != nil {
		t.Fatalf("read pdf bytes failed: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("pdf bytes invalid")
	}
}

func TestExportPDFEmbed_BadImageServerDoesNotFail(t *testing.T) {
	// fetcher that returns error simulating bad remote
	fetcher := func(ref string) (io.ReadCloser, error) {
		return nil, fmt.Errorf("fetch error")
	}
	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{"bad-ref"}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, true, 1, fetcher); err != nil {
		t.Fatalf("ExportPDFEmbed should not fail on fetch error: %v", err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf output invalid")
	}
}

func TestExportPDFEmbed_BadURLDoesNotFail(t *testing.T) {
	// use fetcher that errors
	fetcher := func(ref string) (io.ReadCloser, error) {
		return nil, fmt.Errorf("not found")
	}
	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{"bad"}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, true, 1, fetcher); err != nil {
		t.Fatalf("ExportPDFEmbed should not fail on bad url: %v", err)
	}
}

func TestExportPDFEmbed_MaxPerReportLimit(t *testing.T) {
	// create temp PNG files
	img := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137, 0, 0, 0, 12, 73, 68, 65, 84, 8, 153, 99, 0, 1, 0, 0, 5, 0, 1, 13, 10, 34, 68, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	tmp1, err := os.CreateTemp("", "img1-*.png")
	if err != nil {
		t.Fatalf("create temp1: %v", err)
	}
	defer os.Remove(tmp1.Name())
	tmp1.Write(img)
	tmp1.Close()

	tmp2, err := os.CreateTemp("", "img2-*.png")
	if err != nil {
		t.Fatalf("create temp2: %v", err)
	}
	defer os.Remove(tmp2.Name())
	tmp2.Write(img)
	tmp2.Close()

	tmp3, err := os.CreateTemp("", "img3-*.png")
	if err != nil {
		t.Fatalf("create temp3: %v", err)
	}
	defer os.Remove(tmp3.Name())
	tmp3.Write(img)
	tmp3.Close()

	// reports with 3 evidence, maxPerReport=2
	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{tmp1.Name(), tmp2.Name(), tmp3.Name()}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, true, 2, nil); err != nil {
		t.Fatalf("ExportPDFEmbed failed: %v", err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF")) {
		t.Fatalf("invalid pdf")
	}
}

func TestExportPDFEmbed_MaxPerReportZero(t *testing.T) {
	// maxPerReport=0, should use all
	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{"a", "b"}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, false, 0, nil); err != nil {
		t.Fatalf("ExportPDFEmbed failed: %v", err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF")) {
		t.Fatalf("invalid pdf")
	}
}

func TestExportPDFEmbed_MaxPerReportGreaterThanLen(t *testing.T) {
	// maxPerReport > len, should use len
	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{"a"}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, false, 2, nil); err != nil {
		t.Fatalf("ExportPDFEmbed failed: %v", err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF")) {
		t.Fatalf("invalid pdf")
	}
}

func TestExportViaConn_NilConn(t *testing.T) {
	if err := ExportViaConn(nil, nil, false, 0); err == nil {
		t.Fatalf("expected error when conn is nil")
	}
}

func TestExportPDFEmbed_LocalFileEmbedding(t *testing.T) {
	// create temp PNG file
	img := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137, 0, 0, 0, 12, 73, 68, 65, 84, 8, 153, 99, 0, 1, 0, 0, 5, 0, 1, 13, 10, 34, 68, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	tmp, err := os.CreateTemp("", "img-*.png")
	if err != nil {
		t.Fatalf("create temp: %v", err)
	}
	defer os.Remove(tmp.Name())
	tmp.Write(img)
	tmp.Close()

	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{tmp.Name()}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, true, 1, nil); err != nil {
		t.Fatalf("ExportPDFEmbed with local file failed: %v", err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf output invalid")
	}
}

func TestExportViaConn_WithEmbeddingLocalFile(t *testing.T) {
	img := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137, 0, 0, 0, 12, 73, 68, 65, 84, 8, 153, 99, 0, 1, 0, 0, 5, 0, 1, 13, 10, 34, 68, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	tmp, err := os.CreateTemp("", "img-*.png")
	if err != nil {
		t.Fatalf("create temp: %v", err)
	}
	defer os.Remove(tmp.Name())
	tmp.Write(img)
	tmp.Close()

	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{tmp.Name()}}}
	go func() {
		_ = ExportViaConn(c1, reports, true, 1)
		c1.Close()
	}()

	r := bufio.NewReader(c2)
	// skip progress lines
	_, _ = r.ReadString('\n')
	_, _ = r.ReadString('\n')
	_, _ = r.ReadString('\n')
	lenLine, _ := r.ReadString('\n')
	var l int
	_, err = fmt.Sscanf(lenLine, "%d\n", &l)
	if err != nil {
		t.Fatalf("invalid length: %v", err)
	}
	data := make([]byte, l)
	if _, err := io.ReadFull(r, data); err != nil {
		t.Fatalf("read pdf: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("pdf invalid")
	}
}

func TestExportViaConn_WriteErrors(t *testing.T) {
	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now()}}

	// fail on first write (PROGRESS:started)
	conn := &failingConn{failAfter: 0}
	if err := ExportViaConn(conn, reports, false, 0); err == nil {
		t.Fatalf("expected error on first write")
	}

	// fail after first flush (on PROGRESS:generating write)
	conn = &failingConn{failAfter: 1}
	if err := ExportViaConn(conn, reports, false, 0); err == nil {
		t.Fatalf("expected error on second write")
	}

	// fail on BEGINPDF write
	conn = &failingConn{failAfter: 2}
	if err := ExportViaConn(conn, reports, false, 0); err == nil {
		t.Fatalf("expected error on BEGINPDF write")
	}

	// fail on length write - same as above, since same flush
	// skip separate test

	// fail on PDF data copy
	conn = &failingConn{failAfter: 3}
	if err := ExportViaConn(conn, reports, false, 0); err == nil {
		t.Fatalf("expected error on PDF copy")
	}
}

func TestExportViaConn_CopyFail(t *testing.T) {
	// use copyFailingConn to fail during io.Copy
	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now()}}
	conn := &copyFailingConn{}
	if err := ExportViaConn(conn, reports, false, 0); err == nil {
		t.Fatalf("expected error during io.Copy")
	}
}

func TestMinFunction(t *testing.T) {
	// test min function with various combinations
	if min(5, 10) != 5 {
		t.Fatalf("min(5, 10) should be 5")
	}
	if min(10, 5) != 5 {
		t.Fatalf("min(10, 5) should be 5")
	}
	if min(5, 5) != 5 {
		t.Fatalf("min(5, 5) should be 5")
	}
	if min(0, 1) != 0 {
		t.Fatalf("min(0, 1) should be 0")
	}
}

func TestMaxPerReportOrLenFunction(t *testing.T) {
	// test all branches of maxPerReportOrLen
	if maxPerReportOrLen(0, 5) != 5 {
		t.Fatalf("maxPerReportOrLen(0, 5) should return 5")
	}
	if maxPerReportOrLen(-1, 5) != 5 {
		t.Fatalf("maxPerReportOrLen(-1, 5) should return 5")
	}
	if maxPerReportOrLen(3, 5) != 3 {
		t.Fatalf("maxPerReportOrLen(3, 5) should return 3")
	}
	if maxPerReportOrLen(5, 3) != 3 {
		t.Fatalf("maxPerReportOrLen(5, 3) should return 3")
	}
	if maxPerReportOrLen(5, 5) != 5 {
		t.Fatalf("maxPerReportOrLen(5, 5) should return 5")
	}
}

func TestExportPDFEmbed_EmbedImagesWithFetcher(t *testing.T) {
	// test with embedImages=true and a working fetcher to cover embedding logic
	img := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137, 0, 0, 0, 12, 73, 68, 65, 84, 8, 153, 99, 0, 1, 0, 0, 5, 0, 1, 13, 10, 34, 68, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	fetcher := func(ref string) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(img)), nil
	}
	reports := []Report{{ID: "1", Name: "Test", Gender: "m", Confidence: 0.95, Time: time.Now(), Evidence: []string{"ref1", "ref2"}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, true, 2, fetcher); err != nil {
		t.Fatalf("ExportPDFEmbed with embedImages=true failed: %v", err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF")) {
		t.Fatalf("invalid pdf output")
	}
}

func TestExportCSV_AllPaths(t *testing.T) {
	// ensure we cover all code paths with multiple reports and evidence
	reports := []Report{
		{ID: "id1", Name: "Name1", Gender: "M", Confidence: 0.123456, Time: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), Evidence: []string{"ev1", "ev2"}},
		{ID: "id2", Name: "Name2", Gender: "F", Confidence: 0.654321, Time: time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC), Evidence: []string{}},
	}
	var b bytes.Buffer
	if err := ExportCSV(&b, reports); err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}
	s := b.String()
	// verify all fields are present
	if !strings.Contains(s, "id1") || !strings.Contains(s, "id2") {
		t.Fatalf("missing IDs in CSV")
	}
	if !strings.Contains(s, "Name1") || !strings.Contains(s, "Name2") {
		t.Fatalf("missing Names in CSV")
	}
	if !strings.Contains(s, "0.1235") {
		t.Fatalf("confidence not formatted correctly")
	}
	if !strings.Contains(s, "ev1;ev2") {
		t.Fatalf("evidence not joined correctly")
	}
}

func TestExportCSV_FinalFlushSuccess(t *testing.T) {
	// test successful path where final flush also succeeds
	orig := csvFlush
	defer func() { csvFlush = orig }()

	flushCount := 0
	csvFlush = func(w *csv.Writer) error {
		flushCount++
		return nil
	}

	reports := []Report{
		{ID: "1", Name: "A", Gender: "m", Confidence: 0.9, Time: time.Now(), Evidence: []string{"e1"}},
	}
	var b bytes.Buffer
	if err := ExportCSV(&b, reports); err != nil {
		t.Fatalf("ExportCSV should succeed: %v", err)
	}
	// Should have: header flush + row flush + final flush = 3
	if flushCount != 3 {
		t.Fatalf("expected 3 flushes, got %d", flushCount)
	}
}

func TestExportPDFEmbed_FetcherFailPartial(t *testing.T) {
	// fetcher that fails for some references
	counter := 0
	fetcher := func(ref string) (io.ReadCloser, error) {
		counter++
		if counter == 1 {
			// first fetch succeeds
			img := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137, 0, 0, 0, 12, 73, 68, 65, 84, 8, 153, 99, 0, 1, 0, 0, 5, 0, 1, 13, 10, 34, 68, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
			return io.NopCloser(bytes.NewReader(img)), nil
		}
		// second fetch fails
		return nil, fmt.Errorf("fetch failed")
	}
	reports := []Report{{ID: "1", Name: "A", Gender: "m", Confidence: 0.5, Time: time.Now(), Evidence: []string{"ref1", "ref2"}}}
	var b bytes.Buffer
	if err := ExportPDFEmbed(&b, reports, true, 2, fetcher); err != nil {
		t.Fatalf("ExportPDFEmbed should handle partial fetch failures: %v", err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF")) {
		t.Fatalf("invalid pdf")
	}
}
