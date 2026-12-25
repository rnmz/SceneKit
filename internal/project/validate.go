package project

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

var colorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

type validator struct {
	version int
	mode    string
	diags   []Diagnostic
	idPaths map[string]string
}

func (v *validator) errorf(code, message, entityID, fieldPath string) {
	v.diags = append(v.diags, Diagnostic{
		Severity:  SeverityError,
		Code:      code,
		Message:   message,
		EntityID:  entityID,
		FieldPath: fieldPath,
	})
}

func (v *validator) draftOrPlay(code, message, entityID, fieldPath string) {
	severity := SeverityWarning
	if v.mode == ModePlay {
		severity = SeverityError
	}
	v.diags = append(v.diags, Diagnostic{
		Severity:  severity,
		Code:      code,
		Message:   message,
		EntityID:  entityID,
		FieldPath: fieldPath,
	})
}

func (v *validator) registerID(id, fieldPath, entityID string) {
	if id == "" {
		return
	}
	if existing, ok := v.idPaths[id]; ok {
		v.errorf("duplicate_id", fmt.Sprintf("Id %q is already used at %s.", id, existing), entityID, fieldPath)
		return
	}
	v.idPaths[id] = fieldPath
}

type variableScope struct {
	byID  map[string]Variable
	names map[string]bool
}

func mergeScopes(base, extra variableScope) variableScope {
	merged := variableScope{
		byID:  make(map[string]Variable, len(base.byID)+len(extra.byID)),
		names: make(map[string]bool, len(base.names)+len(extra.names)),
	}
	for id, variable := range base.byID {
		merged.byID[id] = variable
	}
	for id, variable := range extra.byID {
		if _, exists := merged.byID[id]; !exists {
			merged.byID[id] = variable
		}
	}
	for name := range base.names {
		merged.names[name] = true
	}
	for name := range extra.names {
		merged.names[name] = true
	}
	return merged
}

// Validate returns deterministic structural diagnostics for a project. Draft
// mode reports incomplete drafts as warnings; play mode escalates anything that
// blocks playback to errors.
func Validate(p *Project, mode string) []Diagnostic {
	if mode != ModeDraft && mode != ModePlay {
		mode = ModeDraft
	}
	v := &validator{mode: mode, idPaths: map[string]string{}}
	if p == nil {
		v.errorf("invalid_project", "Project is missing.", "", "")
		return v.diags
	}
	v.version = p.SchemaVersion
	if p.SchemaVersion != SchemaVersionV1 && p.SchemaVersion != SchemaVersionV2 {
		v.errorf("unsupported_version", fmt.Sprintf("Unsupported schema version %d; this app supports versions %d and %d.", p.SchemaVersion, SchemaVersionV1, SchemaVersionV2), p.ID, "schemaVersion")
	}
	v.registerID(p.ID, "id", p.ID)
	if p.ID == "" {
		v.errorf("invalid_field", "Project id is required.", "", "id")
	}
	if strings.TrimSpace(p.Name) == "" {
		v.errorf("invalid_field", "Project name is required.", p.ID, "name")
	}
	validateResolution(v, p.Resolution, p.ID)
	if p.Assets == nil {
		v.errorf("invalid_field", "Assets must be an array.", p.ID, "assets")
	}
	if p.Variables == nil {
		v.errorf("invalid_field", "Variables must be an array.", p.ID, "variables")
	}
	if p.Scenes == nil {
		v.errorf("invalid_field", "Scenes must be an array.", p.ID, "scenes")
	}
	if p.Story.Nodes == nil {
		v.errorf("invalid_field", "Story nodes must be an array.", p.ID, "story.nodes")
	}
	if p.Story.Edges == nil {
		v.errorf("invalid_field", "Story edges must be an array.", p.ID, "story.edges")
	}

	assetsByID := make(map[string]Asset, len(p.Assets))
	for i := range p.Assets {
		asset := p.Assets[i]
		assetPath := indexPath("assets", i)
		validateAssetForVersion(v, asset, assetPath, p.SchemaVersion)
		if _, exists := assetsByID[asset.ID]; !exists && asset.ID != "" {
			assetsByID[asset.ID] = asset
		}
	}

	if p.SchemaVersion == SchemaVersionV1 && p.DialogueStyle != nil {
		v.errorf("invalid_field", "dialogueStyle requires schema version 2.", p.ID, "dialogueStyle")
	}
	if p.DialogueStyle != nil && p.SchemaVersion == SchemaVersionV2 {
		validateDialogueStyle(v, *p.DialogueStyle, "dialogueStyle", p.ID, assetsByID)
	}

	projectScope := indexVariables(v, p.Variables, "variables", p.ID, nil, p.SchemaVersion)

	scenesByID := make(map[string]*Scene, len(p.Scenes))
	for i := range p.Scenes {
		scene := &p.Scenes[i]
		scenePath := indexPath("scenes", i)
		v.registerID(scene.ID, join(scenePath, "id"), scene.ID)
		if scene.ID == "" {
			v.errorf("invalid_field", "Scene id is required.", "", join(scenePath, "id"))
		}
		if strings.TrimSpace(scene.Name) == "" {
			v.errorf("invalid_field", "Scene name is required.", scene.ID, join(scenePath, "name"))
		}
		if scene.Variables == nil {
			v.errorf("invalid_field", "Scene variables must be an array.", scene.ID, join(scenePath, "variables"))
		}
		if scene.Elements == nil {
			v.errorf("invalid_field", "Scene elements must be an array.", scene.ID, join(scenePath, "elements"))
		}
		if scene.Exits == nil {
			v.errorf("invalid_field", "Scene exits must be an array.", scene.ID, join(scenePath, "exits"))
		}
		if scene.Graph.Nodes == nil {
			v.errorf("invalid_field", "Graph nodes must be an array.", scene.ID, join(scenePath, "graph.nodes"))
		}
		if scene.Graph.Edges == nil {
			v.errorf("invalid_field", "Graph edges must be an array.", scene.ID, join(scenePath, "graph.edges"))
		}
		if _, exists := scenesByID[scene.ID]; !exists && scene.ID != "" {
			scenesByID[scene.ID] = scene
		}

		sceneScope := mergeScopes(projectScope, indexVariables(v, scene.Variables, join(scenePath, "variables"), scene.ID, projectScope.names, p.SchemaVersion))

		exitsByID := make(map[string]Exit, len(scene.Exits))
		for j, exit := range scene.Exits {
			exitPath := indexPath(join(scenePath, "exits"), j)
			v.registerID(exit.ID, join(exitPath, "id"), exit.ID)
			if exit.ID == "" {
				v.errorf("invalid_field", "Exit id is required.", "", join(exitPath, "id"))
			}
			if strings.TrimSpace(exit.Label) == "" {
				v.errorf("invalid_field", "Exit label is required.", exit.ID, join(exitPath, "label"))
			}
			if _, exists := exitsByID[exit.ID]; !exists && exit.ID != "" {
				exitsByID[exit.ID] = exit
			}
		}

		elementsByID := make(map[string]Element, len(scene.Elements))
		for j, element := range scene.Elements {
			elementPath := indexPath(join(scenePath, "elements"), j)
			validateElement(v, element, elementPath, sceneScope, assetsByID)
			if _, exists := elementsByID[element.ID]; !exists && element.ID != "" {
				elementsByID[element.ID] = element
			}
		}
		ctx := &graphContext{
			version:      p.SchemaVersion,
			isStory:      false,
			ownerID:      scene.ID,
			path:         join(scenePath, "graph"),
			vars:         sceneScope,
			assetsByID:   assetsByID,
			elementsByID: elementsByID,
			exitsByID:    exitsByID,
			clickTargets: map[string]string{},
		}
		validateGraph(v, scene.Graph.Nodes, scene.Graph.Edges, ctx)
	}

	storyCtx := &graphContext{
		version:    p.SchemaVersion,
		isStory:    true,
		ownerID:    p.ID,
		path:       "story",
		vars:       projectScope,
		assetsByID: assetsByID,
		scenesByID: scenesByID,
	}
	validateGraph(v, p.Story.Nodes, p.Story.Edges, storyCtx)
	validateStoryStart(v, p.Story, p.ID)

	sortDiagnostics(v.diags)
	return v.diags
}

