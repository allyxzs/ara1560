package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoPlan(t *testing.T) {
	r, err := DemoResult()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 7 || r.KPIs[2].Value != "1" {
		t.Fatalf("items=%d overdue=%s", len(r.Items), r.KPIs[2].Value)
	}
	if !strings.Contains(r.Summary, "76.4%") {
		t.Fatal(r.Summary)
	}
}
func TestStatusesAndCap(t *testing.T) {
	in := demoInput()
	in.PaidMonths = append(in.PaidMonths, "2026-11")
	r, err := Plan(in)
	if err != nil || r.KPIs[2].Value != "0" {
		t.Fatalf("%+v %v", r.KPIs, err)
	}
	in.AnnualCap = 50000
	r, _ = Plan(in)
	found := false
	for _, a := range r.Actions {
		if a == "check_cap" {
			found = true
		}
	}
	if !found {
		t.Fatal("check_cap action missing over cap")
	}
}
func TestErrors(t *testing.T) {
	in := demoInput()
	in.Activity = "industry"
	if _, err := Plan(in); err == nil {
		t.Fatal("bad activity")
	}
	in = demoInput()
	in.Employees = 3
	if _, err := Plan(in); err == nil {
		t.Fatal("employees > 1")
	}
	if _, err := AnalyzeJSON([]byte("{bad")); err == nil {
		t.Fatal("bad json")
	}
}
func TestEmployeeAction(t *testing.T) {
	in := demoInput()
	in.Employees = 1
	r, _ := Plan(in)
	ok := false
	for _, a := range r.Actions {
		if a == "employee_duties" {
			ok = true
		}
	}
	if !ok {
		t.Fatal("employee_duties missing")
	}
}

func TestHealthDemoPost(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":15600`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"kpis"`) {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", apiRoute, strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", "ara1560-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "indicators", "next_steps", "run", "limits", "hero"} {
		if n := strings.Count(pageHTML, `"`+key+`":`); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}
func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "127.0.0.1:15600"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "ARA 1560") {
		t.Fatal("chart")
	}
}
