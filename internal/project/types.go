// Package project defines the SceneKit project document, strict parsing of
// project JSON, version migration and structural validation. It has no
// dependency on Wails, storage or the frontend.
package project

// Project format versions. Version 2 adds integer/bool variable types, font
// assets and the optional project dialogueStyle record. Version 1 remains
// readable for existing projects such as examples/LockedDoor.
const (
	SchemaVersionV1 = 1
	SchemaVersionV2 = 2

	// SchemaVersion is the format written for new projects.
	SchemaVersion = SchemaVersionV2
)

// Safe integer bounds shared with the TypeScript editor.
const (
	MaxSafeInteger int64 = 9007199254740991
	MinSafeInteger int64 = -MaxSafeInteger
)

// Input limits applied before and during parsing.
const (
	MaxProjectBytes    = 16 << 20 // 16 MiB
	MaxJSONDepth       = 64
	MaxCollectionItems = 10000
	MaxCanvasDimension = 16384
	MaxDurationMs      = 24 * 60 * 60 * 1000
	MaxAssetSizeBytes  = 1 << 40 // 1 TiB
	MinEntranceMs      = 100
	MaxEntranceMs      = 1600
	MaxImageDimension  = 16384
)

// Asset kinds.
const (
	AssetImage = "image"
	AssetAudio = "audio"
	AssetVideo = "video"
	AssetFont  = "font"
)

// Dialogue entrance presets.
const (
	EntranceNone  = "none"
	EntranceFade  = "fade"
	EntranceRise  = "rise"
	EntranceSlide = "slide"
	EntrancePop   = "pop"
)

// Variable types. Boolean and Number are the legacy v1 names; Bool and Integer
// are the v2 names.
const (
	TypeBoolean = "boolean"
	TypeNumber  = "number"
	TypeString  = "string"

	TypeBool    = "bool"
	TypeInteger = "integer"
)

// Element kinds.
const (
	ElementText   = "text"
	ElementImage  = "image"
	ElementButton = "button"
	ElementPanel  = "panel"
)

// Node kinds. See docs/NODE_CATALOG.md for the complete required catalog.
const (
	NodeVisit         = "visit"
	NodeEnding        = "ending"
	NodeBranch        = "branch"
	NodeEnter         = "enter"
	NodeClick         = "click"
	NodeWaitForClick  = "waitForClick"
	NodeWait          = "wait"
	NodeExit          = "exit"
	NodeModify        = "modify"
	NodeDialogue      = "dialogue"
	NodeDialogueBlock = "dialogueBlock"
	NodeNarration     = "narration"
	NodeChoice        = "choice"
	NodeShow          = "show"
	NodeHide          = "hide"
	NodeSetText       = "setText"
	NodeSetImage      = "setImage"
	NodeSetBackground = "setBackground"
	NodePlayMusic     = "playMusic"
	NodeStopMusic     = "stopMusic"
	NodePlaySound     = "playSound"
	NodePlayVideo     = "playVideo"
)

// Diagnostic severities.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
	SeverityInfo    = "info"
)

// Validation modes.
const (
	ModeDraft = "draft"
	ModePlay  = "play"
)

// Resolution is the logical canvas size in pixels.
type Resolution struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Asset describes a project-owned media file stored below the project root.
type Asset struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Path      string `json:"path"`
	Mime      string `json:"mime"`
	SizeBytes int64  `json:"sizeBytes"`
}

// Variable is a typed story or scene variable. Initial matches Type: bool,
// int64, float64 (legacy v1 number) or string. Min and Max are required for v2
// integer variables and absent otherwise.
type Variable struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Min     *int64 `json:"min,omitempty"`
	Max     *int64 `json:"max,omitempty"`
	Initial any    `json:"initial"`
}

// DialogueStyle is the project-owned narrative overlay presentation. Geometry
// is in logical canvas pixels. BoxAssetID and FontAssetID are optional
// references to project-owned image and font assets.
type DialogueStyle struct {
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	Opacity     float64 `json:"opacity"`
	Visible     bool    `json:"visible"`
	BoxAssetID  string  `json:"boxAssetId,omitempty"`
	FontAssetID string  `json:"fontAssetId,omitempty"`
	Entrance    string  `json:"entrance"`
	DurationMs  int64   `json:"durationMs"`
}

// Scene is a reusable layout and local script graph.
type Scene struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Variables []Variable `json:"variables"`
	Elements  []Element  `json:"elements"`
	Exits     []Exit     `json:"exits"`
	Graph     Graph      `json:"graph"`
}

// Exit is a named scene port that visits route through.
type Exit struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Element is one visual layer in a scene. Props holds kind-specific fields.
type Element struct {
	ID      string         `json:"id"`
	Kind    string         `json:"kind"`
	Name    string         `json:"name"`
	X       float64        `json:"x"`
	Y       float64        `json:"y"`
	Width   float64        `json:"width"`
	Height  float64        `json:"height"`
	Visible bool           `json:"visible"`
	Locked  bool           `json:"locked"`
	Opacity float64        `json:"opacity"`
	Props   map[string]any `json:"props"`
}

// Graph is a scene-local script graph.
type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

// Node is one executable step. Data holds kind-specific fields.
type Node struct {
	ID   string         `json:"id"`
	Kind string         `json:"kind"`
	X    float64        `json:"x"`
	Y    float64        `json:"y"`
	Data map[string]any `json:"data"`
}

// Edge connects one output port of a node to another node's execution input.
type Edge struct {
	ID   string `json:"id"`
	From string `json:"from"`
	Port string `json:"port"`
	To   string `json:"to"`
}

// Story arranges visits to scenes and terminal endings.
type Story struct {
	StartID string `json:"startId"`
	Nodes   []Node `json:"nodes"`
	Edges   []Edge `json:"edges"`
}

// Project is the root document stored in project.json.
type Project struct {
	SchemaVersion int            `json:"schemaVersion"`
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Resolution    Resolution     `json:"resolution"`
	Assets        []Asset        `json:"assets"`
	Variables     []Variable     `json:"variables"`
	Scenes        []Scene        `json:"scenes"`
	Story         Story          `json:"story"`
	DialogueStyle *DialogueStyle `json:"dialogueStyle,omitempty"`
}

// Diagnostic describes one structural or playability finding.
type Diagnostic struct {
	Severity  string `json:"severity"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	EntityID  string `json:"entityId,omitempty"`
	FieldPath string `json:"fieldPath,omitempty"`
}
