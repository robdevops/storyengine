package story

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// This file reads an interface strings table kept as a spreadsheet in
// XML, as an office suite writes one (Workbook, Worksheet, Table, Row,
// Cell, Data): a key in each row's first cell, its text in the second.

// ReadSheet is the strings of a spreadsheet XML table, by key: each
// row's first cell is the key and its second the text. A row with fewer
// than two cells, or whose key is empty or starts with ";", a comment,
// is left out, as is a key's second row. A cell's ss:Index, its column
// from 1, skips the columns before it. The XML is read leniently, a
// bare "&" being text.
func ReadSheet(r io.Reader) (map[string]string, error) {
	d := xml.NewDecoder(noBOM(io.LimitReader(r, maxJSON)))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	out := map[string]string{}
	var cells map[int]string
	col, inData, rows := 0, false, 0
	var data strings.Builder
	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("it isn't a spreadsheet's XML: %v", err)
		}
		switch t := t.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "Row":
				cells, col = map[int]string{}, 0
				rows++
			case "Cell":
				col++
				for _, a := range t.Attr {
					if a.Name.Local == "Index" {
						if n, err := strconv.Atoi(strings.TrimSpace(a.Value)); err == nil && n > col && n < 1<<16 {
							col = n
						}
					}
				}
			case "Data":
				inData = cells != nil
				data.Reset()
			}
		case xml.CharData:
			if inData {
				data.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "Data":
				if inData {
					cells[col] = data.String()
				}
				inData = false
			case "Row":
				key := strings.TrimSpace(cells[1])
				if _, two := cells[2]; two && key != "" && !strings.HasPrefix(key, ";") {
					if _, dup := out[key]; !dup {
						out[key] = cells[2]
					}
				}
				cells = nil
			}
		}
	}
	if rows == 0 {
		return nil, errors.New("it has no rows")
	}
	return out, nil
}
