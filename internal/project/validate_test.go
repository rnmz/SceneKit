package project

import (
	"strings"
	"testing"
)

func findDiag(diags []Diagnostic, code string) *Diagnostic {
	for i := range diags {
		if diags[i].Code == code {
			return &diags[i]
		}
	}
	return nil
}

func TestValidateDuplicateID(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Graph.Nodes[1].ID = "begin" // duplicate enter node id
	diags := Validate(p, ModeDraft)
	d := findDiag(diags, "duplicate_id")
	if d == nil {
		t.Fatalf("expected duplicate_id diagnostic, got %+v", diags)
	}
	if d.Severity != SeverityError || !strings.Contains(d.FieldPath, "nodes[1].id") {
		t.Fatalf("unexpected diagnostic: %+v", d)
	}
}

func TestValidateDanglingReferences(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Graph.Edges[0].To = "missing-node"
	diags := Validate(p, ModeDraft)
	d := findDiag(diags, "dangling_reference")
	if d == nil || d.FieldPath != "scenes[0].graph.edges[0].to" {
		t.Fatalf("expected dangling edge diagnostic, got %+v", diags)
	}

	p2, _ := loadExample(t)
	p2.Story.StartID = "missing-visit"
	if d := findDiag(Validate(p2, ModeDraft), "dangling_reference"); d == nil || d.FieldPath != "story.startId" {
		t.Fatalf("expected dangling start diagnostic, got %+v", Validate(p2, ModeDraft))
	}

	p3, _ := loadExample(t)
	p3.Story.Nodes[0].Data["sceneId"] = "missing-scene"
	if d := findDiag(Validate(p3, ModeDraft), "dangling_reference"); d == nil || d.EntityID != "hallVisit" {
		t.Fatalf("expected dangling visit diagnostic, got %+v", Validate(p3, ModeDraft))
	}
}

func TestValidateUnknownNodeKind(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Graph.Nodes[1].Kind = "teleport"
	diags := Validate(p, ModeDraft)
	d := findDiag(diags, "unknown_node_kind")
	if d == nil || d.EntityID != "pick" {
		t.Fatalf("expected unknown_node_kind, got %+v", diags)
	}
}

func TestValidateLiteralTypeMismatch(t *testing.T) {
	p, _ := loadExample(t)
	p.Variables[0].Initial = "false"
	if d := findDiag(Validate(p, ModeDraft), "invalid_value"); d == nil || d.FieldPath != "variables[0].initial" {
		t.Fatalf("expected initial value diagnostic, got %+v", Validate(p, ModeDraft))
	}

	p2, _ := loadExample(t)
	p2.Scenes[0].Graph.Nodes[2].Data["value"] = "yes" // set boolean var to string
	if d := findDiag(Validate(p2, ModeDraft), "invalid_value"); d == nil || d.EntityID != "acquire" {
		t.Fatalf("expected modify value diagnostic, got %+v", Validate(p2, ModeDraft))
	}

	p3, _ := loadExample(t)
	p3.Scenes[0].Graph.Nodes[2].Data["operation"] = "divide"
	if d := findDiag(Validate(p3, ModeDraft), "invalid_value"); d == nil || !strings.Contains(d.Message, "number variable") {
		t.Fatalf("expected arithmetic type diagnostic, got %+v", Validate(p3, ModeDraft))
	}
}

func TestValidatePlaceholders(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Graph.Nodes = append(p.Scenes[0].Graph.Nodes, Node{
		ID:   "line",
		Kind: NodeNarration,
		Data: map[string]any{"text": "Hello {hasKey} and {missing}."},
	})
	diags := Validate(p, ModeDraft)
	d := findDiag(diags, "unknown_placeholder")
	if d == nil || !strings.Contains(d.Message, "{missing}") {
		t.Fatalf("expected unknown placeholder diagnostic, got %+v", diags)
	}
	if strings.Contains(findDiag(diags, "unknown_placeholder").Message, "hasKey") {
		t.Fatalf("known variable should not be reported: %+v", d)
	}
}

func TestValidateShadowedSceneVariable(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Variables = []Variable{{ID: "sceneKey", Name: "hasKey", Type: TypeBoolean, Initial: false}}
	if d := findDiag(Validate(p, ModeDraft), "shadowed_variable"); d == nil {
		t.Fatalf("expected shadowed_variable diagnostic, got %+v", Validate(p, ModeDraft))
	}
}

