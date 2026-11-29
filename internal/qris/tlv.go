package qris

import (
	"fmt"
	"strconv"
	"strings"
)

// Tag is one EMVCo TLV element. Children is filled for nested tags
// 26-51 (Merchant Account Information) and 62 (Additional Data).
type Tag struct {
	ID       string
	Value    string
	Children []Tag
}

// IsNested reports whether the tag's value is itself a TLV stream.
func IsNested(id string) bool {
	if id == "62" {
		return true
	}
	n, err := strconv.Atoi(id)
	return err == nil && n >= 26 && n <= 51
}

// ParseTLV parses a TLV string into an ordered list of tags.
// It returns an error on truncation or a bad length field.
func ParseTLV(s string) ([]Tag, error) {
	var tags []Tag
	for i := 0; i < len(s); {
		if i+4 > len(s) {
			return nil, fmt.Errorf("TLV terpotong di posisi %d: sisa %q", i, s[i:])
		}
		id := s[i : i+2]
		n, err := strconv.Atoi(s[i+2 : i+4])
		if err != nil {
			return nil, fmt.Errorf("panjang tidak valid untuk tag %s di posisi %d", id, i)
		}
		if i+4+n > len(s) {
			return nil, fmt.Errorf("tag %s panjang %d melebihi sisa payload", id, n)
		}
		val := s[i+4 : i+4+n]
		t := Tag{ID: id, Value: val}
		if IsNested(id) {
			children, err := ParseTLV(val)
			if err == nil {
				t.Children = children
			}
		}
		tags = append(tags, t)
		i += 4 + n
	}
	return tags, nil
}

// BuildTLV serialises tags back to a TLV string (children are ignored;
// Value must already contain the nested encoding).
func BuildTLV(tags []Tag) string {
	var b strings.Builder
	for _, t := range tags {
		fmt.Fprintf(&b, "%s%02d%s", t.ID, len(t.Value), t.Value)
	}
	return b.String()
}

// BuildNested serialises sub-tags into the value of a nested tag.
func BuildNested(children []Tag) string { return BuildTLV(children) }

// Find returns the first tag with id, or nil.
func Find(tags []Tag, id string) *Tag {
	for i := range tags {
		if tags[i].ID == id {
			return &tags[i]
		}
	}
	return nil
}

// FindChild returns the first child with id, or "".
func FindChild(t *Tag, id string) string {
	if t == nil {
		return ""
	}
	for _, c := range t.Children {
		if c.ID == id {
			return c.Value
		}
	}
	return ""
}

// Sub returns the value of sub-tag id inside a nested tag, or "".
func Sub(tags []Tag, parent, id string) string {
	return FindChild(Find(tags, parent), id)
}
