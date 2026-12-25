// Package content defines the learning material model (drills, scenarios,
// dictionary entries) and its validation rules. It has no dependencies on
// other layers.
package content

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Mode is the learning mode a content item belongs to.
type Mode string

const (
	ModeDrill      Mode = "drill"
	ModeScenario   Mode = "scenario"
	ModeDictionary Mode = "dictionary"
)

// Level is a 千本ノック class the learner can choose.
type Level string

const (
	LevelBeginner     Level = "beginner"
	LevelIntermediate Level = "intermediate"
	LevelAdvanced     Level = "advanced"
)

// Levels lists the classes from easiest to hardest.
var Levels = []Level{LevelBeginner, LevelIntermediate, LevelAdvanced}

// Valid reports whether l is one of Levels.
func (l Level) Valid() bool {
	return l == LevelBeginner || l == LevelIntermediate || l == LevelAdvanced
}

// LevelOf maps a drill difficulty to its class. The grading rubric is in
// specs/feature-specs/20261225-drill-classes.md.
func LevelOf(difficulty int) Level {
	switch {
	case difficulty <= 1:
		return LevelBeginner
	case difficulty == 2:
		return LevelIntermediate
	default:
		return LevelAdvanced
	}
}

// DrillCategory enumerates the drill categories defined in the product spec.
type DrillCategory string

const (
	CatFileOps  DrillCategory = "file_ops"
	CatPermUser DrillCategory = "perm_user"
	CatTextPipe DrillCategory = "text_pipe"
	CatProcSys  DrillCategory = "proc_sys"
	CatVim      DrillCategory = "vim"
	CatNano     DrillCategory = "nano"
	CatGit      DrillCategory = "git"
	CatNet      DrillCategory = "net"
	CatOps      DrillCategory = "ops"
)

// DrillCategories lists every valid drill category in display order.
var DrillCategories = []DrillCategory{CatFileOps, CatPermUser, CatTextPipe, CatProcSys, CatOps, CatNet, CatGit, CatVim, CatNano}

// ScenarioCategory enumerates scenario categories.
type ScenarioCategory string

const (
	ScnUbuntu ScenarioCategory = "ubuntu"
	ScnNAS    ScenarioCategory = "nas"
)

// Status is the publication status of a content item. Only "ready" items
// are served to learners; "draft" items are validated but never started.
type Status string

const (
	StatusReady Status = "ready"
	StatusDraft Status = "draft"
)

// Limits shared by validation and runtime.
const (
	MaxScriptBytes = 64 * 1024
	MaxTitleRunes  = 120
	MaxHints       = 5
)

var idPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ValidID reports whether id is a safe content identifier (lowercase
// kebab-case, 3..64 chars). IDs end up in container names, URLs and DB keys.
func ValidID(id string) bool {
	return len(id) >= 3 && len(id) <= 64 && idPattern.MatchString(id)
}

// Drill is one "千本ノック" exercise.
type Drill struct {
	ID         string        `yaml:"id" json:"id"`
	Category   DrillCategory `yaml:"category" json:"category"`
	Title      string        `yaml:"title" json:"title"`
	Difficulty int           `yaml:"difficulty" json:"difficulty"`
	// Core marks commands used daily in server work; new core drills are
	// served before other new drills of the same class.
	Core             bool     `yaml:"core,omitempty" json:"core"`
	EstimatedSeconds int      `yaml:"estimated_seconds" json:"estimated_seconds"`
	RelatedDocs      []string `yaml:"related_docs" json:"related_docs"`
	Prompt           string   `yaml:"prompt" json:"prompt"`
	// Answer is the learner-facing Markdown, shown only on request.
	Answer       string `yaml:"answer" json:"-"`
	SetupScript  string `yaml:"setup_script" json:"-"`
	VerifyScript string `yaml:"verify_script" json:"-"`
	// SolutionScript is never shown to learners nor sent to a learner's
	// container. CI runs it to prove that verify_script can pass.
	SolutionScript string `yaml:"solution_script" json:"-"`
	// WrongScript is a plausible mistaken answer (also never shown). CI
	// runs it to prove verify_script rejects wrong work, not only no work.
	WrongScript string   `yaml:"wrong_script" json:"-"`
	Hints       []string `yaml:"hints" json:"-"`
	Status      Status   `yaml:"status" json:"status"`
}

// Level is the class this drill belongs to.
func (d *Drill) Level() Level { return LevelOf(d.Difficulty) }

// HasAnswer reports whether this drill can reveal a learner-facing answer.
func (d *Drill) HasAnswer() bool { return strings.TrimSpace(d.Answer) != "" }

// HintLevel is a scenario hint level (1..3).
type Hint struct {
	Level int    `yaml:"level" json:"level"`
	Text  string `yaml:"text" json:"text"`
}

// Quiz is the post-clear root-cause quiz.
type Quiz struct {
	Question     string   `yaml:"question" json:"question"`
	Choices      []string `yaml:"choices" json:"choices"`
	CorrectIndex int      `yaml:"correct_index" json:"-"`
	Explanation  string   `yaml:"explanation" json:"-"`
}

// RuntimeType selects the sandbox backend.
type RuntimeType string

const (
	RuntimeDocker RuntimeType = "docker"
	RuntimeIncus  RuntimeType = "incus"
)

// ScenarioRuntime describes the sandbox a scenario needs.
type ScenarioRuntime struct {
	Type      RuntimeType `yaml:"type" json:"type"`
	BaseImage string      `yaml:"base_image" json:"base_image"`
	Limits    struct {
		CPU    string `yaml:"cpu" json:"cpu"`
		Memory string `yaml:"memory" json:"memory"`
	} `yaml:"limits" json:"limits"`
	BlockDevices struct {
		Count  int `yaml:"count" json:"count"`
		SizeMB int `yaml:"size_mb" json:"size_mb"`
	} `yaml:"block_devices" json:"block_devices"`
	// Privileged must be true for scenarios that need kernel-level
	// operations unavailable to unprivileged containers (mdadm, mounting
	// block devices). Such scenarios are refused unless the operator enables
	// them explicitly (see ADR-0005).
	Privileged bool `yaml:"privileged" json:"privileged"`
}

// Scenario is a troubleshooting / NAS lab.
type Scenario struct {
	ID          string           `yaml:"id" json:"id"`
	Category    ScenarioCategory `yaml:"category" json:"category"`
	Title       string           `yaml:"title" json:"title"`
	Difficulty  int              `yaml:"difficulty" json:"difficulty"`
	Runtime     ScenarioRuntime  `yaml:"runtime" json:"runtime"`
	RelatedDocs []string         `yaml:"related_docs" json:"related_docs"`
	Description string           `yaml:"description" json:"description"`
	Objectives  []string         `yaml:"objectives" json:"objectives"`
	Hints       []Hint           `yaml:"hints" json:"-"`
	ReviewQuiz  Quiz             `yaml:"review_quiz" json:"-"`
	Status      Status           `yaml:"status" json:"status"`

	// Loaded from sibling files (setup.sh / verify.sh / solution.sh /
	// wrong.sh). WrongScript is a plausible but incomplete fix; the quality
	// gate requires verify.sh to reject it (no false pass).
	SetupScript    string `yaml:"-" json:"-"`
	VerifyScript   string `yaml:"-" json:"-"`
	SolutionScript string `yaml:"-" json:"-"`
	WrongScript    string `yaml:"-" json:"-"`
}

// DictionaryOption is a frequently used flag.
type DictionaryOption struct {
	Flag        string `yaml:"flag" json:"flag"`
	Description string `yaml:"description" json:"description"`
}

// DictionaryExample is a copy-pasteable example.
type DictionaryExample struct {
	Label string `yaml:"label" json:"label"`
	Code  string `yaml:"code" json:"code"`
}

// DictionaryEntry is one field-reference article.
type DictionaryEntry struct {
	ID         string              `yaml:"id" json:"id"`
	Command    string              `yaml:"command" json:"command"`
	Category   string              `yaml:"category" json:"category"`
	Summary    string              `yaml:"summary" json:"summary"`
	TopOptions []DictionaryOption  `yaml:"top_options" json:"top_options"`
	Examples   []DictionaryExample `yaml:"examples" json:"examples"`
	DangerNote string              `yaml:"danger_note,omitempty" json:"danger_note,omitempty"`
}

// DictionaryCategories is the closed set of dictionary categories.
var DictionaryCategories = map[string]bool{"linux": true, "vim": true, "nano": true, "troubleshoot": true, "nas": true}

// ValidationError aggregates every problem found in one item so content
// authors get all errors at once instead of fixing them one by one.
type ValidationError struct {
	Item     string
	Problems []string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Item, strings.Join(e.Problems, "; "))
}

type problems []string

func (p *problems) addf(format string, a ...any) { *p = append(*p, fmt.Sprintf(format, a...)) }

func (p problems) err(item string) error {
	if len(p) == 0 {
		return nil
	}
	return &ValidationError{Item: item, Problems: p}
}

func checkCommon(p *problems, id, title string, difficulty int, status Status) {
	if !ValidID(id) {
		p.addf("id %q must be lowercase kebab-case (3..64 chars)", id)
	}
	if strings.TrimSpace(title) == "" {
		p.addf("title is required")
	}
	if len([]rune(title)) > MaxTitleRunes {
		p.addf("title longer than %d characters", MaxTitleRunes)
	}
	if difficulty < 1 || difficulty > 5 {
		p.addf("difficulty must be 1..5, got %d", difficulty)
	}
	if status != StatusReady && status != StatusDraft {
		p.addf("status must be %q or %q, got %q", StatusReady, StatusDraft, status)
	}
}