func sortDiagnostics(diags []Diagnostic) {
	rank := map[string]int{SeverityError: 0, SeverityWarning: 1, SeverityInfo: 2}
	sort.SliceStable(diags, func(i, j int) bool {
		a, b := diags[i], diags[j]
		if rank[a.Severity] != rank[b.Severity] {
			return rank[a.Severity] < rank[b.Severity]
		}
		if a.FieldPath != b.FieldPath {
			return a.FieldPath < b.FieldPath
		}
		if a.EntityID != b.EntityID {
			return a.EntityID < b.EntityID
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		return a.Message < b.Message
	})
}

func validateResolution(v *validator, resolution Resolution, projectID string) {
	if resolution.Width <= 0 {
		v.errorf("invalid_field", "Canvas width must be a positive integer.", projectID, "resolution.width")
	} else if resolution.Width > MaxCanvasDimension {
		v.errorf("invalid_field", fmt.Sprintf("Canvas width must not exceed %d.", MaxCanvasDimension), projectID, "resolution.width")
	}
	if resolution.Height <= 0 {
		v.errorf("invalid_field", "Canvas height must be a positive integer.", projectID, "resolution.height")
	} else if resolution.Height > MaxCanvasDimension {
		v.errorf("invalid_field", fmt.Sprintf("Canvas height must not exceed %d.", MaxCanvasDimension), projectID, "resolution.height")
	}
}

var assetMimes = map[string]map[string]bool{
	AssetImage: {
		"image/png":     true,
		"image/jpeg":    true,
		"image/webp":    true,
		"image/gif":     true,
		"image/svg+xml": true,
	},
	AssetAudio: {
		"audio/mpeg":  true,
		"audio/wav":   true,
		"audio/x-wav": true,
		"audio/ogg":   true,
	},
	AssetVideo: {
		"video/mp4":  true,
		"video/webm": true,
	},
	AssetFont: {
		"font/ttf": true,
	},
}

// ValidateAssetMetadata checks one asset record in isolation. It is used by
// asset import before the record is added to a project snapshot.
func ValidateAssetMetadata(asset Asset) []Diagnostic {
	v := &validator{version: SchemaVersionV2, mode: ModeDraft, idPaths: map[string]string{}}
	validateAssetForVersion(v, asset, "asset", SchemaVersionV2)
	sortDiagnostics(v.diags)
	return v.diags
}

func validateAssetForVersion(v *validator, asset Asset, path string, version int) {
	v.registerID(asset.ID, join(path, "id"), asset.ID)
	if asset.ID == "" {
		v.errorf("invalid_field", "Asset id is required.", "", join(path, "id"))
	}
	if strings.TrimSpace(asset.Name) == "" {
		v.errorf("invalid_field", "Asset name is required.", asset.ID, join(path, "name"))
	}
	prefix := ""
	switch asset.Kind {
	case AssetImage:
		prefix = "assets/images/"
	case AssetAudio:
		prefix = "assets/audio/"
	case AssetVideo:
		prefix = "assets/video/"
	case AssetFont:
		if version < SchemaVersionV2 {
			v.errorf("invalid_asset_kind", "Font assets require schema version 2.", asset.ID, join(path, "kind"))
		} else {
			prefix = "assets/fonts/"
		}
	default:
		v.errorf("invalid_asset_kind", fmt.Sprintf("Unsupported asset kind %q.", asset.Kind), asset.ID, join(path, "kind"))
	}
	if err := ValidateRelativePath(asset.Path); err != nil {
		v.errorf("invalid_path", fmt.Sprintf("Asset path %s.", err.Error()), asset.ID, join(path, "path"))
	} else if prefix != "" && (!strings.HasPrefix(asset.Path, prefix) || len(asset.Path) <= len(prefix)) {
		v.errorf("invalid_path", fmt.Sprintf("Asset path must be stored under %s.", prefix), asset.ID, join(path, "path"))
	} else if asset.Kind == AssetFont && version >= SchemaVersionV2 && !strings.HasSuffix(strings.ToLower(asset.Path), ".ttf") {
		v.errorf("invalid_path", "Font asset path must end with .ttf.", asset.ID, join(path, "path"))
	}
	if strings.TrimSpace(asset.Mime) == "" {
		v.errorf("invalid_field", "Asset mime type is required.", asset.ID, join(path, "mime"))
	} else if allowed := assetMimes[asset.Kind]; allowed != nil && !allowed[asset.Mime] {
		v.errorf("invalid_mime", fmt.Sprintf("Asset mime type %q is not valid for kind %q.", asset.Mime, asset.Kind), asset.ID, join(path, "mime"))
	}
	if asset.SizeBytes < 0 || asset.SizeBytes > MaxAssetSizeBytes {
		v.errorf("invalid_field", fmt.Sprintf("Asset size must be between 0 and %d bytes.", int64(MaxAssetSizeBytes)), asset.ID, join(path, "sizeBytes"))
	}
}

// ValidateRelativePath checks a slash-separated project-relative path against
// traversal, drive, UNC, alternate-stream and Windows device-name escapes.
func ValidateRelativePath(p string) error {
	if p == "" {
		return fmt.Errorf("must not be empty")
	}
	if strings.ContainsRune(p, 0) {
		return fmt.Errorf("must not contain NUL")
	}
	if strings.Contains(p, "\\") {
		return fmt.Errorf("must use forward slashes")
	}
	if strings.HasPrefix(p, "/") {
		return fmt.Errorf("must be relative to the project")
	}
	if strings.HasPrefix(p, "//") {
		return fmt.Errorf("must not be a UNC path")
	}
	if len(p) >= 2 && p[1] == ':' {
		return fmt.Errorf("must not include a drive letter")
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("must not contain empty, '.' or '..' segments")
		}
		if strings.Contains(part, ":") {
			return fmt.Errorf("must not contain ':'")
		}
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return fmt.Errorf("must not contain segments ending in a dot or space")
		}
		for _, r := range part {
			if r < 0x20 {
				return fmt.Errorf("must not contain control characters")
			}
		}
		if isReservedWindowsName(part) {
			return fmt.Errorf("must not use a reserved device name")
		}
	}
	return nil
}

