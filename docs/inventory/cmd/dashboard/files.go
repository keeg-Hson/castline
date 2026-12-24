package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	inventory "example.com/inventorydemo"
)

// A file describes new fictional registrations only. No keys, events or
// account identifiers are part of this format.
type fileRow struct {
	ID    string
	Label string
	Asset inventory.Asset
	OT    inventory.OT
}

type fileError struct{ message string }

func (e *fileError) Error() string { return e.message }

var columns = []string{
	"ID", "Label", "Kind", "Publisher", "Version", "License", "Lifecycle",
	"Device", "Manufacturer", "Model", "Tag", "OTClass", "OTMaker", "OTModel",
	"Firmware", "Facility", "Zone", "Criticality", "Serviced", "NextReview", "Notes",
}

func (r *fileRow) cells() []*string {
	a, o := &r.Asset, &r.OT
	return []*string{
		&r.ID, &r.Label, &a.Kind, &a.Publisher, &a.Version, &a.License, &a.Lifecycle,
		&a.Device, &a.Manufacturer, &a.Model, &a.Tag, &o.Class, &o.Maker, &o.Model,
		&o.Firmware, &o.Facility, &o.Zone, &o.Criticality, &o.Serviced, &o.NextReview, &o.Notes,
	}
}

// Guard spreadsheet formulas and double the escape prefix for round trips.
func needsPrefix(value string) bool {
	v := strings.TrimSpace(value)
	return v != "" && strings.ContainsRune("=+-@'＝＋－＠", []rune(v)[0])
}

func encodeFile(format string, rows []fileRow) (string, error) {
	switch format {
	case "json":
		b, err := json.MarshalIndent(rows, "", "  ")
		return string(b), err
	case "csv":
		var out strings.Builder
		w := csv.NewWriter(&out)
		if err := w.Write(columns); err != nil {
			return "", err
		}
		for _, row := range rows {
			values := make([]string, len(columns))
			for i, p := range row.cells() {
				values[i] = *p
				if needsPrefix(*p) {
					values[i] = "'" + *p
				}
			}
			if err := w.Write(values); err != nil {
				return "", err
			}
		}
		w.Flush()
		return out.String(), w.Error()
	}
	return "", &fileError{"Choose CSV or JSON."}
}

func decodeFile(format, data string) ([]fileRow, error) {
	if len(data) > 512*1024 || !utf8.ValidString(data) {
		return nil, &fileError{"Choose a UTF-8 file up to 512 KiB."}
	}
	src := strings.NewReader(strings.TrimPrefix(data, "\ufeff"))
	var rows []fileRow
	switch format {
	case "json":
		dec := json.NewDecoder(src)
		dec.DisallowUnknownFields()
		if dec.Decode(&rows) != nil || dec.Decode(new(any)) != io.EOF {
			return nil, &fileError{"Expected one JSON array using the inventory export fields."}
		}
	case "csv":
		reader := csv.NewReader(src)
		header, err := reader.Read()
		if err != nil || !slices.Equal(header, columns) {
			return nil, &fileError{"Use the exact header from a Castline CSV export."}
		}
		for len(rows) <= 100 {
			values, err := reader.Read()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return nil, &fileError{fmt.Sprintf("Invalid CSV at data row %d.", len(rows)+1)}
			}
			var row fileRow
			for i, p := range row.cells() {
				v := values[i]
				if strings.HasPrefix(v, "'") && needsPrefix(v[1:]) {
					v = v[1:]
				}
				*p = v
			}
			rows = append(rows, row)
		}
	default:
		return nil, &fileError{"Choose CSV or JSON."}
	}
	if len(rows) < 1 || len(rows) > 100 {
		return nil, &fileError{"Import between 1 and 100 records."}
	}
	return rows, nil
}

func reviewFile(s *inventory.Session, rows []fileRow) ([]inventory.Registration, error) {
	existing, err := s.List()
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	for _, r := range existing {
		seen[r.ID] = true
	}
	var drafts []inventory.Registration
	var duplicates []string
	for n, row := range rows {
		if len(row.Label) > 160 || strings.TrimSpace(row.Label) != row.Label || strings.IndexFunc(row.Label, unicode.IsControl) >= 0 {
			return nil, &fileError{fmt.Sprintf("Check the name in data row %d.", n+1)}
		}
		draft, err := s.ReviewAsset(inventory.Record{ID: row.ID, Label: row.Label}, row.OT, row.Asset)
		if errors.Is(err, inventory.ErrAccess) {
			return nil, err
		}
		if err != nil {
			return nil, &fileError{fmt.Sprintf("Data row %d: %s", n+1, err)}
		}
		if seen[row.ID] {
			duplicates = append(duplicates, row.ID)
		}
		seen[row.ID] = true
		if _, _, _, err := s.PreviewAsset(draft); err != nil {
			return nil, err
		}
		drafts = append(drafts, draft)
	}
	if len(duplicates) != 0 {
		return nil, &fileError{"Duplicate or reserved IDs: " + strings.Join(duplicates, ", ")}
	}
	return drafts, nil
}
