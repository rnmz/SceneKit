package project

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ParseError reports malformed or structurally invalid project JSON. FieldPath
// uses dot/bracket notation such as scenes[0].graph.nodes[2].data.kind.
type ParseError struct {
	UnsupportedVersion bool
	FieldPath          string
	Message            string
}

func (e *ParseError) Error() string {
	if e.FieldPath == "" {
		return e.Message
	}
	return e.FieldPath + ": " + e.Message
}

func errAt(path, format string, args ...any) *ParseError {
	return &ParseError{FieldPath: path, Message: fmt.Sprintf(format, args...)}
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func indexPath(path string, i int) string {
	return fmt.Sprintf("%s[%d]", path, i)
}

// Parse strictly decodes project JSON. It rejects unknown fields, null values in
// required fields, wrong JSON types, non-finite or non-integer numbers where
// integers are required, unsupported schema versions and oversized inputs. It
// does not perform semantic validation; call Validate for that.
func Parse(data []byte) (*Project, error) {
	if len(data) == 0 {
		return nil, errAt("", "project file is empty")
	}
	if len(data) > MaxProjectBytes {
		return nil, errAt("", "project file exceeds the %d byte limit", MaxProjectBytes)
	}
	if err := checkDepth(data, MaxJSONDepth); err != nil {
		return nil, err
	}
	root, err := parseObject(data, "")
	if err != nil {
		return nil, err
	}
	versionRaw, err := root.req("schemaVersion", "")
	if err != nil {
		return nil, err
	}
	version, err := parseInteger(versionRaw, "schemaVersion")
	if err != nil {
		return nil, err
	}
	if version != SchemaVersionV1 && version != SchemaVersionV2 {
		return nil, &ParseError{
			UnsupportedVersion: true,
			FieldPath:          "schemaVersion",
			Message:            fmt.Sprintf("unsupported project schema version %d; this app supports versions %d and %d", version, SchemaVersionV1, SchemaVersionV2),
		}
	}
	allowed := []string{"schemaVersion", "id", "name", "resolution", "assets", "variables", "scenes", "story"}
	if version == SchemaVersionV2 {
		allowed = append(allowed, "dialogueStyle")
	}
	if err := root.checkAllowed("", allowed...); err != nil {
		return nil, err
	}

	versionNumber := int(version)
	p := &Project{SchemaVersion: versionNumber}
	if p.ID, err = root.reqString("id", ""); err != nil {
		return nil, err
	}
	if p.Name, err = root.reqString("name", ""); err != nil {
		return nil, err
	}
	if p.Resolution, err = parseResolutionField(root, "resolution", ""); err != nil {
		return nil, err
	}
	if p.Assets, err = parseArrayField(root, "assets", "", parseAsset); err != nil {
		return nil, err
	}
	if p.Variables, err = parseArrayField(root, "variables", "", func(raw json.RawMessage, path string) (Variable, error) {
		return parseVariable(raw, path, versionNumber)
	}); err != nil {
		return nil, err
	}
	if p.Scenes, err = parseArrayField(root, "scenes", "", func(raw json.RawMessage, path string) (Scene, error) {
		return parseScene(raw, path, versionNumber, p.Resolution)
	}); err != nil {
		return nil, err
	}
	storyRaw, err := root.req("story", "")
	if err != nil {
		return nil, err
	}
	if p.Story, err = parseStory(storyRaw, "story"); err != nil {
		return nil, err
	}
	if version == SchemaVersionV2 {
		dialogueRaw, present, err := root.opt("dialogueStyle", "")
		if err != nil {
			return nil, err
		}
		if present {
			style, err := parseDialogueStyle(dialogueRaw, "dialogueStyle", p.Resolution)
			if err != nil {
				return nil, err
			}
			p.DialogueStyle = &style
		}
	}
	return p, nil
}

// Encode serializes a project deterministically as indented UTF-8 JSON with a
// trailing newline. Required collections are emitted as arrays even when empty.
func Encode(p *Project) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("project is nil")
	}
	normalizeCollections(p)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func normalizeCollections(p *Project) {
	if p.Assets == nil {
		p.Assets = []Asset{}
	}
	if p.Variables == nil {
		p.Variables = []Variable{}
	}
	if p.Scenes == nil {
		p.Scenes = []Scene{}
	}
	for i := range p.Scenes {
		s := &p.Scenes[i]
		if s.Variables == nil {
			s.Variables = []Variable{}
		}
		if s.Elements == nil {
			s.Elements = []Element{}
		}
		if s.Exits == nil {
			s.Exits = []Exit{}
		}
		if s.Graph.Nodes == nil {
			s.Graph.Nodes = []Node{}
		}
		if s.Graph.Edges == nil {
			s.Graph.Edges = []Edge{}
		}
		for j := range s.Elements {
			if s.Elements[j].Props == nil {
				s.Elements[j].Props = map[string]any{}
			}
		}
		for j := range s.Graph.Nodes {
			if s.Graph.Nodes[j].Data == nil {
				s.Graph.Nodes[j].Data = map[string]any{}
			}
		}
	}
	if p.Story.Nodes == nil {
		p.Story.Nodes = []Node{}
	}
	if p.Story.Edges == nil {
		p.Story.Edges = []Edge{}
	}
	for i := range p.Story.Nodes {
		if p.Story.Nodes[i].Data == nil {
			p.Story.Nodes[i].Data = map[string]any{}
		}
	}
}

