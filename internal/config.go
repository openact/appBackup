package backupchangelog

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/openact/kit/finder"
	"gopkg.in/yaml.v3"
)

func loadRunSettings(configPath string) (runSettings, string, error) {
	if configPath == "" {
		return runSettings{}, ".", nil
	}
	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return runSettings{}, "", err
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return runSettings{}, filepath.Dir(filepath.Dir(absPath)), nil
		}
		return runSettings{}, "", err
	}
	var cfg runSettings
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return runSettings{}, "", err
	}
	return cfg, filepath.Dir(filepath.Dir(absPath)), nil
}

func loadBackupJobRow(inputDir string, cfg runSettings, runName string) (extractionRow, error) {
	stem := "BackupJobs"
	if v := cfg.Filenames["backupJobs"]; strings.TrimSpace(v) != "" {
		stem = strings.TrimSpace(v)
	} else if v := cfg.Filenames["extractions"]; strings.TrimSpace(v) != "" {
		stem = strings.TrimSpace(v)
	}
	locations := resolveTableLocations(inputDir, cfg)

	csvPath, err := findTableFile(inputDir, locations, stem+".csv")
	if err != nil {
		return extractionRow{}, err
	}
	rows, err := readBackupJobsCSV(csvPath)
	if err != nil {
		return extractionRow{}, err
	}
	if len(rows) == 0 {
		return extractionRow{}, fmt.Errorf("no rows in %s", csvPath)
	}
	if strings.TrimSpace(runName) == "" {
		return rows[0], nil
	}
	for _, row := range rows {
		if strings.EqualFold(strings.TrimSpace(row.ID), runName) || strings.EqualFold(strings.TrimSpace(row.Name), runName) {
			return row, nil
		}
	}
	return extractionRow{}, fmt.Errorf("run %q not found in %s", runName, csvPath)
}

func findTableFile(inputDir string, locations []string, filename string) (string, error) {
	if path, err := finder.FindFileInPaths(filename, locations); err == nil {
		return path, nil
	}
	return "", fmt.Errorf("table %s not found in %v", filename, locations)
}

func resolveTableLocations(inputDir string, cfg runSettings) []string {
	locations := cfg.FileLocations["tableLocations"]
	if len(locations) == 0 {
		locations = []string{"tables"}
	}
	resolved := make([]string, 0, len(locations))
	for _, loc := range locations {
		loc = strings.TrimSpace(loc)
		if loc == "" {
			continue
		}
		path, err := resolvePath(inputDir, loc)
		if err != nil {
			continue
		}
		resolved = append(resolved, path)
	}
	return resolved
}

func readBackupJobsCSV(path string) ([]extractionRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1

	headers, err := r.Read()
	if err != nil {
		return nil, err
	}
	index := make(map[string]int, len(headers))
	for i, h := range headers {
		index[strings.ToUpper(strings.TrimSpace(h))] = i
	}

	need := []string{"ID", "NAME", "SOURCE", "DESTINATION"}
	for _, key := range need {
		if _, ok := index[key]; !ok {
			return nil, fmt.Errorf("missing required column %q in %s", key, path)
		}
	}

	var rows []extractionRow
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) == 0 {
			continue
		}
		row := extractionRow{
			ID:                  getCSVValue(rec, index, "ID"),
			Name:                getCSVValue(rec, index, "NAME"),
			Source:              getCSVValue(rec, index, "SOURCE"),
			Destination:         getCSVValue(rec, index, "DESTINATION"),
			Ignore:              getCSVValue(rec, index, "IGNORE"),
			OverflowDestination: getCSVValue(rec, index, "OVERFLOW_DESTINATION"),
		}
		if v := strings.TrimSpace(getCSVValue(rec, index, "OVERFLOW_SIZE_MB")); v != "" {
			mb, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse OVERFLOW_SIZE_MB %q: %w", v, err)
			}
			row.OverflowSizeMB = mb
		}
		if strings.TrimSpace(row.Name) == "" {
			row.Name = row.ID
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func getCSVValue(rec []string, index map[string]int, key string) string {
	pos, ok := index[key]
	if !ok || pos >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[pos])
}

func resolvePath(baseDir, p string) (string, error) {
	if p == "" {
		return "", nil
	}
	if filepath.IsAbs(p) {
		return filepath.Abs(p)
	}
	return filepath.Abs(filepath.Join(baseDir, p))
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