func TestValidateDraftWarningsEscalateInPlay(t *testing.T) {
	p, _ := loadExample(t)
	// Remove enter -> choice connection.
	p.Scenes[0].Graph.Edges = p.Scenes[0].Graph.Edges[1:]

	draft := Validate(p, ModeDraft)
	d := findDiag(draft, "missing_output")
	if d == nil || d.Severity != SeverityWarning {
		t.Fatalf("expected draft warning, got %+v", draft)
	}
	play := Validate(p, ModePlay)
	d = findDiag(play, "missing_output")
	if d == nil || d.Severity != SeverityError {
		t.Fatalf("expected play error, got %+v", play)
	}
}

func TestValidateDraftDiagnostics(t *testing.T) {
	p, _ := loadExample(t)
	p.Story.StartID = ""
	p.Scenes[0].Graph.Nodes = append(p.Scenes[0].Graph.Nodes, Node{
		ID:   "block",
		Kind: NodeDialogueBlock,
		Data: map[string]any{"lines": []any{}},
	})
	p.Scenes[0].Elements = append(p.Scenes[0].Elements, Element{
		ID: "img", Kind: ElementImage, Name: "Portrait", Width: 100, Height: 100, Opacity: 1,
		Props: map[string]any{"fit": "contain"},
	})
	diags := Validate(p, ModeDraft)
	for _, code := range []string{"missing_start", "empty_dialogue_block", "unassigned_media"} {
		d := findDiag(diags, code)
		if d == nil || d.Severity != SeverityWarning {
			t.Fatalf("expected draft warning %s, got %+v", code, diags)
		}
	}
	for _, code := range []string{"missing_start", "empty_dialogue_block", "unassigned_media"} {
		d := findDiag(Validate(p, ModePlay), code)
		if d == nil || d.Severity != SeverityError {
			t.Fatalf("expected play error %s, got %+v", code, Validate(p, ModePlay))
		}
	}
}

func TestValidateChoiceOptionIDsAndFallback(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Graph.Nodes[1].Data["options"] = []any{
		map[string]any{"id": "take", "text": "Take the key"},
		map[string]any{"id": "take", "text": "Take it again"},
	}
	if d := findDiag(Validate(p, ModeDraft), "duplicate_id"); d == nil {
		t.Fatalf("expected duplicate option id, got %+v", Validate(p, ModeDraft))
	}

	p2, _ := loadExample(t)
	condition := map[string]any{
		"mode": "all",
		"rules": []any{
			map[string]any{"variableId": "key", "op": "==", "value": true},
		},
	}
	p2.Scenes[0].Graph.Nodes[1].Data["options"] = []any{
		map[string]any{"id": "take", "text": "Take the key", "condition": condition},
		map[string]any{"id": "leave", "text": "Leave it", "condition": condition},
	}
	diags := Validate(p2, ModeDraft)
	d := findDiag(diags, "choice_no_fallback")
	if d == nil || d.Severity != SeverityWarning {
		t.Fatalf("expected choice fallback warning, got %+v", diags)
	}
	d = findDiag(Validate(p2, ModePlay), "choice_no_fallback")
	if d == nil || d.Severity != SeverityError {
		t.Fatalf("expected choice fallback play error, got %+v", Validate(p2, ModePlay))
	}
}

func TestValidateEdgePortsAndCardinality(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Graph.Edges[0].Port = "wrong"
	diags := Validate(p, ModeDraft)
	if d := findDiag(diags, "invalid_edge"); d == nil || !strings.Contains(d.Message, "no output port") {
		t.Fatalf("expected invalid port diagnostic, got %+v", diags)
	}

	p2, _ := loadExample(t)
	// Second edge from the same output port.
	p2.Scenes[0].Graph.Edges[3].From = "pick"
	p2.Scenes[0].Graph.Edges[3].Port = "leave"
	p2.Scenes[0].Graph.Edges[3].To = "unlock"
	diags = Validate(p2, ModeDraft)
	if d := findDiag(diags, "invalid_edge"); d == nil || !strings.Contains(d.Message, "already connected") {
		t.Fatalf("expected output cardinality diagnostic, got %+v", diags)
	}

	p3, _ := loadExample(t)
	// Edge into a root node.
	p3.Scenes[0].Graph.Edges[0].To = "begin"
	diags = Validate(p3, ModeDraft)
	if d := findDiag(diags, "invalid_edge"); d == nil || !strings.Contains(d.Message, "root") {
		t.Fatalf("expected root input diagnostic, got %+v", diags)
	}
}