// checkDepth bounds nesting before encoding/json processes the document.
func checkDepth(data []byte, max int) error {
	depth := 0
	inString := false
	escaped := false
	for _, b := range data {
		if inString {
			if escaped {
				escaped = false
				continue
			}
			switch b {
			case '\\':
				escaped = true
			case '"':
				inString = false
			}
			continue
		}
		switch b {
		case '"':
			inString = true
		case '{', '[':
			depth++
			if depth > max {
				return errAt("", "JSON nesting exceeds the depth limit of %d", max)
			}
		case '}', ']':
			if depth > 0 {
				depth--
			}
		}
	}
	return nil
}

type object map[string]json.RawMessage

func parseObject(raw json.RawMessage, path string) (object, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, errAt(path, "must be an object")
	}
	var obj object
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil, errAt(path, "must be an object")
	}
	if len(obj) > MaxCollectionItems {
		return nil, errAt(path, "has too many fields (limit %d)", MaxCollectionItems)
	}
	return obj, nil
}

func sortedKeys(o object) []string {
	keys := make([]string, 0, len(o))
	for k := range o {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (o object) checkAllowed(path string, allowed ...string) error {
	for _, key := range sortedKeys(o) {
		found := false
		for _, a := range allowed {
			if key == a {
				found = true
				break
			}
		}
		if !found {
			return errAt(join(path, key), "unknown field")
		}
	}
	return nil
}

func (o object) req(name, path string) (json.RawMessage, error) {
	raw, ok := o[name]
	if !ok {
		return nil, errAt(join(path, name), "is required")
	}
	if isNull(raw) {
		return nil, errAt(join(path, name), "must not be null")
	}
	return raw, nil
}

func (o object) opt(name, path string) (json.RawMessage, bool, error) {
	raw, ok := o[name]
	if !ok {
		return nil, false, nil
	}
	if isNull(raw) {
		return nil, true, errAt(join(path, name), "must not be null")
	}
	return raw, true, nil
}

func (o object) reqString(name, path string) (string, error) {
	raw, err := o.req(name, path)
	if err != nil {
		return "", err
	}
	return parseString(raw, join(path, name))
}

func (o object) reqBool(name, path string) (bool, error) {
	raw, err := o.req(name, path)
	if err != nil {
		return false, err
	}
	return parseBool(raw, join(path, name))
}

func (o object) reqNumber(name, path string) (float64, error) {
	raw, err := o.req(name, path)
	if err != nil {
		return 0, err
	}
	return parseNumber(raw, join(path, name))
}

func (o object) reqInteger(name, path string) (int64, error) {
	raw, err := o.req(name, path)
	if err != nil {
		return 0, err
	}
	return parseInteger(raw, join(path, name))
}

func isNull(raw json.RawMessage) bool {
	return string(bytes.TrimSpace(raw)) == "null"
}

func parseString(raw json.RawMessage, path string) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return "", errAt(path, "must be a string")
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return "", errAt(path, "must be a string")
	}
	return s, nil
}

