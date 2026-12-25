package project

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func examplePath(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "examples", "LockedDoor", "project.json")
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func loadExample(t *testing.T) (*Project, []byte) {
	t.Helper()
	data, err := os.ReadFile(examplePath(t))
	if err != nil {
		t.Fatalf("read example: %v", err)
	}
	p, err := Parse(data)
	if err != nil {
		t.Fatalf("parse example: %v", err)
	}
	return p, data
}

func TestParseExampleRoundTrip(t *testing.T) {
	p, original := loadExample(t)

	if diags := Validate(p, ModeDraft); len(diags) != 0 {
		t.Fatalf("draft validation of example returned diagnostics: %+v", diags)
	}
	if diags := Validate(p, ModePlay); len(diags) != 0 {
		t.Fatalf("play validation of example returned diagnostics: %+v", diags)
	}

	encoded, err := Encode(p)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !bytes.HasSuffix(encoded, []byte("\n")) {
		t.Fatalf("encoded project must end with a newline")
	}
	encodedAgain, err := Encode(p)
	if err != nil {
		t.Fatalf("encode again: %v", err)
	}
	if !bytes.Equal(encoded, encodedAgain) {
		t.Fatalf("encoding is not deterministic")
	}
	if !bytes.Equal(original, mustReadFile(t, examplePath(t))) {
		t.Fatalf("canonical example file was modified")
	}

	reopened, err := Parse(encoded)
	if err != nil {
		t.Fatalf("reparse encoded example: %v", err)
	}
	if !reflect.DeepEqual(p, reopened) {
		t.Fatalf("reopened project differs:\nwant %#v\ngot  %#v", p, reopened)
	}
	if reopened.Scenes[0].Graph.Nodes[0].ID != "begin" || reopened.Scenes[0].Graph.Nodes[5].ID != "locked" {
		t.Fatalf("node array ordering changed: %+v", reopened.Scenes[0].Graph.Nodes)
	}
	if reopened.Story.Edges[0].ID != "hallVisit_openPort" || reopened.Story.Edges[1].ID != "hallVisit_lockedPort" {
		t.Fatalf("story edge array ordering changed: %+v", reopened.Story.Edges)
	}

	// False booleans, zero numbers, empty strings and empty arrays must survive.
	if p.Variables[0].Initial != false {
		t.Fatalf("expected false initial value, got %#v", p.Variables[0].Initial)
	}
	if p.Assets == nil || len(p.Assets) != 0 {
		t.Fatalf("expected empty non-nil assets array, got %#v", p.Assets)
	}
	if p.Scenes[0].Variables == nil || len(p.Scenes[0].Variables) != 0 {
		t.Fatalf("expected empty non-nil scene variables, got %#v", p.Scenes[0].Variables)
	}
	if p.Scenes[0].Graph.Nodes[0].X != 0 || p.Scenes[0].Graph.Nodes[0].Y != 200 {
		t.Fatalf("expected numeric coordinates to survive, got %#v", p.Scenes[0].Graph.Nodes[0])
	}
}

func TestParseUnsupportedVersion(t *testing.T) {
	_, original := loadExample(t)
	newer := bytes.Replace(original, []byte(`"schemaVersion": 1`), []byte(`"schemaVersion": 3`), 1)
	_, err := Parse(newer)
	var parseErr *ParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("expected ParseError, got %v", err)
	}
	if !parseErr.UnsupportedVersion {
		t.Fatalf("expected UnsupportedVersion, got %+v", parseErr)
	}
	if parseErr.FieldPath != "schemaVersion" {
		t.Fatalf("unexpected field path %q", parseErr.FieldPath)
	}
}

func TestParseRejectsNullInRequiredFields(t *testing.T) {
	_, original := loadExample(t)
	cases := []struct {
		name      string
		old       string
		new       string
		fieldPath string
	}{
		{"project name", `"name": "Locked Door"`, `"name": null`, "name"},
		{"required array", `"assets": []`, `"assets": null`, "assets"},
		{"required bool", `"initial": false`, `"initial": null`, "variables[0].initial"},
		{"required number", `"x": 0`, `"x": null`, "scenes[0].graph.nodes[0].x"},
		{"nested object", "\"resolution\": {\n    \"width\": 1920,\n    \"height\": 1080\n  },", `"resolution": null,`, "resolution"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := bytes.Replace(original, []byte(tc.old), []byte(tc.new), 1)
			if bytes.Equal(input, original) {
				t.Fatalf("fixture replacement did not apply")
			}
			_, err := Parse(input)
			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("expected ParseError, got %v", err)
			}
			if parseErr.FieldPath != tc.fieldPath {
				t.Fatalf("expected field path %q, got %q (%s)", tc.fieldPath, parseErr.FieldPath, parseErr.Message)
			}
		})
	}
}

