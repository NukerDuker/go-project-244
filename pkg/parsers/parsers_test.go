package parsers

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseFiles_JSON(t *testing.T) {
	content1 := []byte(`{"host":"hexlet.io","timeout":50,"proxy":false}`)
	content2 := []byte(`{"host":"hexlet.io","timeout":20,"verbose":true}`)

	got1, got2, err := ParseFiles(content1, content2, "before.json", "after.json")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want1 := map[string]any{
		"host":    "hexlet.io",
		"timeout": float64(50),
		"proxy":   false,
	}

	want2 := map[string]any{
		"host":    "hexlet.io",
		"timeout": float64(20),
		"verbose": true,
	}

	if !reflect.DeepEqual(got1, want1) {
		t.Errorf("got1 = %#v, want %#v", got1, want1)
	}

	if !reflect.DeepEqual(got2, want2) {
		t.Errorf("got2 = %#v, want %#v", got2, want2)
	}
}

func TestParseFiles_YAML(t *testing.T) {
	content1 := []byte(`
host: hexlet.io
timeout: 50
proxy: false
`)

	content2 := []byte(`
host: hexlet.io
timeout: 20
verbose: true
`)

	got1, got2, err := ParseFiles(content1, content2, "before.yaml", "after.yml")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want1 := map[string]any{
		"host":    "hexlet.io",
		"timeout": 50,
		"proxy":   false,
	}

	want2 := map[string]any{
		"host":    "hexlet.io",
		"timeout": 20,
		"verbose": true,
	}

	if !reflect.DeepEqual(got1, want1) {
		t.Errorf("got1 = %#v, want %#v", got1, want1)
	}

	if !reflect.DeepEqual(got2, want2) {
		t.Errorf("got2 = %#v, want %#v", got2, want2)
	}
}

func TestParseFiles_UnsupportedFormatFirstFile(t *testing.T) {
	content1 := []byte(`key=value`)
	content2 := []byte(`{"key":"value"}`)

	got1, got2, err := ParseFiles(content1, content2, "before.txt", "after.json")

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if got1 != nil {
		t.Errorf("expected got1 to be nil, got %#v", got1)
	}

	if got2 != nil {
		t.Errorf("expected got2 to be nil, got %#v", got2)
	}

	if !strings.Contains(err.Error(), "unsupported file format: .txt") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestParseFiles_UnsupportedFormatSecondFile(t *testing.T) {
	content1 := []byte(`{"key":"value"}`)
	content2 := []byte(`key=value`)

	got1, got2, err := ParseFiles(content1, content2, "before.json", "after.txt")

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if got1 != nil {
		t.Errorf("expected got1 to be nil because function returns nils on second parse error, got %#v", got1)
	}

	if got2 != nil {
		t.Errorf("expected got2 to be nil, got %#v", got2)
	}

	if !strings.Contains(err.Error(), "unsupported file format: .txt") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestParseFiles_InvalidJSON(t *testing.T) {
	content1 := []byte(`{"host":`)
	content2 := []byte(`{"host":"hexlet.io"}`)

	got1, got2, err := ParseFiles(content1, content2, "before.json", "after.json")

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if got1 != nil {
		t.Errorf("expected got1 to be nil, got %#v", got1)
	}

	if got2 != nil {
		t.Errorf("expected got2 to be nil, got %#v", got2)
	}
}

func TestParseFiles_InvalidYAML(t *testing.T) {
	content1 := []byte(`
host: hexlet.io
broken: [1, 2
`)
	content2 := []byte(`
host: hexlet.io
`)

	got1, got2, err := ParseFiles(content1, content2, "before.yaml", "after.yaml")

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if got1 != nil {
		t.Errorf("expected got1 to be nil, got %#v", got1)
	}

	if got2 != nil {
		t.Errorf("expected got2 to be nil, got %#v", got2)
	}
}