func parseBool(raw json.RawMessage, path string) (bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || (trimmed[0] != 't' && trimmed[0] != 'f') {
		return false, errAt(path, "must be a boolean")
	}
	var b bool
	if err := json.Unmarshal(trimmed, &b); err != nil {
		return false, errAt(path, "must be a boolean")
	}
	return b, nil
}

func parseNumber(raw json.RawMessage, path string) (float64, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || (trimmed[0] != '-' && (trimmed[0] < '0' || trimmed[0] > '9')) {
		return 0, errAt(path, "must be a number")
	}
	f, err := strconv.ParseFloat(string(trimmed), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, errAt(path, "must be a finite number")
	}
	return f, nil
}

func parseInteger(raw json.RawMessage, path string) (int64, error) {
	f, err := parseNumber(raw, path)
	if err != nil {
		return 0, err
	}
	if f != math.Trunc(f) {
		return 0, errAt(path, "must be an integer")
	}
	if f < float64(MinSafeInteger) || f > float64(MaxSafeInteger) {
		return 0, errAt(path, "is out of range")
	}
	return int64(f), nil
}

func parseArray(raw json.RawMessage, path string) ([]json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, errAt(path, "must be an array")
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, errAt(path, "must be an array")
	}
	if len(items) > MaxCollectionItems {
		return nil, errAt(path, "has too many items (limit %d)", MaxCollectionItems)
	}
	if items == nil {
		items = []json.RawMessage{}
	}
	return items, nil
}

func parseArrayField[T any](o object, name, path string, item func(json.RawMessage, string) (T, error)) ([]T, error) {
	raw, err := o.req(name, path)
	if err != nil {
		return nil, err
	}
	fieldPath := join(path, name)
	items, err := parseArray(raw, fieldPath)
	if err != nil {
		return nil, err
	}
	result := make([]T, 0, len(items))
	for i, itemRaw := range items {
		value, err := item(itemRaw, indexPath(fieldPath, i))
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

// parseAny decodes a generic JSON value used inside node data, element props and
// variable initial values. Null is rejected; objects and arrays are checked
// against the collection limit; numbers become float64.
func parseAny(raw json.RawMessage, path string) (any, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, errAt(path, "must be a value")
	}
	switch trimmed[0] {
	case '{':
		return parseDataMap(trimmed, path)
	case '[':
		items, err := parseArray(trimmed, path)
		if err != nil {
			return nil, err
		}
		values := make([]any, 0, len(items))
		for i, item := range items {
			value, err := parseAny(item, indexPath(path, i))
			if err != nil {
				return nil, err
			}
			values = append(values, value)
		}
		return values, nil
	case '"':
		return parseString(trimmed, path)
	case 't', 'f':
		return parseBool(trimmed, path)
	case 'n':
		return nil, errAt(path, "must not be null")
	default:
		return parseNumber(trimmed, path)
	}
}

func parseDataMap(raw json.RawMessage, path string) (map[string]any, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return nil, err
	}
	result := make(map[string]any, len(obj))
	for _, key := range sortedKeys(obj) {
		value, err := parseAny(obj[key], join(path, key))
		if err != nil {
			return nil, err
		}
		result[key] = value
	}
	return result, nil
}

func parseResolutionField(o object, name, path string) (Resolution, error) {
	raw, err := o.req(name, path)
	if err != nil {
		return Resolution{}, err
	}
	fieldPath := join(path, name)
	obj, err := parseObject(raw, fieldPath)
	if err != nil {
		return Resolution{}, err
	}
	if err := obj.checkAllowed(fieldPath, "width", "height"); err != nil {
		return Resolution{}, err
	}
	width, err := obj.reqInteger("width", fieldPath)
	if err != nil {
		return Resolution{}, err
	}
	height, err := obj.reqInteger("height", fieldPath)
	if err != nil {
		return Resolution{}, err
	}
	if width < math.MinInt32 || width > math.MaxInt32 {
		return Resolution{}, errAt(join(fieldPath, "width"), "is out of range")
	}
	if height < math.MinInt32 || height > math.MaxInt32 {
		return Resolution{}, errAt(join(fieldPath, "height"), "is out of range")
	}
	return Resolution{Width: int(width), Height: int(height)}, nil
}