func TestValidateSceneRootsAndClickTargets(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Graph.Nodes = append(p.Scenes[0].Graph.Nodes, Node{
		ID: "enter2", Kind: NodeEnter, Data: map[string]any{},
	})
	if d := findDiag(Validate(p, ModeDraft), "multiple_enter_roots"); d == nil {
		t.Fatalf("expected multiple_enter_roots, got %+v", Validate(p, ModeDraft))
	}

	p2, _ := loadExample(t)
	p2.Scenes[0].Elements = []Element{{ID: "btn", Kind: ElementButton, Name: "Button", Width: 100, Height: 40, Opacity: 1, Props: map[string]any{"label": "Go", "background": "#112233", "color": "#FFFFFF"}}}
	p2.Scenes[0].Graph.Nodes = append(p2.Scenes[0].Graph.Nodes,
		Node{ID: "c1", Kind: NodeClick, Data: map[string]any{"elementId": "btn"}},
		Node{ID: "c2", Kind: NodeClick, Data: map[string]any{"elementId": "btn"}},
	)
	if d := findDiag(Validate(p2, ModeDraft), "duplicate_click_target"); d == nil {
		t.Fatalf("expected duplicate_click_target, got %+v", Validate(p2, ModeDraft))
	}
}

func TestValidateElementProps(t *testing.T) {
	p, _ := loadExample(t)
	p.Scenes[0].Elements = []Element{{
		ID: "title", Kind: ElementText, Name: "Title", X: 10, Y: 10, Width: 400, Height: 80, Visible: true, Opacity: 1,
		Props: map[string]any{"text": "Hello {unknown}", "fontSize": 0, "color": "red"},
	}}
	diags := Validate(p, ModeDraft)
	for _, code := range []string{"invalid_element_props", "unknown_placeholder"} {
		if findDiag(diags, code) == nil {
			t.Fatalf("expected %s diagnostic, got %+v", code, diags)
		}
	}
}

func TestValidateAssetRules(t *testing.T) {
	p, _ := loadExample(t)
	p.Assets = []Asset{
		{ID: "pic", Name: "Pic", Kind: AssetImage, Path: "../escape.png", Mime: "image/png", SizeBytes: 10},
		{ID: "snd", Name: "Snd", Kind: AssetAudio, Path: "assets/images/wrong.wav", Mime: "audio/wav", SizeBytes: 10},
	}
	diags := Validate(p, ModeDraft)
	count := 0
	for _, d := range diags {
		if d.Code == "invalid_path" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("expected two invalid_path diagnostics, got %+v", diags)
	}
}

func TestValidateDialogueStyleAndFontAssets(t *testing.T) {
	legacy, _ := loadExample(t)
	p, err := MigrateToV2(legacy)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	p.Assets = []Asset{
		{ID: "box", Name: "Dialogue box", Kind: AssetImage, Path: "assets/images/box.png", Mime: "image/png", SizeBytes: 10},
		{ID: "font", Name: "Story font", Kind: AssetFont, Path: "assets/fonts/story.ttf", Mime: "font/ttf", SizeBytes: 20},
	}
	p.DialogueStyle = &DialogueStyle{
		X: 115, Y: 734, Width: 1690, Height: 281, Opacity: 0.96, Visible: true,
		BoxAssetID: "box", FontAssetID: "font", Entrance: EntranceRise, DurationMs: 450,
	}
	if diags := Validate(p, ModeDraft); len(diags) != 0 {
		t.Fatalf("expected valid dialogue style, got %+v", diags)
	}
	encoded, err := Encode(p)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !strings.Contains(string(encoded), `"dialogueStyle"`) || !strings.Contains(string(encoded), `"boxAssetId": "box"`) ||
		!strings.Contains(string(encoded), `"fontAssetId": "font"`) || !strings.Contains(string(encoded), `"durationMs": 450`) {
		t.Fatalf("encoded project is missing dialogue style:\n%s", encoded)
	}
	reopened, err := Parse(encoded)
	if err != nil {
		t.Fatalf("reparse: %v", err)
	}
	if reopened.DialogueStyle == nil || *reopened.DialogueStyle != *p.DialogueStyle {
		t.Fatalf("dialogue style did not round trip: %+v", reopened.DialogueStyle)
	}

	// Absent dialogueStyle stays absent after a v2 round trip.
	plain, _ := MigrateToV2(legacy)
	plainBytes, err := Encode(plain)
	if err != nil {
		t.Fatalf("encode plain: %v", err)
	}
	if strings.Contains(string(plainBytes), `"dialogueStyle"`) {
		t.Fatalf("project without custom dialogue style should not gain a dialogueStyle field")
	}
	plainReopened, err := Parse(plainBytes)
	if err != nil {
		t.Fatalf("reparse plain: %v", err)
	}
	if plainReopened.DialogueStyle != nil {
		t.Fatalf("absent dialogueStyle should remain nil")
	}
	effective := EffectiveDialogueStyle(*plainReopened)
	if effective != DefaultDialogueStyle(plainReopened.Resolution) || effective.Entrance != EntranceRise || effective.Visible != true {
		t.Fatalf("unexpected default dialogue style: %+v", effective)
	}
}

