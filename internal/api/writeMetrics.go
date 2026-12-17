package api

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// WriteMetricsFile writes one CSV line per frame. topics names the opinions
// in the same order as each row's Opinions, for the column headers:
// frame, interactions, <topic>_mean, <topic>_var, <topic>_min, <topic>_max,
// <topic>_clusters (per opinion), mean_familiarity, mean_judgement.
func WriteMetricsFile(path string, topics []string, rows []MetricsRow) error {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	header := []string{"frame", "interactions"}
	for _, t := range topics {
		header = append(header, t+"_mean", t+"_var", t+"_min", t+"_max", t+"_clusters")
	}
	header = append(header, "mean_familiarity", "mean_judgement")
	if err := w.Write(header); err != nil {
		return fmt.Errorf("writing metrics header: %w", err)
	}

	for _, r := range rows {
		line := []string{strconv.Itoa(r.Frame), strconv.Itoa(r.Interactions)}
		for _, o := range r.Opinions {
			line = append(line, num(o.Mean), num(o.Variance), num(o.Min), num(o.Max), strconv.Itoa(o.Clusters))
		}
		line = append(line, num(r.MeanFamiliarity), num(r.MeanJudgement))
		if err := w.Write(line); err != nil {
			return fmt.Errorf("writing metrics row: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return fmt.Errorf("writing metrics: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating metrics directory: %w", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("writing metrics file: %w", err)
	}
	return nil
}

// num writes a float with as many digits as it needs and no more, so the
// file is exact and the same on every run.
func num(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}
