package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/blevesearch/bleve"
	"github.com/blevesearch/bleve/search"
)

// testIndex builds a small in-memory index so the handler is exercised against
// real bleve rather than a stub -- a bleve upgrade that changes query parsing
// or result shape shows up here.
func testIndex(t *testing.T) bleve.Index {
	t.Helper()

	index, err := bleve.NewMemOnly(bleve.NewIndexMapping())
	if err != nil {
		t.Fatalf("creating index: %v", err)
	}
	t.Cleanup(func() { index.Close() })

	docs := map[string]string{
		"newsletters/1974-spring.pdf": "the annual regatta was held on the lake",
		"newsletters/1975-fall.pdf":   "minutes of the autumn general meeting",
	}
	for id, body := range docs {
		if err := index.Index(id, body); err != nil {
			t.Fatalf("indexing %s: %v", id, err)
		}
	}
	return index
}

func postSearch(t *testing.T, index bleve.Index, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/search", strings.NewReader(body))
	rec := httptest.NewRecorder()
	searchHandler(index)(rec, req)
	return rec
}

func decodeResult(t *testing.T, rec *httptest.ResponseRecorder) *bleve.SearchResult {
	t.Helper()
	var result bleve.SearchResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decoding %q: %v", rec.Body.String(), err)
	}
	return &result
}

func ids(hits search.DocumentMatchCollection) []string {
	out := make([]string, 0, len(hits))
	for _, hit := range hits {
		out = append(out, hit.ID)
	}
	return out
}

func TestSearchHandlerFindsAMatch(t *testing.T) {
	index := testIndex(t)
	rec := postSearch(t, index, `{"query":"regatta"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	result := decodeResult(t, rec)
	if got := ids(result.Hits); len(got) != 1 || got[0] != "newsletters/1974-spring.pdf" {
		t.Errorf("hits = %v, want just newsletters/1974-spring.pdf", got)
	}
}

func TestSearchHandlerReturnsJSON(t *testing.T) {
	rec := postSearch(t, testIndex(t), `{"query":"regatta"}`)
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func TestSearchHandlerNoMatches(t *testing.T) {
	rec := postSearch(t, testIndex(t), `{"query":"submarine"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if hits := decodeResult(t, rec).Hits; len(hits) != 0 {
		t.Errorf("hits = %v, want none", ids(hits))
	}
}

func TestSearchHandlerIsCaseInsensitive(t *testing.T) {
	rec := postSearch(t, testIndex(t), `{"query":"REGATTA"}`)
	if hits := decodeResult(t, rec).Hits; len(hits) != 1 {
		t.Errorf("hits = %v, want one", ids(hits))
	}
}

func TestSearchHandlerEmptyQuery(t *testing.T) {
	rec := postSearch(t, testIndex(t), `{"query":""}`)
	// An empty query string is not a search failure; it just matches nothing.
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if hits := decodeResult(t, rec).Hits; len(hits) != 0 {
		t.Errorf("hits = %v, want none", ids(hits))
	}
}

func TestSearchHandlerRejectsMalformedBody(t *testing.T) {
	rec := postSearch(t, testIndex(t), `{`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestSearchHandlerRejectsGET(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/search", nil)
	rec := httptest.NewRecorder()
	searchHandler(testIndex(t))(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestSearchHandlerReportsAClosedIndex(t *testing.T) {
	index, err := bleve.NewMemOnly(bleve.NewIndexMapping())
	if err != nil {
		t.Fatalf("creating index: %v", err)
	}
	index.Close()

	rec := postSearch(t, index, `{"query":"regatta"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}
