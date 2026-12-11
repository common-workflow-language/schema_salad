package salad

import (
	"os"
	"strings"
	"testing"
)

var documents = []string{
	"ICGC-TCGA-PanCancer/complete/clean_vcf.cwl",
	"ICGC-TCGA-PanCancer/complete/extract_snv.cwl",
	"ICGC-TCGA-PanCancer/complete/normalize.cwl",
	"ICGC-TCGA-PanCancer/complete/pass-filter.cwl",
	"ICGC-TCGA-PanCancer/complete/preprocess_vcf.cwl",
	"ICGC-TCGA-PanCancer/complete/vcf_merge.cwl",
	"bio-cwl-tools/bamtools_stats.cwl",
	"bio-cwl-tools/bamtools_stats_invalid_schema_ref.cwl",
}

type webAssumedFetcher struct{ *DefaultFetcher }

func (f webAssumedFetcher) CheckExists(uri string) bool {
	return strings.HasPrefix(uri, "http") || f.DefaultFetcher.CheckExists(uri)
}

func TestRealDocuments(t *testing.T) {
	for _, path := range documents {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		fetcher := webAssumedFetcher{NewDefaultFetcher()}
		if _, err := LoadDocumentWithFetcher(data, path, fetcher); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}