func TestParseDialogueStyleDefaults(t *testing.T) {
	legacy, _ := loadExample(t)
	p, err := MigrateToV2(legacy)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	data, err := Encode(p)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	withStyle := strings.Replace(string(data), `"schemaVersion": 2,`, `"schemaVersion": 2, "dialogueStyle": {"entrance": "fade"},`, 1)
	parsed, err := Parse([]byte(withStyle))
	if err != nil {
		t.Fatalf("parse partial dialogueStyle: %v", err)
	}
	if parsed.DialogueStyle == nil {
		t.Fatalf("expected dialogueStyle")
	}
	defaults := DefaultDialogueStyle(parsed.Resolution)
	if parsed.DialogueStyle.Entrance != EntranceFade || parsed.DialogueStyle.DurationMs != defaults.DurationMs ||
		parsed.DialogueStyle.X != defaults.X || parsed.DialogueStyle.Width != defaults.Width || parsed.DialogueStyle.Opacity != defaults.Opacity {
		t.Fatalf("partial dialogueStyle did not inherit defaults: %+v", *parsed.DialogueStyle)
	}
}

func TestValidateDialogueStyleRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name  string
		style DialogueStyle
		code  string
	}{
		{"bad entrance", DialogueStyle{X: 0, Y: 0, Width: 100, Height: 100, Opacity: 1, Visible: true, Entrance: "wobble", DurationMs: 450}, "invalid_field"},
		{"short duration", DialogueStyle{X: 0, Y: 0, Width: 100, Height: 100, Opacity: 1, Visible: true, Entrance: EntranceFade, DurationMs: 50}, "invalid_field"},
		{"long duration", DialogueStyle{X: 0, Y: 0, Width: 100, Height: 100, Opacity: 1, Visible: true, Entrance: EntranceFade, DurationMs: 5000}, "invalid_field"},
		{"zero width", DialogueStyle{X: 0, Y: 0, Width: 0, Height: 100, Opacity: 1, Visible: true, Entrance: EntranceFade, DurationMs: 450}, "invalid_field"},
		{"opacity", DialogueStyle{X: 0, Y: 0, Width: 100, Height: 100, Opacity: 1.5, Visible: true, Entrance: EntranceFade, DurationMs: 450}, "invalid_field"},
		{"unknown box", DialogueStyle{X: 0, Y: 0, Width: 100, Height: 100, Opacity: 1, Visible: true, Entrance: EntranceFade, DurationMs: 450, BoxAssetID: "missing"}, "dangling_reference"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			legacy, _ := loadExample(t)
			p, err := MigrateToV2(legacy)
			if err != nil {
				t.Fatalf("migrate: %v", err)
			}
			style := tc.style
			p.DialogueStyle = &style
			if d := findDiag(Validate(p, ModeDraft), tc.code); d == nil {
				t.Fatalf("expected %s diagnostic, got %+v", tc.code, Validate(p, ModeDraft))
			}
		})
	}

	legacy, _ := loadExample(t)
	p, _ := MigrateToV2(legacy)
	p.Assets = []Asset{
		{ID: "pic", Name: "Pic", Kind: AssetImage, Path: "assets/images/pic.png", Mime: "image/png", SizeBytes: 10},
		{ID: "font", Name: "Font", Kind: AssetFont, Path: "assets/fonts/font.otf", Mime: "font/ttf", SizeBytes: 10},
		{ID: "badfont", Name: "Bad font", Kind: AssetFont, Path: "assets/fonts/bad.ttf", Mime: "image/png", SizeBytes: 10},
	}
	p.DialogueStyle = &DialogueStyle{X: 0, Y: 0, Width: 100, Height: 100, Opacity: 1, Visible: true, Entrance: EntranceFade, DurationMs: 450, FontAssetID: "pic"}
	diags := Validate(p, ModeDraft)
	if findDiag(diags, "invalid_path") == nil {
		t.Fatalf("expected invalid_path for non-ttf font, got %+v", diags)
	}
	if findDiag(diags, "invalid_mime") == nil {
		t.Fatalf("expected invalid_mime for mismatched font mime, got %+v", diags)
	}
	if findDiag(diags, "invalid_reference") == nil {
		t.Fatalf("expected invalid_reference for image used as font, got %+v", diags)
	}
}

