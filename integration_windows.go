package main

import (
	"encoding/json"
	"os"
)

// Save only the rows shown to the user, not config, secrets, or raw alert objects.
func saveScanReport(path string, rows []field) error {
	type entry struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	report := struct {
		Format string  `json:"format"`
		Rows   []entry `json:"rows"`
	}{Format: "ABA scan report v1"}
	for _, row := range rows {
		report.Rows = append(report.Rows, entry{row.name, row.value})
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	// Refuse overwriting existing files or following a link at the destination.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	closeErr := f.Close()
	if err != nil {
		os.Remove(path)
		return err
	}
	return closeErr
}
