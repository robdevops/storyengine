package ink

import (
	"fmt"
	"strconv"
	"strings"
)

// Component is one step of a path: an index into a container's content,
// "^" for the parent, or a name.
type Component struct {
	Index int    // the index, or -1 for a name or "^"
	Name  string // the name, or "^"; empty for an index
}

// IsIndex reports whether c is an index.
func (c Component) IsIndex() bool { return c.Index >= 0 }

// IsParent reports whether c is "^".
func (c Component) IsParent() bool { return c.Index < 0 && c.Name == "^" }

func (c Component) String() string {
	if c.IsIndex() {
		return strconv.Itoa(c.Index)
	}
	return c.Name
}

// Path is a parsed path string (Path.cs:117-148).
type Path struct {
	Relative   bool
	Components []Component
}

// ParsePath parses a path string: a leading "." makes it relative, and the
// rest is split on "."; a part that reads as an integer is an index, "^"
// the parent, anything else a name. The empty string is the absolute path
// of the root.
func ParsePath(s string) (Path, error) {
	var p Path
	if s == "" {
		return p, nil
	}
	if s[0] == '.' {
		p.Relative = true
		s = s[1:]
		if s == "" {
			return p, nil
		}
	}
	for _, part := range strings.Split(s, ".") {
		if part == "" {
			return Path{}, fmt.Errorf("path %q has an empty component", s)
		}
		// Only a part starting with a digit or a sign can be an integer;
		// asking Atoi about the others would make an error value each.
		if c := part[0]; c >= '0' && c <= '9' || c == '+' || c == '-' {
			if n, err := strconv.Atoi(part); err == nil {
				if n < 0 {
					return Path{}, fmt.Errorf("path %q has a negative index", s)
				}
				p.Components = append(p.Components, Component{Index: n})
				continue
			}
		}
		p.Components = append(p.Components, Component{Index: -1, Name: part})
	}
	return p, nil
}

func (p Path) String() string {
	parts := make([]string, len(p.Components))
	for i, c := range p.Components {
		parts[i] = c.String()
	}
	s := strings.Join(parts, ".")
	if p.Relative {
		return "." + s
	}
	return s
}

// ResolvePath finds the object path names, as seen from from (Object.cs:
// 109-125). An absolute path starts at the root. A relative path resolved
// from a container starts at that container; from any other object it
// starts at the object's parent container, and its leading "^" is dropped,
// so ".^" names the container the object is in.
func ResolvePath(from *Object, path string) (*Object, error) {
	if from == nil {
		return nil, fmt.Errorf("resolving %q from no object", path)
	}
	p, err := ParsePath(path)
	if err != nil {
		return nil, err
	}
	if !p.Relative {
		return ContentAtPath(from.Root(), p.Components)
	}
	start := from
	comps := p.Components
	if from.Kind != KContainer {
		if from.Parent == nil {
			return nil, fmt.Errorf("resolving %q: %v has no parent", path, from)
		}
		if len(comps) == 0 || !comps[0].IsParent() {
			return nil, fmt.Errorf("relative path %q from %v does not start with ^", path, from)
		}
		start = from.Parent
		comps = comps[1:]
	}
	return ContentAtPath(start, comps)
}

// ContentAtPath follows comps from the container c (Container.cs:171-212):
// an index takes that element of the content, "^" the parent, and a name
// the named child. An index past the end, a missing name, a step past a
// non-container and a "^" above the root are errors.
func ContentAtPath(c *Object, comps []Component) (*Object, error) {
	obj := c
	for i, comp := range comps {
		if obj == nil || obj.Kind != KContainer {
			return nil, fmt.Errorf("path %s continues past %v, which is not a container", Path{Components: comps}, obj)
		}
		var next *Object
		switch {
		case comp.IsIndex():
			if comp.Index >= len(obj.Content) {
				return nil, fmt.Errorf("no content at index %d of %q (path %s, step %d)", comp.Index, obj.Path(), Path{Components: comps}, i+1)
			}
			next = obj.Content[comp.Index]
		case comp.IsParent():
			next = obj.Parent
			if next == nil {
				return nil, fmt.Errorf("path %s goes above the root", Path{Components: comps})
			}
		default:
			next = obj.Named[comp.Name]
			if next == nil {
				return nil, fmt.Errorf("content %q not found at path %q", comp.Name, obj.Path())
			}
		}
		obj = next
	}
	return obj, nil
}
