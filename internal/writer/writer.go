package writer

import (
	"fmt"
	"os"
	"strings"

	"github.com/EndCredits/gff3-mapping/internal/engine"
)

type Files struct {
	Mapping   *os.File
	Ambiguous *os.File
	Unmapped  *os.File
}

func Open(outputBase string) (*Files, error) {
	mf, err := os.Create(outputBase)
	if err != nil {
		return nil, err
	}

	af, err := os.Create(strings.TrimSuffix(outputBase, ".tsv") + "_ambiguous.tsv")
	if err != nil {
		mf.Close()
		return nil, err
	}

	uf, err := os.Create(strings.TrimSuffix(outputBase, ".tsv") + "_unmapped.log")
	if err != nil {
		mf.Close()
		af.Close()
		return nil, err
	}

	fmt.Fprintln(mf, "Query_ID\tTarget_ID\tOverlap_Score")
	fmt.Fprintln(af, "Query_ID\tTarget_Candidates\tMax_Score\tBest_Match")

	return &Files{Mapping: mf, Ambiguous: af, Unmapped: uf}, nil
}

func (f *Files) Write(result *engine.RunResult) error {
	for _, m := range result.Matches {
		fmt.Fprintf(f.Mapping, "%s\t%s\t%.4f\n", m.QueryID, m.TargetID, m.Score)
	}

	for _, a := range result.Ambiguous {
		var parts []string
		for _, c := range a.Candidates {
			parts = append(parts, fmt.Sprintf("%s(%.2f)", c.TargetID, c.Score))
		}
		fmt.Fprintf(f.Ambiguous, "%s\t%s\t%.4f\t%s\n",
			a.QueryID, strings.Join(parts, ";"), a.MaxScore, a.BestMatch)
	}

	for _, u := range result.Unmapped {
		fmt.Fprintln(f.Unmapped, u)
	}

	return nil
}

func (f *Files) Close() error {
	var errs []error
	for _, file := range []*os.File{f.Mapping, f.Ambiguous, f.Unmapped} {
		if err := file.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}