func parseAsset(raw json.RawMessage, path string) (Asset, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Asset{}, err
	}
	if err := obj.checkAllowed(path, "id", "name", "kind", "path", "mime", "sizeBytes"); err != nil {
		return Asset{}, err
	}
	var a Asset
	if a.ID, err = obj.reqString("id", path); err != nil {
		return Asset{}, err
	}
	if a.Name, err = obj.reqString("name", path); err != nil {
		return Asset{}, err
	}
	if a.Kind, err = obj.reqString("kind", path); err != nil {
		return Asset{}, err
	}
	if a.Path, err = obj.reqString("path", path); err != nil {
		return Asset{}, err
	}
	if a.Mime, err = obj.reqString("mime", path); err != nil {
		return Asset{}, err
	}
	if a.SizeBytes, err = obj.reqInteger("sizeBytes", path); err != nil {
		return Asset{}, err
	}
	return a, nil
}

func parseVariable(raw json.RawMessage, path string, version int) (Variable, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Variable{}, err
	}
	allowed := []string{"id", "name", "type", "initial"}
	if version == SchemaVersionV2 {
		allowed = append(allowed, "min", "max")
	}
	if err := obj.checkAllowed(path, allowed...); err != nil {
		return Variable{}, err
	}
	var v Variable
	if v.ID, err = obj.reqString("id", path); err != nil {
		return Variable{}, err
	}
	if v.Name, err = obj.reqString("name", path); err != nil {
		return Variable{}, err
	}
	if v.Type, err = obj.reqString("type", path); err != nil {
		return Variable{}, err
	}
	if version == SchemaVersionV2 {
		if minRaw, present, err := obj.opt("min", path); err != nil {
			return Variable{}, err
		} else if present {
			minValue, err := parseInteger(minRaw, join(path, "min"))
			if err != nil {
				return Variable{}, err
			}
			v.Min = &minValue
		}
		if maxRaw, present, err := obj.opt("max", path); err != nil {
			return Variable{}, err
		} else if present {
			maxValue, err := parseInteger(maxRaw, join(path, "max"))
			if err != nil {
				return Variable{}, err
			}
			v.Max = &maxValue
		}
	}
	initialRaw, err := obj.req("initial", path)
	if err != nil {
		return Variable{}, err
	}
	if version == SchemaVersionV2 {
		switch v.Type {
		case TypeInteger:
			value, err := parseInteger(initialRaw, join(path, "initial"))
			if err != nil {
				return Variable{}, err
			}
			v.Initial = value
		case TypeBool:
			value, err := parseBool(initialRaw, join(path, "initial"))
			if err != nil {
				return Variable{}, err
			}
			v.Initial = value
		case TypeString:
			value, err := parseString(initialRaw, join(path, "initial"))
			if err != nil {
				return Variable{}, err
			}
			v.Initial = value
		default:
			if v.Initial, err = parseAny(initialRaw, join(path, "initial")); err != nil {
				return Variable{}, err
			}
		}
		return v, nil
	}
	if v.Initial, err = parseAny(initialRaw, join(path, "initial")); err != nil {
		return Variable{}, err
	}
	return v, nil
}

func parseScene(raw json.RawMessage, path string, version int, resolution Resolution) (Scene, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Scene{}, err
	}
	if err := obj.checkAllowed(path, "id", "name", "variables", "elements", "exits", "graph"); err != nil {
		return Scene{}, err
	}
	var s Scene
	if s.ID, err = obj.reqString("id", path); err != nil {
		return Scene{}, err
	}
	if s.Name, err = obj.reqString("name", path); err != nil {
		return Scene{}, err
	}
	if s.Variables, err = parseArrayField(obj, "variables", path, func(raw json.RawMessage, itemPath string) (Variable, error) {
		return parseVariable(raw, itemPath, version)
	}); err != nil {
		return Scene{}, err
	}
	if s.Elements, err = parseArrayField(obj, "elements", path, parseElement); err != nil {
		return Scene{}, err
	}
	if s.Exits, err = parseArrayField(obj, "exits", path, parseExit); err != nil {
		return Scene{}, err
	}
	graphRaw, err := obj.req("graph", path)
	if err != nil {
		return Scene{}, err
	}
	if s.Graph, err = parseGraph(graphRaw, join(path, "graph")); err != nil {
		return Scene{}, err
	}
	return s, nil
}

