package main

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRenderFooterUsesCurrentYear(t *testing.T) {
	renderer := NewTemplateRenderer("./templates", true)
	recorder := httptest.NewRecorder()

	tmpl, err := renderer.parseTemplate("index.html")
	if err != nil {
		t.Fatal(err)
	}
	if err := tmpl.ExecuteTemplate(recorder, "footer.html", nil); err != nil {
		t.Fatal(err)
	}

	want := "&copy; " + strconv.Itoa(time.Now().Year()) + " Our Simple Blog."
	if !strings.Contains(recorder.Body.String(), want) {
		t.Errorf("rendered footer does not contain current year %q", want)
	}
}
