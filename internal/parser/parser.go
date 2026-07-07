package parser

import (
	"io"
	"os"

	"github.com/EndCredits/gff3-go"
)

type GeneRecord struct {
	ID     string
	SeqID  string
	Start  int
	End    int
	Strand string
}

type TargetParsed struct {
	Records []*gff3.Record
	NameMap map[string]string
}

func ParseQueryGenes(path string) ([]GeneRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := gff3.NewReader(f)
	var genes []GeneRecord

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		if rec.Type != "gene" {
			continue
		}

		id := rec.Attributes.Get("ID")
		if id == "" {
			continue
		}

		genes = append(genes, GeneRecord{
			ID:     id,
			SeqID:  rec.SeqID,
			Start:  rec.Start,
			End:    rec.End,
			Strand: rec.Strand,
		})
	}

	return genes, nil
}

func ParseTargetGenes(path string, idAttr string, chromMap map[string]string) (*TargetParsed, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := gff3.NewReader(f)
	result := &TargetParsed{
		Records: make([]*gff3.Record, 0),
		NameMap: make(map[string]string),
	}

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		if rec.Type != "gene" {
			continue
		}

		if mapped, ok := chromMap[rec.SeqID]; ok {
			rec.SeqID = mapped
		}

		attrID := rec.Attributes.Get("ID")
		if attrID == "" {
			continue
		}

		nameID := rec.Attributes.Get(idAttr)
		if nameID == "" {
			nameID = attrID
		}

		result.NameMap[attrID] = nameID
		result.Records = append(result.Records, rec)
	}

	return result, nil
}