func checkScript(p *problems, name, script string, required bool) {
	if strings.TrimSpace(script) == "" {
		if required {
			p.addf("%s is required", name)
		}
		return
	}
	if len(script) > MaxScriptBytes {
		p.addf("%s exceeds %d bytes", name, MaxScriptBytes)
	}
	if strings.ContainsRune(script, '\x00') {
		p.addf("%s contains a NUL byte", name)
	}
	if !strings.HasPrefix(script, "#!") {
		p.addf("%s must start with a shebang line", name)
	}
	if !strings.Contains(script, "set -euo pipefail") && !strings.Contains(script, "set -eu") {
		p.addf("%s must enable strict mode (set -euo pipefail)", name)
	}
}

// Validate checks a drill. ready drills must carry a solution so CI can
// prove the verify script is passable.
func (d *Drill) Validate() error {
	var p problems
	if d.Status == "" {
		d.Status = StatusReady
	}
	checkCommon(&p, d.ID, d.Title, d.Difficulty, d.Status)
	if !validDrillCategory(d.Category) {
		p.addf("unknown category %q", d.Category)
	}
	if d.EstimatedSeconds < 5 || d.EstimatedSeconds > 3600 {
		p.addf("estimated_seconds must be 5..3600, got %d", d.EstimatedSeconds)
	}
	if strings.TrimSpace(d.Prompt) == "" {
		p.addf("prompt is required")
	}
	checkScript(&p, "setup_script", d.SetupScript, true)
	checkScript(&p, "verify_script", d.VerifyScript, true)
	checkScript(&p, "solution_script", d.SolutionScript, d.Status == StatusReady)
	checkScript(&p, "wrong_script", d.WrongScript, d.Status == StatusReady)
	if len(d.Hints) == 0 {
		p.addf("at least one hint is required")
	}
	if len(d.Hints) > MaxHints {
		p.addf("at most %d hints allowed", MaxHints)
	}
	return p.err("drill " + d.ID)
}

func validDrillCategory(c DrillCategory) bool {
	for _, v := range DrillCategories {
		if v == c {
			return true
		}
	}
	return false
}

// Validate checks a scenario.
func (s *Scenario) Validate() error {
	var p problems
	if s.Status == "" {
		s.Status = StatusDraft
	}
	checkCommon(&p, s.ID, s.Title, s.Difficulty, s.Status)
	if s.Category != ScnUbuntu && s.Category != ScnNAS {
		p.addf("unknown category %q", s.Category)
	}
	switch s.Runtime.Type {
	case RuntimeIncus:
		if !ValidID(s.Runtime.BaseImage) {
			p.addf("runtime.base_image %q must be a kebab-case image alias", s.Runtime.BaseImage)
		}
	case RuntimeDocker:
		if s.Runtime.BlockDevices.Count > 0 || s.Runtime.Privileged {
			p.addf("docker runtime supports neither block devices nor privileged mode")
		}
	default:
		p.addf("runtime.type must be incus or docker, got %q", s.Runtime.Type)
	}
	if n := s.Runtime.BlockDevices.Count; n < 0 || n > 4 {
		p.addf("runtime.block_devices.count must be 0..4, got %d", n)
	}
	if s.Runtime.BlockDevices.Count > 0 {
		if sz := s.Runtime.BlockDevices.SizeMB; sz < 16 || sz > 1024 {
			p.addf("runtime.block_devices.size_mb must be 16..1024, got %d", sz)
		}
		if !s.Runtime.Privileged {
			p.addf("block devices require runtime.privileged: true (mdadm/mount are not possible unprivileged)")
		}
	}
	if strings.TrimSpace(s.Description) == "" {
		p.addf("description is required")
	}
	if len(s.Objectives) == 0 {
		p.addf("at least one objective is required")
	}
	seen := map[int]bool{}
	for _, h := range s.Hints {
		if h.Level < 1 || h.Level > 3 {
			p.addf("hint level must be 1..3, got %d", h.Level)
		}
		if seen[h.Level] {
			p.addf("duplicate hint level %d", h.Level)
		}
		seen[h.Level] = true
	}
	for lvl := 1; lvl <= 3; lvl++ {
		if !seen[lvl] {
			p.addf("missing hint level %d", lvl)
		}
	}
	q := s.ReviewQuiz
	if strings.TrimSpace(q.Question) == "" || len(q.Choices) < 2 || len(q.Choices) > 6 {
		p.addf("review_quiz needs a question and 2..6 choices")
	} else if q.CorrectIndex < 0 || q.CorrectIndex >= len(q.Choices) {
		p.addf("review_quiz.correct_index %d out of range", q.CorrectIndex)
	}
	checkScript(&p, "setup.sh", s.SetupScript, true)
	checkScript(&p, "verify.sh", s.VerifyScript, true)
	checkScript(&p, "solution.sh", s.SolutionScript, s.Status == StatusReady)
	checkScript(&p, "wrong.sh", s.WrongScript, s.Status == StatusReady)
	return p.err("scenario " + s.ID)
}

