// Package contentfs loads and validates the file-based content catalog
// (contents/ directory). Unknown YAML keys are rejected so typos never
// silently drop fields.
package contentfs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/watawatan1984/linux-gym/src/domain/content"
)

const maxFileBytes = 1 << 20

// Load reads the whole catalog from fsys (rooted at the contents directory)
// and returns it together with every validation problem found. A non-nil
// error means the catalog must not be used.
func Load(fsys fs.FS) (*content.Catalog, error) {
	cat := &content.Catalog{
		Drills:    map[string]*content.Drill{},
		Scenarios: map[string]*content.Scenario{},
		Hashes:    map[string]string{},
		Paths:     map[string]string{},
	}
	var errs []error
	ids := map[string]string{}
	claim := func(id, where string) bool {
		if prev, dup := ids[id]; dup {
			errs = append(errs, fmt.Errorf("duplicate id %q in %s and %s", id, prev, where))
			return false
		}
		ids[id] = where
		return true
	}

	// Drills: drills/<category>/*.yaml
	drillFiles, err := globYAML(fsys, "drills")
	if err != nil {
		return nil, err
	}
	for _, p := range drillFiles {
		raw, err := readFile(fsys, p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var d content.Drill
		if err := strictUnmarshal(raw, &d); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			continue
		}
		if dir := path.Base(path.Dir(p)); string(d.Category) != dir {
			errs = append(errs, fmt.Errorf("%s: category %q does not match directory %q", p, d.Category, dir))
		}
		if err := d.Validate(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			continue
		}
		if !claim(d.ID, p) {
			continue
		}
		dd := d
		cat.Drills[d.ID] = &dd
		cat.Hashes[d.ID] = hashOf(raw)
		cat.Paths[d.ID] = p
	}

	// Scenarios: scenarios/<id>/{scenario.yaml,setup.sh,verify.sh,solution.sh,wrong.sh}
	entries, err := fs.ReadDir(fsys, "scenarios")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := path.Join("scenarios", e.Name())
		raw, err := readFile(fsys, path.Join(dir, "scenario.yaml"))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var s content.Scenario
		if err := strictUnmarshal(raw, &s); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			continue
		}
		if s.ID != e.Name() {
			errs = append(errs, fmt.Errorf("%s: id %q must equal directory name", dir, s.ID))
		}
		parts := [][]byte{raw}
		for _, f := range []struct {
			name     string
			dst      *string
			required bool
		}{{"setup.sh", &s.SetupScript, true}, {"verify.sh", &s.VerifyScript, true}, {"solution.sh", &s.SolutionScript, false}, {"wrong.sh", &s.WrongScript, false}} {
			b, err := readFile(fsys, path.Join(dir, f.name))
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) && !f.required {
					continue
				}
				errs = append(errs, err)
				continue
			}
			*f.dst = string(b)
			parts = append(parts, b)
		}
		if err := s.Validate(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			continue
		}
		if !claim(s.ID, dir) {
			continue
		}
		ss := s
		cat.Scenarios[s.ID] = &ss
		cat.Hashes[s.ID] = hashOf(bytes.Join(parts, []byte{0}))
		cat.Paths[s.ID] = dir
	}

	// Reflex cards: reflex/*.yaml, each a list of cards, file-name order.
	reflexFiles, err := globYAML(fsys, "reflex")
	if err != nil {
		return nil, err
	}
	for subject, p := range reflexFiles {
		raw, err := readFile(fsys, p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var list []content.ReflexCard
		if err := strictUnmarshal(raw, &list); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			continue
		}
		for i := range list {
			if err := list[i].Validate(); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", p, err))
				continue
			}
			list[i].Subject = subject
			if claim(list[i].ID, p) {
				cat.Reflex = append(cat.Reflex, &list[i])
			}
		}
	}

	// Dictionary: dictionary/*.yaml, each a list of entries, file-name order.
	dictFiles, err := globYAML(fsys, "dictionary")
	if err != nil {
		return nil, err
	}
	for _, p := range dictFiles {
		raw, err := readFile(fsys, p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		var list []content.DictionaryEntry
		if err := strictUnmarshal(raw, &list); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			continue
		}
		for _, entry := range list {
			if err := entry.Validate(); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", p, err))
				continue
			}
			if !claim(entry.ID, p) {
				continue
			}
			cat.Dictionary = append(cat.Dictionary, entry)
			cat.Paths[entry.ID] = p
			b, _ := yaml.Marshal(entry)
			cat.Hashes[entry.ID] = hashOf(b)
		}
	}
	errs = append(errs, cat.CrossCheck()...)
	if len(errs) > 0 {
		return nil, &LoadError{Errs: errs}
	}
	return cat, nil
}

// LoadError lists every problem in the catalog.
type LoadError struct{ Errs []error }

func (e *LoadError) Error() string {
	msgs := make([]string, len(e.Errs))
	for i, err := range e.Errs {
		msgs[i] = err.Error()
	}
	sort.Strings(msgs)
	return fmt.Sprintf("%d content problem(s):\n  - %s", len(msgs), strings.Join(msgs, "\n  - "))
}

func strictUnmarshal(raw []byte, v any) error {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("multiple YAML documents are not allowed")
	}
	return nil
}

func readFile(fsys fs.FS, p string) ([]byte, error) {
	f, err := fsys.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: not a regular file", p)
	}
	b, err := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxFileBytes {
		return nil, fmt.Errorf("%s: larger than %d bytes", p, maxFileBytes)
	}
	return b, nil
}

func globYAML(fsys fs.FS, root string) ([]string, error) {
	var out []string
	err := fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p == root {
				return fs.SkipDir
			}
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%s: symlinks are not allowed in contents", p)
		}
		if !d.IsDir() && (strings.HasSuffix(p, ".yaml") || strings.HasSuffix(p, ".yml")) {
			out = append(out, p)
		}
		return nil
	})
	sort.Strings(out)
	return out, err
}

func hashOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