func TestV1RejectsFontAssetsAndDialogueStyle(t *testing.T) {
	p, _ := loadExample(t)
	p.Assets = append(p.Assets, Asset{ID: "font", Name: "Font", Kind: AssetFont, Path: "assets/fonts/font.ttf", Mime: "font/ttf", SizeBytes: 10})
	p.DialogueStyle = &DialogueStyle{X: 0, Y: 0, Width: 100, Height: 100, Opacity: 1, Visible: true, Entrance: EntranceFade, DurationMs: 450}
	diags := Validate(p, ModeDraft)
	if findDiag(diags, "invalid_asset_kind") == nil {
		t.Fatalf("expected v1 font asset rejection, got %+v", diags)
	}
	if findDiag(diags, "invalid_field") == nil {
		t.Fatalf("expected v1 dialogueStyle rejection, got %+v", diags)
	}
}

func TestV2VariablesAndMigration(t *testing.T) {
	legacy, _ := loadExample(t)
	original := legacy.Variables[0]
	migrated, err := MigrateToV2(legacy)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if legacy.SchemaVersion != SchemaVersionV1 || legacy.Variables[0].Type != TypeBoolean {
		t.Fatalf("migration mutated the source project: %+v", legacy.Variables[0])
	}
	if migrated.SchemaVersion != SchemaVersionV2 || migrated.Variables[0].Type != TypeBool || migrated.Variables[0].Initial != false {
		t.Fatalf("unexpected migrated variable: %+v", migrated.Variables[0])
	}
	if original.Type != TypeBoolean {
		t.Fatalf("original variable changed")
	}
	if diags := Validate(migrated, ModePlay); len(diags) != 0 {
		t.Fatalf("migrated LockedDoor should be valid in play mode, got %+v", diags)
	}
	encoded, err := Encode(migrated)
	if err != nil {
		t.Fatalf("encode migrated: %v", err)
	}
	reopened, err := Parse(encoded)
	if err != nil {
		t.Fatalf("reparse migrated: %v", err)
	}
	if reopened.SchemaVersion != SchemaVersionV2 || reopened.Variables[0].Type != TypeBool {
		t.Fatalf("migrated project did not round trip: %+v", reopened.Variables[0])
	}

	// Integral legacy numbers migrate to bounded integers.
	numeric, _ := loadExample(t)
	legacyMin, legacyMax := int64(-50), int64(50)
	_ = legacyMin
	_ = legacyMax
	numeric.Variables = append(numeric.Variables, Variable{ID: "count", Name: "count", Type: TypeNumber, Initial: float64(3)})
	converted, err := MigrateToV2(numeric)
	if err != nil {
		t.Fatalf("migrate numeric: %v", err)
	}
	count := converted.Variables[1]
	if count.Type != TypeInteger || count.Initial != int64(3) || count.Min == nil || count.Max == nil ||
		*count.Min != MinSafeInteger || *count.Max != MaxSafeInteger {
		t.Fatalf("unexpected migrated integer variable: %+v", count)
	}
	if diags := Validate(converted, ModeDraft); len(diags) != 0 {
		t.Fatalf("migrated integer project should validate, got %+v", diags)
	}

	// Fractional numbers are rejected without mutating the source.
	fractional, _ := loadExample(t)
	fractional.Variables = append(fractional.Variables, Variable{ID: "ratio", Name: "ratio", Type: TypeNumber, Initial: 1.5})
	before, _ := Encode(fractional)
	if _, err := MigrateToV2(fractional); err == nil {
		t.Fatalf("expected fractional migration rejection")
	} else if migErr, ok := err.(*MigrationError); !ok || !strings.Contains(migErr.Message, "fractional") || migErr.FieldPath != "variables[1].initial" {
		t.Fatalf("unexpected migration error: %v", err)
	}
	after, _ := Encode(fractional)
	if string(before) != string(after) {
		t.Fatalf("fractional migration mutated the source project")
	}
}

