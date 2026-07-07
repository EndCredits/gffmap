package config

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
)

type Config struct {
	QueryPath      string
	TargetPath     string
	MinScore       float64
	ChromMapPath   string
	OutputPath     string
	TargetIdAttr   string

	ChromMap map[string]string
}

func Parse() (*Config, error) {
	cfg := &Config{}

	flag.StringVar(&cfg.QueryPath, "q", "", "path to query annotation GFF3 file (required)")
	flag.StringVar(&cfg.QueryPath, "query", "", "path to query annotation GFF3 file (required)")
	flag.StringVar(&cfg.TargetPath, "t", "", "path to target annotation GFF3 file (required)")
	flag.StringVar(&cfg.TargetPath, "target", "", "path to target annotation GFF3 file (required)")
	flag.Float64Var(&cfg.MinScore, "m", 0.7, "minimum overlap ratio threshold (0.0-1.0)")
	flag.Float64Var(&cfg.MinScore, "min-score", 0.7, "minimum overlap ratio threshold (0.0-1.0)")
	flag.StringVar(&cfg.ChromMapPath, "c", "", "path to chromosome mapping CSV file (required)")
	flag.StringVar(&cfg.ChromMapPath, "chrom-map", "", "path to chromosome mapping CSV file (required)")
	flag.StringVar(&cfg.OutputPath, "output", "result.tsv", "output file path")
	flag.StringVar(&cfg.TargetIdAttr, "target-id-attr", "Name", "target annotation attribute field for gene ID")

	flag.Parse()

	if cfg.QueryPath == "" || cfg.TargetPath == "" {
		return nil, fmt.Errorf("both --query and --target are required")
	}
	if cfg.ChromMapPath == "" {
		return nil, fmt.Errorf("--chrom-map is required")
	}
	if cfg.MinScore < 0 || cfg.MinScore > 1 {
		return nil, fmt.Errorf("--min-score must be between 0.0 and 1.0")
	}

	var err error
	cfg.ChromMap, err = loadChromMap(cfg.ChromMapPath)
	if err != nil {
		return nil, fmt.Errorf("loading chrom map: %w", err)
	}

	return cfg, nil
}

func loadChromMap(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = 2

	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	m := make(map[string]string, len(records))
	for _, rec := range records {
		m[rec[0]] = rec[1]
	}
	return m, nil
}