// parseDialogueStyle parses the optional v2 project dialogueStyle record.
// Omitted fields fall back to the built-in defaults for the canvas resolution.
func parseDialogueStyle(raw json.RawMessage, path string, resolution Resolution) (DialogueStyle, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return DialogueStyle{}, err
	}
	if err := obj.checkAllowed(path, "x", "y", "width", "height", "opacity", "visible", "boxAssetId", "fontAssetId", "entrance", "durationMs"); err != nil {
		return DialogueStyle{}, err
	}
	d := DefaultDialogueStyle(resolution)
	if rawX, present, err := obj.opt("x", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.X, err = parseNumber(rawX, join(path, "x")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawY, present, err := obj.opt("y", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.Y, err = parseNumber(rawY, join(path, "y")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawWidth, present, err := obj.opt("width", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.Width, err = parseNumber(rawWidth, join(path, "width")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawHeight, present, err := obj.opt("height", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.Height, err = parseNumber(rawHeight, join(path, "height")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawOpacity, present, err := obj.opt("opacity", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.Opacity, err = parseNumber(rawOpacity, join(path, "opacity")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawVisible, present, err := obj.opt("visible", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.Visible, err = parseBool(rawVisible, join(path, "visible")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawEntrance, present, err := obj.opt("entrance", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.Entrance, err = parseString(rawEntrance, join(path, "entrance")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawDuration, present, err := obj.opt("durationMs", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.DurationMs, err = parseInteger(rawDuration, join(path, "durationMs")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawBox, present, err := obj.opt("boxAssetId", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.BoxAssetID, err = parseString(rawBox, join(path, "boxAssetId")); err != nil {
			return DialogueStyle{}, err
		}
	}
	if rawFont, present, err := obj.opt("fontAssetId", path); err != nil {
		return DialogueStyle{}, err
	} else if present {
		if d.FontAssetID, err = parseString(rawFont, join(path, "fontAssetId")); err != nil {
			return DialogueStyle{}, err
		}
	}
	return d, nil
}

func parseExit(raw json.RawMessage, path string) (Exit, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Exit{}, err
	}
	if err := obj.checkAllowed(path, "id", "label"); err != nil {
		return Exit{}, err
	}
	var e Exit
	if e.ID, err = obj.reqString("id", path); err != nil {
		return Exit{}, err
	}
	if e.Label, err = obj.reqString("label", path); err != nil {
		return Exit{}, err
	}
	return e, nil
}

func parseElement(raw json.RawMessage, path string) (Element, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Element{}, err
	}
	if err := obj.checkAllowed(path, "id", "kind", "name", "x", "y", "width", "height", "visible", "locked", "opacity", "props"); err != nil {
		return Element{}, err
	}
	var e Element
	if e.ID, err = obj.reqString("id", path); err != nil {
		return Element{}, err
	}
	if e.Kind, err = obj.reqString("kind", path); err != nil {
		return Element{}, err
	}
	if e.Name, err = obj.reqString("name", path); err != nil {
		return Element{}, err
	}
	if e.X, err = obj.reqNumber("x", path); err != nil {
		return Element{}, err
	}
	if e.Y, err = obj.reqNumber("y", path); err != nil {
		return Element{}, err
	}
	if e.Width, err = obj.reqNumber("width", path); err != nil {
		return Element{}, err
	}
	if e.Height, err = obj.reqNumber("height", path); err != nil {
		return Element{}, err
	}
	if e.Visible, err = obj.reqBool("visible", path); err != nil {
		return Element{}, err
	}
	if e.Locked, err = obj.reqBool("locked", path); err != nil {
		return Element{}, err
	}
	if e.Opacity, err = obj.reqNumber("opacity", path); err != nil {
		return Element{}, err
	}
	propsRaw, err := obj.req("props", path)
	if err != nil {
		return Element{}, err
	}
	if e.Props, err = parseDataMap(propsRaw, join(path, "props")); err != nil {
		return Element{}, err
	}
	return e, nil
}

func parseGraph(raw json.RawMessage, path string) (Graph, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Graph{}, err
	}
	if err := obj.checkAllowed(path, "nodes", "edges"); err != nil {
		return Graph{}, err
	}
	var g Graph
	if g.Nodes, err = parseArrayField(obj, "nodes", path, parseNode); err != nil {
		return Graph{}, err
	}
	if g.Edges, err = parseArrayField(obj, "edges", path, parseEdge); err != nil {
		return Graph{}, err
	}
	return g, nil
}

func parseNode(raw json.RawMessage, path string) (Node, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Node{}, err
	}
	if err := obj.checkAllowed(path, "id", "kind", "x", "y", "data"); err != nil {
		return Node{}, err
	}
	var n Node
	if n.ID, err = obj.reqString("id", path); err != nil {
		return Node{}, err
	}
	if n.Kind, err = obj.reqString("kind", path); err != nil {
		return Node{}, err
	}
	if n.X, err = obj.reqNumber("x", path); err != nil {
		return Node{}, err
	}
	if n.Y, err = obj.reqNumber("y", path); err != nil {
		return Node{}, err
	}
	dataRaw, err := obj.req("data", path)
	if err != nil {
		return Node{}, err
	}
	if n.Data, err = parseDataMap(dataRaw, join(path, "data")); err != nil {
		return Node{}, err
	}
	return n, nil
}

func parseEdge(raw json.RawMessage, path string) (Edge, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Edge{}, err
	}
	if err := obj.checkAllowed(path, "id", "from", "port", "to"); err != nil {
		return Edge{}, err
	}
	var e Edge
	if e.ID, err = obj.reqString("id", path); err != nil {
		return Edge{}, err
	}
	if e.From, err = obj.reqString("from", path); err != nil {
		return Edge{}, err
	}
	if e.Port, err = obj.reqString("port", path); err != nil {
		return Edge{}, err
	}
	if e.To, err = obj.reqString("to", path); err != nil {
		return Edge{}, err
	}
	return e, nil
}

func parseStory(raw json.RawMessage, path string) (Story, error) {
	obj, err := parseObject(raw, path)
	if err != nil {
		return Story{}, err
	}
	if err := obj.checkAllowed(path, "startId", "nodes", "edges"); err != nil {
		return Story{}, err
	}
	var s Story
	if s.StartID, err = obj.reqString("startId", path); err != nil {
		return Story{}, err
	}
	if s.Nodes, err = parseArrayField(obj, "nodes", path, parseNode); err != nil {
		return Story{}, err
	}
	if s.Edges, err = parseArrayField(obj, "edges", path, parseEdge); err != nil {
		return Story{}, err
	}
	return s, nil
}

// DecodeText splits authored text into literal and {name} placeholder segments.
// Double braces escape braces. Malformed single braces are rejected.
func DecodeText(text string) ([]TextSegment, error) {
	var segments []TextSegment
	var literal strings.Builder
	flush := func() {
		if literal.Len() > 0 {
			segments = append(segments, TextSegment{Literal: literal.String()})
			literal.Reset()
		}
	}
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch r {
		case '{':
			if i+1 < len(runes) && runes[i+1] == '{' {
				literal.WriteRune('{')
				i++
				continue
			}
			flush()
			end := -1
			for j := i + 1; j < len(runes); j++ {
				if runes[j] == '{' {
					break
				}
				if runes[j] == '}' {
					end = j
					break
				}
			}
			if end < 0 {
				return nil, fmt.Errorf("unclosed placeholder at character %d; use {{ for a literal brace", i+1)
			}
			name := string(runes[i+1 : end])
			if strings.TrimSpace(name) == "" {
				return nil, fmt.Errorf("empty placeholder at character %d", i+1)
			}
			segments = append(segments, TextSegment{Placeholder: name})
			i = end
		case '}':
			if i+1 < len(runes) && runes[i+1] == '}' {
				literal.WriteRune('}')
				i++
				continue
			}
			return nil, fmt.Errorf("unmatched closing brace at character %d; use }} for a literal brace", i+1)
		default:
			literal.WriteRune(r)
		}
	}
	flush()
	return segments, nil
}

// TextSegment is either a literal run of text or a variable placeholder.
type TextSegment struct {
	Literal     string
	Placeholder string
}
