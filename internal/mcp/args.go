package mcp

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

// Link is a typed link, passed to the verb as --link=rel=href.
type Link struct {
	Rel  string `json:"rel" jsonschema:"the link relation, e.g. via, predecessor-version, related"`
	Href string `json:"href" jsonschema:"an episode id or a URI"`
}

// built is a tool input turned into a verb's flags and positionals.
type built struct {
	flags []string
	pos   []string
	set   map[string]bool // flags given
	// confine keeps path fields inside the root (a remote server).
	confine bool
}

// build turns an input struct into arguments (design D2). A field tagged
// flag:"name" becomes --name=value, each list item its own; a field tagged
// pos:"" is a positional, passed after --; path:"" resolves a relative path
// against root, and with confine refuses one that does not lie inside root
// once symlinks are evaluated. Empty strings, nil pointers, false and empty lists are left
// out. Values are always joined to their flag with =, so none is read as a
// flag.
func build(in any, root string, confine bool) (built, error) {
	b := built{set: map[string]bool{}, confine: confine}
	v := reflect.ValueOf(in)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	return b, b.walk(v, root)
}

// inside resolves p against root, with symlinks evaluated, and refuses it
// unless the result lies inside root (change http-transport). For a path
// that does not exist, its deepest existing ancestor is resolved instead,
// so the verb reports the file missing as it would over stdio.
func inside(root, name, p string) (string, error) {
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	p = filepath.Clean(p)
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("%s: %v", name, err)
	}
	real, rest := p, ""
	for {
		r, err := filepath.EvalSymlinks(real)
		if err == nil {
			real = filepath.Join(r, rest)
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("%s: %v", name, err)
		}
		parent := filepath.Dir(real)
		if parent == real {
			return "", fmt.Errorf("%s: %v", name, err)
		}
		rest = filepath.Join(filepath.Base(real), rest)
		real = parent
	}
	if !within(realRoot, real) {
		return "", fmt.Errorf("%s: %q is outside the workspace", name, p)
	}
	return real, nil
}

func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func (b *built) walk(v reflect.Value, root string) error {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f, fv := t.Field(i), v.Field(i)
		if f.Anonymous {
			if err := b.walk(fv, root); err != nil {
				return err
			}
			continue
		}
		if _, ok := f.Tag.Lookup("pos"); ok {
			if s := strings.TrimSpace(fv.String()); s != "" {
				b.pos = append(b.pos, fv.String())
			}
			continue
		}
		name, ok := f.Tag.Lookup("flag")
		if !ok {
			continue
		}
		_, isPath := f.Tag.Lookup("path")
		add := func(val string) {
			b.flags = append(b.flags, "--"+name+"="+val)
			b.set[name] = true
		}
		switch x := fv.Interface().(type) {
		case string:
			if x == "" {
				continue
			}
			switch {
			case isPath && b.confine:
				p, err := inside(root, strings.Split(f.Tag.Get("json"), ",")[0], x)
				if err != nil {
					return err
				}
				x = p
			case isPath && !filepath.IsAbs(x):
				x = filepath.Join(root, x)
			}
			add(x)
		case bool:
			if x {
				b.flags = append(b.flags, "--"+name)
				b.set[name] = true
			}
		case *int:
			if x != nil {
				add(strconv.Itoa(*x))
			}
		case []string:
			for _, s := range x {
				add(s)
			}
		case []Link:
			for _, l := range x {
				if strings.TrimSpace(l.Rel) == "" || strings.TrimSpace(l.Href) == "" {
					return fmt.Errorf("links: each link needs rel and href")
				}
				add(l.Rel + "=" + l.Href)
			}
		default:
			return fmt.Errorf("internal: field %s has unsupported type %s", f.Name, f.Type)
		}
	}
	return nil
}

// Flags lists the flag names an input type maps to, for the test that
// checks each exists on its verb.
func Flags(in any) []string {
	var out []string
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.Anonymous {
				walk(f.Type)
				continue
			}
			if n, ok := f.Tag.Lookup("flag"); ok {
				out = append(out, n)
			}
		}
	}
	t := reflect.TypeOf(in)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	walk(t)
	return out
}