// HintsUpTo returns the hints whose level is <= level, ordered by level.
func (s *Scenario) HintsUpTo(level int) []Hint {
	out := make([]Hint, 0, 3)
	for l := 1; l <= level && l <= 3; l++ {
		for _, h := range s.Hints {
			if h.Level == l {
				out = append(out, h)
			}
		}
	}
	return out
}

// Validate checks a dictionary entry.
func (e *DictionaryEntry) Validate() error {
	var p problems
	if !ValidID(e.ID) {
		p.addf("id %q must be lowercase kebab-case", e.ID)
	}
	if strings.TrimSpace(e.Command) == "" {
		p.addf("command is required")
	}
	if !DictionaryCategories[e.Category] {
		p.addf("unknown category %q", e.Category)
	}
	if strings.TrimSpace(e.Summary) == "" {
		p.addf("summary is required")
	}
	if len(e.Examples) == 0 {
		p.addf("at least one example is required")
	}
	for i, ex := range e.Examples {
		if strings.TrimSpace(ex.Code) == "" {
			p.addf("examples[%d].code is empty", i)
		}
	}
	return p.err("dictionary " + e.ID)
}

// ErrNotFound is returned when a content item does not exist or is not ready.
var ErrNotFound = errors.New("content not found")

// Catalog is the read-only, validated set of all content.
type Catalog struct {
	Drills     map[string]*Drill
	Scenarios  map[string]*Scenario
	Dictionary []DictionaryEntry
	// Reflex holds the typing cards in file order.
	Reflex []*ReflexCard
	// Hashes maps item id to a SHA-256 of its source files (change detection).
	Hashes map[string]string
	// Paths maps item id to its path relative to the contents root.
	Paths map[string]string
}

// Drill returns a ready drill.
func (c *Catalog) Drill(id string) (*Drill, error) {
	d, ok := c.Drills[id]
	if !ok || d.Status != StatusReady {
		return nil, ErrNotFound
	}
	return d, nil
}

// Scenario returns a ready scenario.
func (c *Catalog) Scenario(id string) (*Scenario, error) {
	s, ok := c.Scenarios[id]
	if !ok || s.Status != StatusReady {
		return nil, ErrNotFound
	}
	return s, nil
}

// DictionaryEntry returns an entry by id.
func (c *Catalog) DictionaryEntry(id string) (*DictionaryEntry, error) {
	for i := range c.Dictionary {
		if c.Dictionary[i].ID == id {
			return &c.Dictionary[i], nil
		}
	}
	return nil, ErrNotFound
}

// CrossCheck validates references between items (related_docs must point to
// existing dictionary entries). It returns every problem found.
func (c *Catalog) CrossCheck() []error {
	dict := map[string]bool{}
	for _, e := range c.Dictionary {
		dict[e.ID] = true
	}
	var errs []error
	errs = append(errs, c.duplicateDrills()...)
	for _, d := range c.Drills {
		for _, r := range d.RelatedDocs {
			if !dict[r] {
				errs = append(errs, fmt.Errorf("drill %s: related_docs %q does not exist", d.ID, r))
			}
		}
	}
	for _, s := range c.Scenarios {
		for _, r := range s.RelatedDocs {
			if !dict[r] {
				errs = append(errs, fmt.Errorf("scenario %s: related_docs %q does not exist", s.ID, r))
			}
		}
	}
	return errs
}

// duplicateDrills reports drills that repeat another drill's prompt
// (whitespace and case folded) or its exact setup+verify pair: padding a
// drill set with copies would inflate its size without adding practice.
func (c *Catalog) duplicateDrills() []error {
	ids := make([]string, 0, len(c.Drills))
	for id := range c.Drills {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	byPrompt := map[string]string{}
	byScript := map[string]string{}
	var errs []error
	for _, id := range ids {
		d := c.Drills[id]
		p := strings.ToLower(strings.Join(strings.Fields(d.Prompt), " "))
		if other, ok := byPrompt[p]; ok {
			errs = append(errs, fmt.Errorf("drill %s: same prompt as %s", id, other))
		} else {
			byPrompt[p] = id
		}
		k := d.SetupScript + "\x00" + d.VerifyScript
		if other, ok := byScript[k]; ok {
			errs = append(errs, fmt.Errorf("drill %s: same setup and verify scripts as %s", id, other))
		} else {
			byScript[k] = id
		}
	}
	return errs
}