func isReservedWindowsName(part string) bool {
	name := part
	if dot := strings.IndexByte(name, '.'); dot >= 0 {
		name = name[:dot]
	}
	name = strings.ToUpper(strings.TrimRight(name, " "))
	switch name {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(name) == 4 && (strings.HasPrefix(name, "COM") || strings.HasPrefix(name, "LPT")) {
		return name[3] >= '1' && name[3] <= '9'
	}
	return false
}

func indexVariables(v *validator, variables []Variable, path, ownerID string, forbiddenNames map[string]bool, version int) variableScope {
	scope := variableScope{
		byID:  make(map[string]Variable, len(variables)),
		names: make(map[string]bool, len(variables)),
	}
	for i, variable := range variables {
		varPath := indexPath(path, i)
		v.registerID(variable.ID, join(varPath, "id"), variable.ID)
		if variable.ID == "" {
			v.errorf("invalid_field", "Variable id is required.", ownerID, join(varPath, "id"))
		}
		name := variable.Name
		if strings.TrimSpace(name) == "" {
			v.errorf("invalid_field", "Variable name is required.", variable.ID, join(varPath, "name"))
		} else if name != strings.TrimSpace(name) {
			v.errorf("invalid_field", "Variable name must not start or end with spaces.", variable.ID, join(varPath, "name"))
		} else if strings.ContainsAny(name, "{}") {
			v.errorf("invalid_field", "Variable name must not contain braces.", variable.ID, join(varPath, "name"))
		}
		if name != "" {
			if scope.names[name] {
				v.errorf("duplicate_name", fmt.Sprintf("Variable name %q is already used in this scope.", name), variable.ID, join(varPath, "name"))
			}
			if forbiddenNames != nil && forbiddenNames[name] {
				v.errorf("shadowed_variable", fmt.Sprintf("Variable name %q shadows a project variable.", name), variable.ID, join(varPath, "name"))
			}
			scope.names[name] = true
		}
		validType := false
		switch version {
		case SchemaVersionV2:
			switch variable.Type {
			case TypeBool, TypeInteger, TypeString:
				validType = true
			default:
				v.errorf("invalid_variable_type", fmt.Sprintf("Unsupported variable type %q.", variable.Type), variable.ID, join(varPath, "type"))
			}
		default:
			switch variable.Type {
			case TypeBoolean, TypeNumber, TypeString:
				validType = true
			default:
				v.errorf("invalid_variable_type", fmt.Sprintf("Unsupported variable type %q.", variable.Type), variable.ID, join(varPath, "type"))
			}
		}
		if validType {
			if variable.Type == TypeInteger {
				if variable.Min == nil {
					v.errorf("invalid_field", "Integer variables require a min bound.", variable.ID, join(varPath, "min"))
				}
				if variable.Max == nil {
					v.errorf("invalid_field", "Integer variables require a max bound.", variable.ID, join(varPath, "max"))
				}
				if variable.Min != nil && (*variable.Min < MinSafeInteger || *variable.Min > MaxSafeInteger) {
					v.errorf("invalid_field", "Integer min must be a safe integer.", variable.ID, join(varPath, "min"))
				}
				if variable.Max != nil && (*variable.Max < MinSafeInteger || *variable.Max > MaxSafeInteger) {
					v.errorf("invalid_field", "Integer max must be a safe integer.", variable.ID, join(varPath, "max"))
				}
				if variable.Min != nil && variable.Max != nil && *variable.Min > *variable.Max {
					v.errorf("invalid_field", "Integer min must not exceed max.", variable.ID, join(varPath, "min"))
				}
				if value, ok := asIntegerLiteral(variable.Initial); !ok {
					v.errorf("invalid_value", fmt.Sprintf("Initial value for variable %q must be an integer.", name), variable.ID, join(varPath, "initial"))
				} else if variable.Min != nil && value < *variable.Min {
					v.errorf("invalid_value", fmt.Sprintf("Initial value for variable %q must be at least %d.", name, *variable.Min), variable.ID, join(varPath, "initial"))
				} else if variable.Max != nil && value > *variable.Max {
					v.errorf("invalid_value", fmt.Sprintf("Initial value for variable %q must be at most %d.", name, *variable.Max), variable.ID, join(varPath, "initial"))
				}
			} else {
				if variable.Min != nil || variable.Max != nil {
					v.errorf("invalid_field", "Min and max are only valid for integer variables.", variable.ID, join(varPath, "min"))
				}
				if !literalMatchesTypeVersion(version, variable.Type, variable.Initial) {
					v.errorf("invalid_value", fmt.Sprintf("Initial value for variable %q must be a %s.", name, variable.Type), variable.ID, join(varPath, "initial"))
				}
			}
		}
		if _, exists := scope.byID[variable.ID]; !exists && variable.ID != "" {
			scope.byID[variable.ID] = variable
		}
	}
	return scope
}

func validateElement(v *validator, element Element, path string, scope variableScope, assetsByID map[string]Asset) {
	v.registerID(element.ID, join(path, "id"), element.ID)
	if element.ID == "" {
		v.errorf("invalid_field", "Element id is required.", "", join(path, "id"))
	}
	if strings.TrimSpace(element.Name) == "" {
		v.errorf("invalid_field", "Element name is required.", element.ID, join(path, "name"))
	}
	if !isFinite(element.X) {
		v.errorf("invalid_field", "Element x must be a finite number.", element.ID, join(path, "x"))
	}
	if !isFinite(element.Y) {
		v.errorf("invalid_field", "Element y must be a finite number.", element.ID, join(path, "y"))
	}
	if !isFinite(element.Width) || element.Width <= 0 {
		v.errorf("invalid_field", "Element width must be positive.", element.ID, join(path, "width"))
	}
	if !isFinite(element.Height) || element.Height <= 0 {
		v.errorf("invalid_field", "Element height must be positive.", element.ID, join(path, "height"))
	}
	if !isFinite(element.Opacity) || element.Opacity < 0 || element.Opacity > 1 {
		v.errorf("invalid_field", "Element opacity must be between 0 and 1.", element.ID, join(path, "opacity"))
	}
	propsPath := join(path, "props")
	if element.Props == nil {
		v.errorf("invalid_element_props", "Element props must be an object.", element.ID, propsPath)
		return
	}
	f := newDataFields(v, element.Props, propsPath, element.ID, "invalid_element_props")
	switch element.Kind {
	case ElementText:
		f.finish("text", "fontSize", "color")
		text, okText := f.str("text", true)
		if okText {
			validatePlaceholders(v, text, join(propsPath, "text"), element.ID, scope.names)
		}
		if fontSize, ok := f.num("fontSize", true); ok && fontSize <= 0 {
			v.errorf("invalid_element_props", "Font size must be positive.", element.ID, join(propsPath, "fontSize"))
		}
		if color, ok := f.str("color", true); ok && !colorPattern.MatchString(color) {
			v.errorf("invalid_element_props", "Color must use #RRGGBB.", element.ID, join(propsPath, "color"))
		}
	case ElementButton:
		f.finish("label", "background", "color")
		f.str("label", true)
		if background, ok := f.str("background", true); ok && !colorPattern.MatchString(background) {
			v.errorf("invalid_element_props", "Background must use #RRGGBB.", element.ID, join(propsPath, "background"))
		}
		if color, ok := f.str("color", true); ok && !colorPattern.MatchString(color) {
			v.errorf("invalid_element_props", "Color must use #RRGGBB.", element.ID, join(propsPath, "color"))
		}
	case ElementImage:
		f.finish("assetId", "fit")
		if fit, ok := f.str("fit", true); ok && fit != "contain" && fit != "cover" && fit != "fill" {
			v.errorf("invalid_element_props", `Fit must be "contain", "cover" or "fill".`, element.ID, join(propsPath, "fit"))
		}
		if raw, present := f.raw("assetId"); present {
			assetID, ok := raw.(string)
			if !ok {
				v.errorf("invalid_element_props", `Field "assetId" must be a string.`, element.ID, join(propsPath, "assetId"))
			} else if assetID == "" {
				v.draftOrPlay("unassigned_media", "Image element has no asset assigned.", element.ID, join(propsPath, "assetId"))
			} else {
				checkAssetRef(v, assetsByID, assetID, AssetImage, join(propsPath, "assetId"), element.ID, "Image element")
			}
		} else {
			v.draftOrPlay("unassigned_media", "Image element has no asset assigned.", element.ID, join(propsPath, "assetId"))
		}
	case ElementPanel:
		f.finish("background")
		if background, ok := f.str("background", true); ok && !colorPattern.MatchString(background) {
			v.errorf("invalid_element_props", "Background must use #RRGGBB.", element.ID, join(propsPath, "background"))
		}
	default:
		v.errorf("invalid_element_kind", fmt.Sprintf("Unsupported element kind %q.", element.Kind), element.ID, join(path, "kind"))
	}
}

func validateDialogueStyle(v *validator, style DialogueStyle, path, projectID string, assetsByID map[string]Asset) {
	if !isFinite(style.X) {
		v.errorf("invalid_field", "Dialogue x must be a finite number.", projectID, join(path, "x"))
	}
	if !isFinite(style.Y) {
		v.errorf("invalid_field", "Dialogue y must be a finite number.", projectID, join(path, "y"))
	}
	if !isFinite(style.Width) || style.Width <= 0 {
		v.errorf("invalid_field", "Dialogue width must be positive.", projectID, join(path, "width"))
	}
	if !isFinite(style.Height) || style.Height <= 0 {
		v.errorf("invalid_field", "Dialogue height must be positive.", projectID, join(path, "height"))
	}
	if !isFinite(style.Opacity) || style.Opacity < 0 || style.Opacity > 1 {
		v.errorf("invalid_field", "Dialogue opacity must be between 0 and 1.", projectID, join(path, "opacity"))
	}
	switch style.Entrance {
	case EntranceNone, EntranceFade, EntranceRise, EntranceSlide, EntrancePop:
	default:
		v.errorf("invalid_field", fmt.Sprintf("Unsupported dialogue entrance %q.", style.Entrance), projectID, join(path, "entrance"))
	}
	if style.DurationMs < MinEntranceMs || style.DurationMs > MaxEntranceMs {
		v.errorf("invalid_field", fmt.Sprintf("Dialogue entrance duration must be between %d and %d milliseconds.", MinEntranceMs, MaxEntranceMs), projectID, join(path, "durationMs"))
	}
	if style.BoxAssetID != "" {
		checkAssetRef(v, assetsByID, style.BoxAssetID, AssetImage, join(path, "boxAssetId"), projectID, "Dialogue box")
	}
	if style.FontAssetID != "" {
		checkAssetRef(v, assetsByID, style.FontAssetID, AssetFont, join(path, "fontAssetId"), projectID, "Dialogue font")
	}
}

func validatePlaceholders(v *validator, text, fieldPath, entityID string, names map[string]bool) {
	segments, err := DecodeText(text)
	if err != nil {
		v.errorf("invalid_text", "Text: "+err.Error(), entityID, fieldPath)
		return
	}
	for _, segment := range segments {
		if segment.Placeholder != "" && !names[segment.Placeholder] {
			v.errorf("unknown_placeholder", fmt.Sprintf("Text references unknown variable {%s}.", segment.Placeholder), entityID, fieldPath)
		}
	}
}

func checkAssetRef(v *validator, assetsByID map[string]Asset, assetID, wantKind, fieldPath, entityID, context string) {
	asset, ok := assetsByID[assetID]
	if !ok {
		v.errorf("dangling_reference", fmt.Sprintf("%s references unknown asset %q.", context, assetID), entityID, fieldPath)
		return
	}
	if asset.Kind != wantKind {
		v.errorf("invalid_reference", fmt.Sprintf("%s requires an %s asset, but %q is %s.", context, wantKind, assetID, asset.Kind), entityID, fieldPath)
	}
}

type nodeShape struct {
	outputs      []string
	acceptsInput bool
	validKind    bool
}

type graphContext struct {
	version      int
	isStory      bool
	ownerID      string
	path         string
	vars         variableScope
	assetsByID   map[string]Asset
	elementsByID map[string]Element
	exitsByID    map[string]Exit
	scenesByID   map[string]*Scene
	clickTargets map[string]string
}

type nodeInfo struct {
	node  Node
	path  string
	shape nodeShape
}

var storyKinds = map[string]bool{
	NodeVisit:  true,
	NodeEnding: true,
	NodeBranch: true,
}

var sceneKinds = map[string]bool{
	NodeBranch:        true,
	NodeEnter:         true,
	NodeClick:         true,
	NodeWaitForClick:  true,
	NodeWait:          true,
	NodeExit:          true,
	NodeModify:        true,
	NodeDialogue:      true,
	NodeDialogueBlock: true,
	NodeNarration:     true,
	NodeChoice:        true,
	NodeShow:          true,
	NodeHide:          true,
	NodeSetText:       true,
	NodeSetImage:      true,
	NodeSetBackground: true,
	NodePlayMusic:     true,
	NodeStopMusic:     true,
	NodePlaySound:     true,
	NodePlayVideo:     true,
}

func validateGraph(v *validator, nodes []Node, edges []Edge, ctx *graphContext) {
	infos := make([]nodeInfo, 0, len(nodes))
	for i, node := range nodes {
		nodePath := indexPath(join(ctx.path, "nodes"), i)
		v.registerID(node.ID, join(nodePath, "id"), node.ID)
		if node.ID == "" {
			v.errorf("invalid_field", "Node id is required.", "", join(nodePath, "id"))
		}
		if !isFinite(node.X) {
			v.errorf("invalid_field", "Node x must be a finite number.", node.ID, join(nodePath, "x"))
		}
		if !isFinite(node.Y) {
			v.errorf("invalid_field", "Node y must be a finite number.", node.ID, join(nodePath, "y"))
		}
		shape := validateNode(v, node, nodePath, ctx)
		infos = append(infos, nodeInfo{node: node, path: nodePath, shape: shape})
	}

	byID := make(map[string]*nodeInfo, len(infos))
	for i := range infos {
		id := infos[i].node.ID
		if _, exists := byID[id]; !exists && id != "" {
			byID[id] = &infos[i]
		}
	}

	outUsed := map[string]string{}
	edgesPath := join(ctx.path, "edges")
	for i, edge := range edges {
		edgePath := indexPath(edgesPath, i)
		v.registerID(edge.ID, join(edgePath, "id"), edge.ID)
		if edge.ID == "" {
			v.errorf("invalid_field", "Edge id is required.", "", join(edgePath, "id"))
		}
		if edge.From == "" {
			v.errorf("invalid_field", "Edge source is required.", edge.ID, join(edgePath, "from"))
		}
		if edge.Port == "" {
			v.errorf("invalid_field", "Edge port is required.", edge.ID, join(edgePath, "port"))
		}
		if edge.To == "" {
			v.errorf("invalid_field", "Edge target is required.", edge.ID, join(edgePath, "to"))
		}

		src, srcOK := byID[edge.From]
		if edge.From != "" && !srcOK {
			v.errorf("dangling_reference", fmt.Sprintf("Edge references unknown source node %q.", edge.From), edge.ID, join(edgePath, "from"))
		}
		dst, dstOK := byID[edge.To]
		if edge.To != "" && !dstOK {
			v.errorf("dangling_reference", fmt.Sprintf("Edge references unknown target node %q.", edge.To), edge.ID, join(edgePath, "to"))
		}

		if srcOK && edge.Port != "" {
			if len(src.shape.outputs) == 0 {
				v.errorf("invalid_edge", fmt.Sprintf("Node %q (%s) has no output ports.", src.node.ID, src.node.Kind), edge.ID, join(edgePath, "port"))
			} else if !containsString(src.shape.outputs, edge.Port) {
				v.errorf("invalid_edge", fmt.Sprintf("Node %q (%s) has no output port %q.", src.node.ID, src.node.Kind, edge.Port), edge.ID, join(edgePath, "port"))
			}
		}
		if dstOK && !dst.shape.acceptsInput {
			v.errorf("invalid_edge", fmt.Sprintf("Node %q (%s) is a root and cannot have an incoming edge.", dst.node.ID, dst.node.Kind), edge.ID, join(edgePath, "to"))
		}

		if srcOK && edge.Port != "" {
			key := edge.From + "\x00" + edge.Port
			if prev, exists := outUsed[key]; exists {
				v.errorf("invalid_edge", fmt.Sprintf("Output port %q of node %q is already connected by edge %q.", edge.Port, edge.From, prev), edge.ID, join(edgePath, "port"))
			} else {
				outUsed[key] = edge.ID
			}
		}
	}

	for i := range infos {
		info := &infos[i]
		if !info.shape.validKind {
			continue
		}
		for _, port := range info.shape.outputs {
			if port == "" {
				continue
			}
			if _, connected := outUsed[info.node.ID+"\x00"+port]; !connected {
				v.draftOrPlay("missing_output", fmt.Sprintf("Node %q (%s) needs a connection for output %q.", info.node.ID, info.node.Kind, port), info.node.ID, info.path)
			}
		}
	}

	if !ctx.isStory {
		enterCount := 0
		for i := range infos {
			if infos[i].node.Kind == NodeEnter {
				enterCount++
			}
		}
		if enterCount == 0 {
			v.draftOrPlay("missing_enter", "Scene needs an enter root.", ctx.ownerID, ctx.path)
		}
		if enterCount > 1 {
			v.errorf("multiple_enter_roots", "Scene must have exactly one enter root.", ctx.ownerID, ctx.path)
		}
	}
}

func validateNode(v *validator, node Node, path string, ctx *graphContext) nodeShape {
	allowed := storyKinds
	scopeLabel := "story"
	if !ctx.isStory {
		allowed = sceneKinds
		scopeLabel = "scene"
	}
	shape := nodeShape{acceptsInput: true}
	if !storyKinds[node.Kind] && !sceneKinds[node.Kind] {
		v.errorf("unknown_node_kind", fmt.Sprintf("Unsupported node kind %q.", node.Kind), node.ID, join(path, "kind"))
		return shape
	}
	if !allowed[node.Kind] {
		v.errorf("invalid_node_kind", fmt.Sprintf("Node kind %q is not allowed in a %s graph.", node.Kind, scopeLabel), node.ID, join(path, "kind"))
		return shape
	}
	shape.validKind = true

	dataPath := join(path, "data")
	if node.Data == nil {
		v.errorf("invalid_node_data", "Node data must be an object.", node.ID, dataPath)
		return shape
	}
	f := newDataFields(v, node.Data, dataPath, node.ID, "invalid_node_data")

	switch node.Kind {
	case NodeVisit:
		f.finish("sceneId")
		if sceneID, ok := f.str("sceneId", true); ok {
			scene, exists := ctx.scenesByID[sceneID]
			if !exists {
				v.errorf("dangling_reference", fmt.Sprintf("Visit references unknown scene %q.", sceneID), node.ID, join(dataPath, "sceneId"))
			} else {
				for _, exit := range scene.Exits {
					shape.outputs = append(shape.outputs, exit.ID)
				}
			}
		}
	case NodeEnding:
		f.finish("title")
		if title, ok := f.str("title", true); ok && strings.TrimSpace(title) == "" {
			v.errorf("invalid_node_data", "Ending title is required.", node.ID, join(dataPath, "title"))
		}
	case NodeBranch:
		f.finish("condition")
		if condition, ok := f.obj("condition", true); ok {
			validateCondition(v, condition, join(dataPath, "condition"), node.ID, ctx.vars)
		}
		shape.outputs = []string{"true", "false"}
	case NodeEnter:
		f.finish()
		shape.acceptsInput = false
		shape.outputs = []string{"next"}
	case NodeClick:
		f.finish("elementId")
		shape.acceptsInput = false
		shape.outputs = []string{"next"}
		if elementID, ok := f.str("elementId", true); ok {
			element, exists := ctx.elementsByID[elementID]
			if !exists {
				v.errorf("dangling_reference", fmt.Sprintf("Click root references unknown element %q.", elementID), node.ID, join(dataPath, "elementId"))
			} else {
				if element.Kind != ElementButton && element.Kind != ElementImage {
					v.errorf("invalid_reference", "Click roots must target a button or image element.", node.ID, join(dataPath, "elementId"))
				}
				if previous, taken := ctx.clickTargets[elementID]; taken {
					v.errorf("duplicate_click_target", fmt.Sprintf("Click target %q is already bound by node %q.", elementID, previous), node.ID, join(dataPath, "elementId"))
				} else {
					ctx.clickTargets[elementID] = node.ID
				}
			}
		}
	case NodeWaitForClick:
		f.finish()
	case NodeWait:
		f.finish("ms")
		shape.outputs = []string{"next"}
		if ms, ok := f.intVal("ms", true); ok {
			if ms <= 0 {
				v.errorf("invalid_node_data", "Wait duration must be a positive integer.", node.ID, join(dataPath, "ms"))
			} else if ms > MaxDurationMs {
				v.errorf("invalid_node_data", fmt.Sprintf("Wait duration must not exceed %d milliseconds.", int64(MaxDurationMs)), node.ID, join(dataPath, "ms"))
			}
		}
	case NodeExit:
		f.finish("exitId")
		if exitID, ok := f.str("exitId", true); ok {
			if _, exists := ctx.exitsByID[exitID]; !exists {
				v.errorf("dangling_reference", fmt.Sprintf("Exit node references unknown exit %q.", exitID), node.ID, join(dataPath, "exitId"))
			}
		}
	case NodeModify:
		f.finish("variableId", "operation", "value")
		shape.outputs = []string{"next"}
		variableID, okVar := f.str("variableId", true)
		var variable Variable
		varExists := false
		if okVar {
			variable, varExists = ctx.vars.byID[variableID]
			if !varExists {
				v.errorf("dangling_reference", fmt.Sprintf("Modify references unknown variable %q.", variableID), node.ID, join(dataPath, "variableId"))
			}
		}
		operation, okOp := f.str("operation", true)
		value, hasValue := f.raw("value")
		if okOp {
			switch operation {
			case "set":
				if !hasValue {
					v.errorf("invalid_node_data", `Operation "set" requires a value.`, node.ID, join(dataPath, "value"))
				} else if varExists && !literalMatchesTypeVersion(ctx.version, variable.Type, value) {
					v.errorf("invalid_value", fmt.Sprintf("Value must match the type of variable %q (%s).", variable.Name, variable.Type), node.ID, join(dataPath, "value"))
				}
			case "add", "subtract", "multiply", "divide":
				numericType := TypeNumber
				if ctx.version == SchemaVersionV2 {
					numericType = TypeInteger
				}
				if varExists && variable.Type != numericType {
					v.errorf("invalid_value", fmt.Sprintf("Operation %q requires a %s variable.", operation, numericType), node.ID, join(dataPath, "operation"))
				}
				if !hasValue {
					v.errorf("invalid_node_data", fmt.Sprintf("Operation %q requires a numeric value.", operation), node.ID, join(dataPath, "value"))
				} else if ctx.version == SchemaVersionV2 {
					if _, ok := asIntegerLiteral(value); !ok {
						v.errorf("invalid_value", fmt.Sprintf("Operation %q requires an integer value.", operation), node.ID, join(dataPath, "value"))
					} else if operation == "divide" {
						if n, _ := asNumber(value); n == 0 {
							v.errorf("invalid_value", "Division by zero is not allowed.", node.ID, join(dataPath, "value"))
						}
					}
				} else if n, ok := asNumber(value); !ok || !isFinite(n) {
					v.errorf("invalid_value", fmt.Sprintf("Operation %q requires a finite numeric value.", operation), node.ID, join(dataPath, "value"))
				} else if operation == "divide" && n == 0 {
					v.errorf("invalid_value", "Division by zero is not allowed.", node.ID, join(dataPath, "value"))
				}
			case "toggle":
				booleanType := TypeBoolean
				if ctx.version == SchemaVersionV2 {
					booleanType = TypeBool
				}
				if varExists && variable.Type != booleanType {
					v.errorf("invalid_value", fmt.Sprintf(`Operation "toggle" requires a %s variable.`, booleanType), node.ID, join(dataPath, "operation"))
				}
				if hasValue {
					v.errorf("invalid_node_data", `Operation "toggle" does not take a value.`, node.ID, join(dataPath, "value"))
				}
			default:
				v.errorf("invalid_node_data", fmt.Sprintf("Unsupported modify operation %q.", operation), node.ID, join(dataPath, "operation"))
			}
		}
	case NodeDialogue:
		f.finish("speaker", "text")
		shape.outputs = []string{"next"}
		f.str("speaker", true)
		if text, ok := f.str("text", true); ok {
			validatePlaceholders(v, text, join(dataPath, "text"), node.ID, ctx.vars.names)
		}
	case NodeDialogueBlock:
		f.finish("lines")
		shape.outputs = []string{"next"}
		if lines, ok := f.list("lines", true); ok {
			if len(lines) == 0 {
				v.draftOrPlay("empty_dialogue_block", "Dialogue block has no lines.", node.ID, join(dataPath, "lines"))
			}
			for i, item := range lines {
				linePath := indexPath(join(dataPath, "lines"), i)
				line, ok := item.(map[string]any)
				if !ok {
					v.errorf("invalid_node_data", "Dialogue line must be an object.", node.ID, linePath)
					continue
				}
				lf := newDataFields(v, line, linePath, node.ID, "invalid_node_data")
				lf.finish("id", "speaker", "text")
				if id, ok := lf.str("id", true); ok {
					if id == "" {
						v.errorf("invalid_field", "Line id must not be empty.", node.ID, join(linePath, "id"))
					} else {
						v.registerID(id, join(linePath, "id"), id)
					}
				}
				lf.str("speaker", true)
				if text, ok := lf.str("text", true); ok {
					validatePlaceholders(v, text, join(linePath, "text"), node.ID, ctx.vars.names)
				}
			}
		}
	case NodeNarration:
		f.finish("text")
		shape.outputs = []string{"next"}
		if text, ok := f.str("text", true); ok {
			validatePlaceholders(v, text, join(dataPath, "text"), node.ID, ctx.vars.names)
		}
	case NodeChoice:
		f.finish("prompt", "options")
		if prompt, ok := f.str("prompt", true); ok {
			validatePlaceholders(v, prompt, join(dataPath, "prompt"), node.ID, ctx.vars.names)
		}
		if options, ok := f.list("options", true); ok {
			if len(options) < 2 {
				v.draftOrPlay("choice_options", "Choice needs at least two options.", node.ID, join(dataPath, "options"))
			}
			hasUnconditional := false
			for i, item := range options {
				optionPath := indexPath(join(dataPath, "options"), i)
				option, ok := item.(map[string]any)
				if !ok {
					v.errorf("invalid_node_data", "Choice option must be an object.", node.ID, optionPath)
					continue
				}
				of := newDataFields(v, option, optionPath, node.ID, "invalid_node_data")
				of.finish("id", "text", "condition", "unavailable")
				if id, ok := of.str("id", true); ok {
					if id == "" {
						v.errorf("invalid_field", "Option id must not be empty.", node.ID, join(optionPath, "id"))
					} else {
						v.registerID(id, join(optionPath, "id"), id)
						shape.outputs = append(shape.outputs, id)
					}
				}
				if text, ok := of.str("text", true); ok {
					validatePlaceholders(v, text, join(optionPath, "text"), node.ID, ctx.vars.names)
				}
				if rawCondition, present := of.raw("condition"); present {
					condition, ok := rawCondition.(map[string]any)
					if !ok {
						v.errorf("invalid_node_data", `Field "condition" must be an object.`, node.ID, join(optionPath, "condition"))
					} else {
						validateCondition(v, condition, join(optionPath, "condition"), node.ID, ctx.vars)
					}
				} else {
					hasUnconditional = true
				}
				if rawUnavailable, present := of.raw("unavailable"); present {
					policy, ok := rawUnavailable.(string)
					if !ok {
						v.errorf("invalid_node_data", `Field "unavailable" must be a string.`, node.ID, join(optionPath, "unavailable"))
					} else if policy != "hidden" && policy != "disabled" {
						v.errorf("invalid_node_data", `Unavailable policy must be "hidden" or "disabled".`, node.ID, join(optionPath, "unavailable"))
					}
				}
			}
			if len(options) > 0 && !hasUnconditional {
				v.draftOrPlay("choice_no_fallback", "Choice needs an unconditional option or a proven fallback for every state.", node.ID, join(dataPath, "options"))
			}
		}
	case NodeShow, NodeHide:
		f.finish("elementId")
		shape.outputs = []string{"next"}
		if elementID, ok := f.str("elementId", true); ok {
			if _, exists := ctx.elementsByID[elementID]; !exists {
				v.errorf("dangling_reference", fmt.Sprintf("Node references unknown element %q.", elementID), node.ID, join(dataPath, "elementId"))
			}
		}
	case NodeSetText:
		f.finish("elementId", "text")
		shape.outputs = []string{"next"}
		if elementID, ok := f.str("elementId", true); ok {
			element, exists := ctx.elementsByID[elementID]
			if !exists {
				v.errorf("dangling_reference", fmt.Sprintf("Node references unknown element %q.", elementID), node.ID, join(dataPath, "elementId"))
			} else if element.Kind != ElementText && element.Kind != ElementButton {
				v.errorf("invalid_reference", "setText requires a text or button element.", node.ID, join(dataPath, "elementId"))
			}
		}
		if text, ok := f.str("text", true); ok {
			validatePlaceholders(v, text, join(dataPath, "text"), node.ID, ctx.vars.names)
		}
	case NodeSetImage:
		f.finish("elementId", "assetId")
		shape.outputs = []string{"next"}
		if elementID, ok := f.str("elementId", true); ok {
			element, exists := ctx.elementsByID[elementID]
			if !exists {
				v.errorf("dangling_reference", fmt.Sprintf("Node references unknown element %q.", elementID), node.ID, join(dataPath, "elementId"))
			} else if element.Kind != ElementImage {
				v.errorf("invalid_reference", "setImage requires an image element.", node.ID, join(dataPath, "elementId"))
			}
		}
		if assetID, ok := f.str("assetId", true); ok {
			checkAssetRef(v, ctx.assetsByID, assetID, AssetImage, join(dataPath, "assetId"), node.ID, "setImage")
		}
	case NodeSetBackground:
		f.finish("assetId")
		shape.outputs = []string{"next"}
		if assetID, ok := f.str("assetId", true); ok {
			checkAssetRef(v, ctx.assetsByID, assetID, AssetImage, join(dataPath, "assetId"), node.ID, "setBackground")
		}
	case NodePlayMusic:
		f.finish("assetId", "volume", "loop", "lifetime", "fadeMs")
		shape.outputs = []string{"next"}
		if assetID, ok := f.str("assetId", true); ok {
			checkAssetRef(v, ctx.assetsByID, assetID, AssetAudio, join(dataPath, "assetId"), node.ID, "playMusic")
		}
		validateVolume(v, f, dataPath, node.ID)
		f.boolean("loop", true)
		validateLifetime(v, f, dataPath, node.ID)
		validateFadeMs(v, f, dataPath, node.ID)
	case NodeStopMusic:
		f.finish("fadeMs")
		shape.outputs = []string{"next"}
		validateFadeMs(v, f, dataPath, node.ID)
	case NodePlaySound:
		f.finish("assetId", "volume", "lifetime")
		shape.outputs = []string{"next"}
		if assetID, ok := f.str("assetId", true); ok {
			checkAssetRef(v, ctx.assetsByID, assetID, AssetAudio, join(dataPath, "assetId"), node.ID, "playSound")
		}
		validateVolume(v, f, dataPath, node.ID)
		validateLifetime(v, f, dataPath, node.ID)
	case NodePlayVideo:
		f.finish("assetId", "mode", "waitForEnd", "elementId")
		shape.outputs = []string{"next"}
		if assetID, ok := f.str("assetId", true); ok {
			checkAssetRef(v, ctx.assetsByID, assetID, AssetVideo, join(dataPath, "assetId"), node.ID, "playVideo")
		}
		mode, okMode := f.str("mode", true)
		if okMode && mode != "fullscreen" && mode != "inline" {
			v.errorf("invalid_node_data", `Video mode must be "fullscreen" or "inline".`, node.ID, join(dataPath, "mode"))
		}
		f.boolean("waitForEnd", true)
		rawElement, hasElement := f.raw("elementId")
		if okMode && mode == "inline" {
			elementID, ok := f.str("elementId", true)
			if ok {
				element, exists := ctx.elementsByID[elementID]
				if !exists {
					v.errorf("dangling_reference", fmt.Sprintf("Inline video references unknown element %q.", elementID), node.ID, join(dataPath, "elementId"))
				} else if element.Kind != ElementPanel {
					v.errorf("invalid_reference", "Inline video requires a panel element.", node.ID, join(dataPath, "elementId"))
				}
			}
		} else if okMode && mode == "fullscreen" && hasElement && rawElement != nil {
			v.errorf("invalid_node_data", `"elementId" is only allowed when video mode is "inline".`, node.ID, join(dataPath, "elementId"))
		}
	}
	return shape
}

func validateVolume(v *validator, f *dataFields, dataPath, entityID string) {
	if volume, ok := f.num("volume", true); ok && (volume < 0 || volume > 1) {
		v.errorf("invalid_node_data", "Volume must be between 0 and 1.", entityID, join(dataPath, "volume"))
	}
}

func validateLifetime(v *validator, f *dataFields, dataPath, entityID string) {
	if lifetime, ok := f.str("lifetime", true); ok && lifetime != "scene" && lifetime != "story" && lifetime != "event" {
		v.errorf("invalid_node_data", `Lifetime must be "scene", "story" or "event".`, entityID, join(dataPath, "lifetime"))
	}
}

func validateFadeMs(v *validator, f *dataFields, dataPath, entityID string) {
	if fadeMs, ok := f.intVal("fadeMs", true); ok && (fadeMs < 0 || fadeMs > MaxDurationMs) {
		v.errorf("invalid_node_data", fmt.Sprintf("Fade duration must be between 0 and %d milliseconds.", int64(MaxDurationMs)), entityID, join(dataPath, "fadeMs"))
	}
}

func validateCondition(v *validator, condition map[string]any, path, entityID string, scope variableScope) {
	f := newDataFields(v, condition, path, entityID, "invalid_condition")
	f.finish("mode", "rules")
	if mode, ok := f.str("mode", true); ok && mode != "all" && mode != "any" {
		v.errorf("invalid_condition", `Condition mode must be "all" or "any".`, entityID, join(path, "mode"))
	}
	rules, ok := f.list("rules", true)
	if !ok {
		return
	}
	if len(rules) == 0 {
		v.errorf("invalid_condition", "Condition requires at least one rule.", entityID, join(path, "rules"))
	}
	for i, item := range rules {
		rulePath := indexPath(join(path, "rules"), i)
		rule, ok := item.(map[string]any)
		if !ok {
			v.errorf("invalid_condition", "Condition rule must be an object.", entityID, rulePath)
			continue
		}
		rf := newDataFields(v, rule, rulePath, entityID, "invalid_condition")
		rf.finish("variableId", "op", "value")
		variableID, okVar := rf.str("variableId", true)
		var variable Variable
		varExists := false
		if okVar {
			variable, varExists = scope.byID[variableID]
			if !varExists {
				v.errorf("dangling_reference", fmt.Sprintf("Condition references unknown variable %q.", variableID), entityID, join(rulePath, "variableId"))
			}
		}
		op, okOp := rf.str("op", true)
		if okOp {
			switch op {
			case "==", "!=", "<", "<=", ">", ">=":
			default:
				v.errorf("invalid_condition", fmt.Sprintf("Unsupported comparison operator %q.", op), entityID, join(rulePath, "op"))
			}
		}
		value, hasValue := rf.raw("value")
		if !hasValue {
			v.errorf("invalid_condition", `Field "value" is required.`, entityID, join(rulePath, "value"))
			continue
		}
		if varExists {
			if !literalMatchesTypeVersion(v.version, variable.Type, value) {
				v.errorf("invalid_condition", fmt.Sprintf("Rule value must match the type of variable %q (%s).", variable.Name, variable.Type), entityID, join(rulePath, "value"))
			}
			orderingType := TypeNumber
			if v.version == SchemaVersionV2 {
				orderingType = TypeInteger
			}
			if (op == "<" || op == "<=" || op == ">" || op == ">=") && variable.Type != orderingType {
				v.errorf("invalid_condition", fmt.Sprintf("Ordering operators require a %s variable.", orderingType), entityID, join(rulePath, "op"))
			}
		}
	}
}

func validateStoryStart(v *validator, story Story, projectID string) {
	if story.StartID == "" {
		v.draftOrPlay("missing_start", "Story needs a designated start visit.", projectID, "story.startId")
		return
	}
	for _, node := range story.Nodes {
		if node.ID != story.StartID {
			continue
		}
		if node.Kind != NodeVisit {
			v.errorf("invalid_start", "Story start must reference a visit node.", node.ID, "story.startId")
		}
		return
	}
	v.errorf("dangling_reference", fmt.Sprintf("Story start references unknown node %q.", story.StartID), projectID, "story.startId")
}

// dataFields reads typed values from a JSON-object map and reports precise
// diagnostics instead of returning early.
type dataFields struct {
	v        *validator
	data     map[string]any
	path     string
	entityID string
	code     string
}

func newDataFields(v *validator, data map[string]any, path, entityID, code string) *dataFields {
	return &dataFields{v: v, data: data, path: path, entityID: entityID, code: code}
}

func (f *dataFields) raw(key string) (any, bool) {
	value, ok := f.data[key]
	return value, ok
}

func (f *dataFields) missing(key string) {
	f.v.errorf(f.code, fmt.Sprintf("Field %q is required.", key), f.entityID, join(f.path, key))
}

func (f *dataFields) wrong(key, want string) {
	f.v.errorf(f.code, fmt.Sprintf("Field %q must be %s.", key, want), f.entityID, join(f.path, key))
}

func (f *dataFields) str(key string, required bool) (string, bool) {
	value, ok := f.data[key]
	if !ok {
		if required {
			f.missing(key)
		}
		return "", false
	}
	s, ok := value.(string)
	if !ok {
		f.wrong(key, "a string")
		return "", false
	}
	return s, true
}

func (f *dataFields) boolean(key string, required bool) (bool, bool) {
	value, ok := f.data[key]
	if !ok {
		if required {
			f.missing(key)
		}
		return false, false
	}
	b, ok := value.(bool)
	if !ok {
		f.wrong(key, "a boolean")
		return false, false
	}
	return b, true
}

func (f *dataFields) num(key string, required bool) (float64, bool) {
	value, ok := f.data[key]
	if !ok {
		if required {
			f.missing(key)
		}
		return 0, false
	}
	n, ok := asNumber(value)
	if !ok || !isFinite(n) {
		f.wrong(key, "a finite number")
		return 0, false
	}
	return n, true
}

func (f *dataFields) intVal(key string, required bool) (int64, bool) {
	n, ok := f.num(key, required)
	if !ok {
		return 0, false
	}
	if n != math.Trunc(n) {
		f.wrong(key, "an integer")
		return 0, false
	}
	if n < -9e15 || n > 9e15 {
		f.wrong(key, "within range")
		return 0, false
	}
	return int64(n), true
}

func (f *dataFields) obj(key string, required bool) (map[string]any, bool) {
	value, ok := f.data[key]
	if !ok {
		if required {
			f.missing(key)
		}
		return nil, false
	}
	obj, ok := value.(map[string]any)
	if !ok {
		f.wrong(key, "an object")
		return nil, false
	}
	return obj, true
}

func (f *dataFields) list(key string, required bool) ([]any, bool) {
	value, ok := f.data[key]
	if !ok {
		if required {
			f.missing(key)
		}
		return nil, false
	}
	items, ok := value.([]any)
	if !ok {
		f.wrong(key, "an array")
		return nil, false
	}
	return items, true
}

func (f *dataFields) finish(allowed ...string) {
	if f.data == nil {
		f.v.errorf(f.code, "Value must be an object.", f.entityID, f.path)
		return
	}
	keys := make([]string, 0, len(f.data))
	for key := range f.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !containsString(allowed, key) {
			f.v.errorf(f.code, fmt.Sprintf("Unknown field %q.", key), f.entityID, join(f.path, key))
		}
	}
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func asNumber(value any) (float64, bool) {
	switch n := value.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func asIntegerLiteral(value any) (int64, bool) {
	switch n := value.(type) {
	case int64:
		return n, n >= MinSafeInteger && n <= MaxSafeInteger
	case int:
		v := int64(n)
		return v, v >= MinSafeInteger && v <= MaxSafeInteger
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || n != math.Trunc(n) || n < float64(MinSafeInteger) || n > float64(MaxSafeInteger) {
			return 0, false
		}
		return int64(n), true
	default:
		return 0, false
	}
}

func literalMatchesType(variableType string, value any) bool {
	switch variableType {
	case TypeBoolean:
		_, ok := value.(bool)
		return ok
	case TypeString:
		_, ok := value.(string)
		return ok
	case TypeNumber:
		f, ok := asNumber(value)
		return ok && isFinite(f)
	default:
		return false
	}
}

func literalMatchesTypeVersion(version int, variableType string, value any) bool {
	if version != SchemaVersionV2 {
		return literalMatchesType(variableType, value)
	}
	switch variableType {
	case TypeBool:
		_, ok := value.(bool)
		return ok
	case TypeString:
		_, ok := value.(string)
		return ok
	case TypeInteger:
		_, ok := asIntegerLiteral(value)
		return ok
	default:
		return false
	}
}
