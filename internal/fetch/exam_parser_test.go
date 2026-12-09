package fetch

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseExamHTML(t *testing.T) {
	path := filepath.Join("..", "..", "220-1202-sample.html")

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	questions, err := ParseExamHTML(file)
	if err != nil {
		t.Fatal(err)
	}

	if len(questions) != 10 {
		t.Fatalf("Expected 10 questions, got %d", len(questions))
	}

	for i, q := range questions {
		if q.Header == "" {
			t.Errorf("Question %d has no text", i+1)
		}
	}
}
