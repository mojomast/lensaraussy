package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mojomast/lensaraussy/pkg/lensara"
)

func TestHomePageMentionsLensara(t *testing.T) {
	rr := httptest.NewRecorder()
	routes().ServeHTTP(rr, httptest.NewRequest("GET", "/", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "Contact-lens hygiene") {
		t.Fatalf("unexpected home: %d %s", rr.Code, rr.Body.String()[:80])
	}
}

func TestSampleEndpoint(t *testing.T) {
	rr := httptest.NewRecorder()
	routes().ServeHTTP(rr, httptest.NewRequest("GET", "/api/sample", nil))
	if rr.Code != 200 {
		t.Fatal(rr.Code)
	}
	var req lensara.AssessmentRequest
	if err := json.Unmarshal(rr.Body.Bytes(), &req); err != nil {
		t.Fatal(err)
	}
	if req.Profile.ReplacementScheduleDays == 0 {
		t.Fatal("missing schedule")
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	body, _ := json.Marshal(lensara.SampleRequest())
	rr := httptest.NewRecorder()
	routes().ServeHTTP(rr, httptest.NewRequest("POST", "/api/analyze", bytes.NewReader(body)))
	if rr.Code != 200 {
		t.Fatalf("code %d: %s", rr.Code, rr.Body.String())
	}
	var a lensara.LensAssessment
	if err := json.Unmarshal(rr.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.StateLabel == "" || len(a.Evidence) == 0 {
		t.Fatalf("bad assessment: %+v", a)
	}
}

func TestAnalyzeRejectsBadJSON(t *testing.T) {
	rr := httptest.NewRecorder()
	routes().ServeHTTP(rr, httptest.NewRequest("POST", "/api/analyze", strings.NewReader("{")))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rr.Code)
	}
}

func TestReportEndpointMarkdown(t *testing.T) {
	body, _ := json.Marshal(lensara.SampleRequest())
	rr := httptest.NewRecorder()
	routes().ServeHTTP(rr, httptest.NewRequest("POST", "/api/report", bytes.NewReader(body)))
	if rr.Code != 200 {
		t.Fatal(rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "# Lensara care packet") {
		t.Fatal(rr.Body.String())
	}
}
