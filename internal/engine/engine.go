package engine

import (
	"github.com/EndCredits/gff3-go/gff3idx"
	"github.com/EndCredits/gff3-mapping/internal/parser"
)

type MatchResult struct {
	QueryID  string
	TargetID string
	Score    float64
}

type AmbiguousEntry struct {
	QueryID    string
	Candidates []CandidateInfo
	MaxScore   float64
	BestMatch  string
}

type CandidateInfo struct {
	TargetID string
	Score    float64
}

type RunResult struct {
	Matches   []MatchResult
	Ambiguous []AmbiguousEntry
	Unmapped  []string
}

func Run(queryGenes []parser.GeneRecord, targetParsed *parser.TargetParsed, minScore float64) *RunResult {
	q := gff3idx.Wrap(targetParsed.Records)

	result := &RunResult{}

	for _, query := range queryGenes {
		candidates := q.InRange(query.SeqID, query.Start, query.End)

		var highScorers []CandidateInfo
		var best *CandidateInfo

		for _, c := range candidates {
			if feat, ok := q.ByID(c.ID); ok {
				if feat.Strand == query.Strand {
					if overlapLen := overlap(query.Start, query.End, c.Start, c.End); overlapLen > 0 {
						queryLen := query.End - query.Start + 1
						cLen := c.End - c.Start + 1
						score := float64(overlapLen) / float64(minInt(queryLen, cLen))

						targetName := targetParsed.NameMap[c.ID]
						if targetName == "" {
							targetName = c.ID
						}

						ci := CandidateInfo{TargetID: targetName, Score: score}

						if score >= minScore {
							highScorers = append(highScorers, ci)
						}

						if best == nil || score > best.Score {
							bestCopy := ci
							best = &bestCopy
						}
					}
				}
			}
		}

		if best == nil || best.Score < minScore {
			result.Unmapped = append(result.Unmapped, query.ID)
			continue
		}

		result.Matches = append(result.Matches, MatchResult{
			QueryID:  query.ID,
			TargetID: best.TargetID,
			Score:    best.Score,
		})

		if len(highScorers) > 1 {
			result.Ambiguous = append(result.Ambiguous, AmbiguousEntry{
				QueryID:    query.ID,
				Candidates: highScorers,
				MaxScore:   best.Score,
				BestMatch:  best.TargetID,
			})
		}
	}

	return result
}

func overlap(start1, end1, start2, end2 int) int {
	s := maxInt(start1, start2)
	e := minInt(end1, end2)
	return e - s + 1
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
