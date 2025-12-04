package export

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
)

// ExportViaConn sends progress messages over the connection and finally sends
// the generated PDF. Protocol (text lines):
// PROGRESS:<msg>\n
// When PDF ready: BEGINPDF\n<length>\n<binary bytes>
func ExportViaConn(conn net.Conn, reports []Report, embed bool, maxPerReport int) error {
	if conn == nil {
		return fmt.Errorf("nil conn")
	}
	w := bufio.NewWriter(conn)
	// notify started
	fmt.Fprintln(w, "PROGRESS:started")
	if err := w.Flush(); err != nil {
		return err
	}

	fmt.Fprintln(w, "PROGRESS:generating")
	if err := w.Flush(); err != nil {
		return err
	}

	// generate PDF into buffer (no fetcher by default: treat evidence as local paths)
	buf := &bytes.Buffer{}
	if err := ExportPDFEmbed(buf, reports, embed, maxPerReport, nil); err != nil {
		return err
	}

	// send header
	fmt.Fprintln(w, "BEGINPDF")
	fmt.Fprintln(w, buf.Len())
	if err := w.Flush(); err != nil {
		return err
	}

	// send bytes
	if _, err := io.Copy(conn, buf); err != nil {
		return err
	}
	return nil
}