func TestV2VariableRoundTrip(t *testing.T) {
	legacy, _ := loadExample(t)
	p, err := MigrateToV2(legacy)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	min, max := int64(0), int64(100)
	p.Variables = []Variable{
		{ID: "affinity", Name: "affinity", Type: TypeInteger, Min: &min, Max: &max, Initial: int64(50)},
		{ID: "route", Name: "route", Type: TypeString, Initial: "stay"},
		{ID: "trusted", Name: "trusted", Type: TypeBool, Initial: true},
	}
	// Keep the migrated LockedDoor script consistent with the new variables.
	for i := range p.Scenes[0].Graph.Nodes {
		node := &p.Scenes[0].Graph.Nodes[i]
		switch node.Kind {
		case NodeModify:
			node.Data = map[string]any{"variableId": "trusted", "operation": "toggle"}
		case NodeBranch:
			node.Data = map[string]any{"condition": map[string]any{
				"mode":  "all",
				"rules": []any{map[string]any{"variableId": "trusted", "op": "==", "value": true}},
			}}
		}
	}
	if diags := Validate(p, ModePlay); len(diags) != 0 {
		t.Fatalf("expected valid v2 variables, got %+v", diags)
	}
	encoded, err := Encode(p)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	reopened, err := Parse(encoded)
	if err != nil {
		t.Fatalf("reparse: %v", err)
	}
	if len(reopened.Variables) != 3 {
		t.Fatalf("expected three variables, got %+v", reopened.Variables)
	}
	affinity := reopened.Variables[0]
	if affinity.Type != TypeInteger || affinity.Min == nil || *affinity.Min != 0 || affinity.Max == nil || *affinity.Max != 100 || affinity.Initial != int64(50) {
		t.Fatalf("integer variable did not round trip: %+v", affinity)
	}
	if reopened.Variables[1].Type != TypeString || reopened.Variables[1].Initial != "stay" {
		t.Fatalf("string variable did not round trip: %+v", reopened.Variables[1])
	}
	if reopened.Variables[2].Type != TypeBool || reopened.Variables[2].Initial != true {
		t.Fatalf("bool variable did not round trip: %+v", reopened.Variables[2])
	}

	// Out-of-range initial values and fractional literals are rejected.
	bad := *p
	bad.Variables = append([]Variable{}, p.Variables...)
	bad.Variables[0].Initial = int64(150)
	if findDiag(Validate(&bad, ModeDraft), "invalid_value") == nil {
		t.Fatalf("expected out-of-range initial value diagnostic")
	}
	fractional := *p
	fractional.Variables = append([]Variable{}, p.Variables...)
	fractional.Variables[0].Initial = 1.5
	if findDiag(Validate(&fractional, ModeDraft), "invalid_value") == nil {
		t.Fatalf("expected fractional integer diagnostic")
	}
}

func TestValidateDiagnosticsAreDeterministic(t *testing.T) {
	p, _ := loadExample(t)
	p.Story.StartID = ""
	p.Scenes[0].Graph.Edges = p.Scenes[0].Graph.Edges[1:]
	first := Validate(p, ModeDraft)
	for i := 0; i < 20; i++ {
		next := Validate(p, ModeDraft)
		if len(first) != len(next) {
			t.Fatalf("diagnostic count changed")
		}
		for j := range first {
			if first[j] != next[j] {
				t.Fatalf("diagnostic order changed: %+v vs %+v", first[j], next[j])
			}
		}
	}
}