func TestParseRejectsMissingRequiredFields(t *testing.T) {
	_, original := loadExample(t)
	withoutStartID := bytes.Replace(original, []byte(`    "startId": "hallVisit",`+"\n"), []byte(``), 1)
	if bytes.Equal(withoutStartID, original) {
		t.Fatal("fixture replacement did not apply")
	}
	_, err := Parse(withoutStartID)
	var parseErr *ParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("expected ParseError, got %v", err)
	}
	if parseErr.FieldPath != "story.startId" || !strings.Contains(parseErr.Message, "required") {
		t.Fatalf("unexpected error: %+v", parseErr)
	}
}

func TestParseRejectsWrongTypesAndUnknownFields(t *testing.T) {
	_, original := loadExample(t)
	cases := []struct {
		name string
		old  string
		new  string
		want string
	}{
		{"wrong bool", `"initial": false`, `"initial": "false"`, ""},
		{"wrong number", `"x": 0`, `"x": "0"`, "scenes[0].graph.nodes[0].x"},
		{"wrong string", `"name": "Locked Door"`, `"name": 123`, "name"},
		{"wrong array", `"assets": []`, `"assets": {}`, "assets"},
		{"non-integer dimension", `"width": 1920`, `"width": 1920.5`, "resolution.width"},
		{"unknown field", `"kind": "enter",`, `"kind": "enter", "extra": 1,`, "extra"},
		{"unknown root field", `"schemaVersion": 1,`, `"schemaVersion": 1, "extra": true,`, "extra"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := bytes.Replace(original, []byte(tc.old), []byte(tc.new), 1)
			if bytes.Equal(input, original) {
				t.Fatalf("fixture replacement did not apply")
			}
			_, err := Parse(input)
			if tc.want == "" {
				// `initial` is a generic literal; Parse accepts the string and
				// validation rejects the type mismatch.
				p, err := Parse(input)
				if err != nil {
					t.Fatalf("parse generic literal: %v", err)
				}
				if findDiag(Validate(p, ModeDraft), "invalid_value") == nil {
					t.Fatalf("expected invalid_value diagnostic, got %+v", Validate(p, ModeDraft))
				}
				return
			}
			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("expected ParseError, got %v", err)
			}
			if !strings.Contains(parseErr.FieldPath, tc.want) {
				t.Fatalf("expected field path containing %q, got %q (%s)", tc.want, parseErr.FieldPath, parseErr.Message)
			}
		})
	}
}

func TestParseRejectsOversizedAndDeepInput(t *testing.T) {
	deep := strings.Repeat("[", MaxJSONDepth+1) + strings.Repeat("]", MaxJSONDepth+1)
	if _, err := Parse([]byte(deep)); err == nil || !strings.Contains(err.Error(), "nesting") {
		t.Fatalf("expected depth error, got %v", err)
	}
	oversized := bytes.Repeat([]byte(" "), MaxProjectBytes+1)
	if _, err := Parse(oversized); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("expected size error, got %v", err)
	}
}

func TestDecodeText(t *testing.T) {
	segments, err := DecodeText("Hello {name}, {{literal}} {count}!")
	if err != nil {
		t.Fatalf("decode text: %v", err)
	}
	want := []TextSegment{
		{Literal: "Hello "},
		{Placeholder: "name"},
		{Literal: ", {literal} "},
		{Placeholder: "count"},
		{Literal: "!"},
	}
	if !reflect.DeepEqual(segments, want) {
		t.Fatalf("segments mismatch:\nwant %#v\ngot  %#v", want, segments)
	}

	for _, bad := range []string{"unclosed {name", "unmatched }", "empty {}", "nested {a{b}}"} {
		if _, err := DecodeText(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}
