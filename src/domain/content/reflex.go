package content

import (
	"sort"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/domain/cmdline"
)

// Limits of a reflex card.
const (
	maxReflexPrompt   = 200
	maxReflexVariants = 6
)

// ReflexCard is one command the learner repeats until it is typed fast and
// without looking (specs/feature-specs/20261225-reflex.md).
type ReflexCard struct {
	ID      string `yaml:"id"`
	Command string `yaml:"command"` // what the card trains, e.g. "systemctl"
	Level   Level  `yaml:"level"`
	Prompt  string `yaml:"prompt"`
	// Accept lists the right answers. The first one is shown as the model.
	Accept []string `yaml:"accept"`
	// Reject lists plausible mistakes; the content gate proves each one is
	// refused.
	Reject  []string `yaml:"reject"`
	Explain string   `yaml:"explain"`
	// Variants reword the card with other names: {key} in the texts above
	// is replaced. A card without variants is used as written.
	Variants []map[string]string `yaml:"variants,omitempty"`
	// Subject is the position of the card's file (files, text, services and
	// so on), set by the loader.
	Subject int `yaml:"-"`
}

// ReflexVariant is one concrete wording of a card.
type ReflexVariant struct {
	Prompt  string
	Accept  []string
	Reject  []string
	Explain string
}

// ServingOrder returns the cards of one class in the order they are met:
// one of each subject in turn, so the first round already mixes files,
// services, containers and git instead of working through one file.
func ServingOrder(cards []*ReflexCard, level Level) []*ReflexCard {
	turn := map[int]int{}
	var out []*ReflexCard
	at := map[*ReflexCard]int{}
	for _, c := range cards {
		if c.Level == level {
			at[c] = turn[c.Subject]
			turn[c.Subject]++
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if at[a] != at[b] {
			return at[a] < at[b]
		}
		return a.Subject < b.Subject
	})
	return out
}

// Count is the number of wordings of the card (at least 1).
func (c *ReflexCard) Count() int { return max(1, len(c.Variants)) }

// Variant returns wording i, wrapping around.
func (c *ReflexCard) Variant(i int) ReflexVariant {
	if len(c.Variants) == 0 {
		return ReflexVariant{c.Prompt, c.Accept, c.Reject, c.Explain}
	}
	vars := c.Variants[((i%len(c.Variants))+len(c.Variants))%len(c.Variants)]
	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, 2*len(keys))
	for _, k := range keys {
		pairs = append(pairs, "{"+k+"}", vars[k])
	}
	r := strings.NewReplacer(pairs...)
	all := func(in []string) []string {
		out := make([]string, len(in))
		for i, s := range in {
			out[i] = r.Replace(s)
		}
		return out
	}
	return ReflexVariant{r.Replace(c.Prompt), all(c.Accept), all(c.Reject), r.Replace(c.Explain)}
}

// Target is the time within which the answer counts as typed by reflex:
// 2 seconds to read and recall, then 0.3 seconds per character.
func (v ReflexVariant) Target() time.Duration {
	return 2*time.Second + time.Duration(len([]rune(v.Accept[0])))*300*time.Millisecond
}

// Validate checks a card and proves its own answers: every accepted answer
// passes, every listed mistake fails.
func (c *ReflexCard) Validate() error {
	var p problems
	if !ValidID(c.ID) {
		p.addf("id %q must be lowercase kebab-case (3..64 chars)", c.ID)
	}
	if strings.TrimSpace(c.Command) == "" {
		p.addf("command is required")
	}
	if !c.Level.Valid() {
		p.addf("level %q must be beginner, intermediate or advanced", c.Level)
	}
	if n := len([]rune(c.Prompt)); n == 0 || n > maxReflexPrompt {
		p.addf("prompt must be 1..%d characters", maxReflexPrompt)
	}
	if strings.TrimSpace(c.Explain) == "" {
		p.addf("explain is required")
	}
	if len(c.Accept) == 0 {
		p.addf("at least one accepted answer is required")
	}
	if len(c.Reject) == 0 {
		p.addf("at least one plausible mistake is required")
	}
	if len(c.Variants) > maxReflexVariants {
		p.addf("at most %d variants", maxReflexVariants)
	}
	if len(p) > 0 {
		return p.err("reflex " + c.ID)
	}
	for i := 0; i < c.Count(); i++ {
		v := c.Variant(i)
		for _, s := range append([]string{v.Prompt, v.Explain}, append(v.Accept, v.Reject...)...) {
			for _, vars := range c.Variants {
				for k := range vars {
					if strings.Contains(s, "{"+k+"}") {
						p.addf("variant %d does not set {%s}", i, k)
					}
				}
			}
		}
		for _, a := range v.Accept {
			if a != strings.TrimSpace(a) || a != cmdline.Clean(a) {
				p.addf("answer %q must be plain text a keyboard can type", a)
			}
			if ok, why := cmdline.Known(a); !ok {
				p.addf("answer %q: no comparison rules for %q (src/domain/cmdline/spec.go)", a, why)
			}
			if got := cmdline.Check(a, v.Accept[:]); got != cmdline.Correct {
				p.addf("answer %q is not accepted: %s", a, got)
			}
			if strings.Contains(v.Prompt, a) && len(a) > 3 {
				p.addf("the prompt gives the answer %q away", a)
			}
		}
		for _, r := range v.Reject {
			if got := cmdline.Check(r, v.Accept); got == cmdline.Correct {
				p.addf("the mistake %q is accepted", r)
			}
		}
	}
	return p.err("reflex " + c.ID)
}

// ReflexCard returns a card by id.
func (c *Catalog) ReflexCard(id string) (*ReflexCard, error) {
	for _, r := range c.Reflex {
		if r.ID == id {
			return r, nil
		}
	}
	return nil, ErrNotFound
}
