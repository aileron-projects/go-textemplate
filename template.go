package textemplate

import (
	"bytes"
	"io"
	"maps"
	"regexp"
	"strings"
)

// tagRe is the regular expression for a tag name, including surrounding spaces.
const tagRe = ` *[0-9a-zA-Z_\-]+(?:\.[A-Za-z0-9_\-]+)* *`

// TagFunc returns the value for the given tag.
// It returns found=false if the tag has no value.
type TagFunc func(tag string) (value []byte, found bool)

// segment is a part of the template.
// It represents either a fixed text or a tag.
type segment struct {
	isTag bool   // isTag is true if this segment is a tag to be resolved.
	tag   string // tag is the tag name.
	value []byte // value is the fixed text of this segment. Used only when isTag is false.
}

// New parses the template tpl and returns a new [Template].
// start and end are the brackets that enclose tags, such as "{{" and "}}".
// Tag names must match the pattern `[0-9a-zA-Z_\-]+(?:\.[0-9a-zA-Z_\-]+)*`.
// Brackets escaped in the form of [regexp.QuoteMeta] are treated as literal text.
func New(tpl string, start, end string) *Template {
	qStart := regexp.QuoteMeta(start)
	qEnd := regexp.QuoteMeta(end)
	re := regexp.MustCompile(qStart + tagRe + qEnd)

	unescape := func(s string) []byte {
		s = strings.ReplaceAll(s, qStart, start)
		s = strings.ReplaceAll(s, qEnd, end)
		return []byte(s)
	}

	segs := []*segment{}
	bufSize := 0 // Estimated initial buffer size.
	pos := 0
	for _, ids := range re.FindAllStringIndex(tpl, -1) {
		tagStart, tagEnd := ids[0], ids[1]
		fixedVal := unescape(tpl[pos:tagStart])
		tagVal := strings.TrimSpace(tpl[tagStart+len(start) : tagEnd-len(end)])
		bufSize += len(fixedVal) + 16 // Reserve 16 bytes for each tag value.
		segs = append(segs, &segment{value: fixedVal})
		segs = append(segs, &segment{isTag: true, tag: tagVal})
		pos = tagEnd
	}
	if pos < len(tpl) {
		segs = append(segs, &segment{value: unescape(tpl[pos:])})
	}

	return &Template{
		tagStart: start,
		tagEnd:   end,
		segs:     segs,
		bufSize:  bufSize,
	}
}

// Template is a simple text template.
// Use [New] to create a new Template.
// Template supports the following value types.
//
//   - string
//   - []byte
//   - bool
//   - int, int8, int16, int32, int64
//   - uint, uint8, uint16, uint32, uint64
//   - float32, float64
//   - complex64, complex128
//   - interface{ String() string }
//   - interface{ Bytes() []byte }
//   - interface{ Append([]byte) []byte }
//   - func() string
//   - func() []byte
//   - others: formatted with fmt.Append
type Template struct {
	tagStart string         // tagStart is the tag start marker.
	tagEnd   string         // tagEnd is the tag end marker.
	segs     []*segment     // segs is the segment list.
	bufSize  int            // bufSize is the initial buffer size.
	defaults map[string]any // defaults are the default tag values.

	// notFound is called when no value was found for a tag.
	notFound func(io.Writer, string) error
}

// WithDefaults registers default values to the template.
// Default values are used when a tag value is not found in the values
// given to the Execute methods.
// WithDefaults can be called multiple times.
// If a key is already registered, its value is overwritten.
// Currently, there is no way to remove registered values.
func (t *Template) WithDefaults(values map[string]any) {
	if len(values) == 0 {
		return
	}
	if t.defaults == nil {
		t.defaults = make(map[string]any, len(values))
	}
	maps.Copy(t.defaults, values)
}

// WithNotFound registers a not-found handler to the template.
// notFound is called as a fallback when no value, including default values,
// was found for a tag. It receives the writer and the tag name.
// If WithNotFound is called multiple times, the last handler is used.
// Use WithNotFound(nil) to remove the registered handler.
// Without a handler, the tag is output as it is.
func (t *Template) WithNotFound(notFound func(io.Writer, string) error) {
	t.notFound = notFound
}

// Execute executes the template with the given values and returns the result.
// See [Template] for supported data types.
func (t *Template) Execute(m map[string]any) ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 0, t.bufSize))
	err := t.execute(buf, m, nil)
	return buf.Bytes(), err
}

// MustExecute is like [Template.Execute] but panics if an error occurs.
func (t *Template) MustExecute(m map[string]any) []byte {
	b, err := t.Execute(m)
	mustNil(err)
	return b
}

// ExecuteString executes the template with the given values and returns the result as a string.
// See [Template] for supported data types.
func (t *Template) ExecuteString(m map[string]any) (string, error) {
	buf := bytes.NewBuffer(make([]byte, 0, t.bufSize))
	err := t.execute(buf, m, nil)
	return buf.String(), err
}

// MustExecuteString is like [Template.ExecuteString] but panics if an error occurs.
func (t *Template) MustExecuteString(m map[string]any) string {
	s, err := t.ExecuteString(m)
	mustNil(err)
	return s
}

// ExecuteFunc executes the template with the tag function tf and returns the result.
func (t *Template) ExecuteFunc(tf TagFunc) ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 0, t.bufSize))
	err := t.execute(buf, nil, tf)
	return buf.Bytes(), err
}

// MustExecuteFunc is like [Template.ExecuteFunc] but panics if an error occurs.
func (t *Template) MustExecuteFunc(tf TagFunc) []byte {
	b, err := t.ExecuteFunc(tf)
	mustNil(err)
	return b
}

// ExecuteFuncString executes the template with the tag function tf and returns the result as a string.
func (t *Template) ExecuteFuncString(tf TagFunc) (string, error) {
	buf := bytes.NewBuffer(make([]byte, 0, t.bufSize))
	err := t.execute(buf, nil, tf)
	return buf.String(), err
}

// MustExecuteFuncString is like [Template.ExecuteFuncString] but panics if an error occurs.
func (t *Template) MustExecuteFuncString(tf TagFunc) string {
	s, err := t.ExecuteFuncString(tf)
	mustNil(err)
	return s
}

// ExecuteWriter executes the template with the given values and writes the result to w.
// Note that w.Write may be called multiple times.
// See [Template] for supported data types.
func (t *Template) ExecuteWriter(w io.Writer, m map[string]any) error {
	return t.execute(w, m, nil)
}

// ExecuteWriterFunc executes the template with the tag function tf and writes the result to w.
// Note that w.Write may be called multiple times.
func (t *Template) ExecuteWriterFunc(w io.Writer, tf TagFunc) error {
	return t.execute(w, nil, tf)
}

func (t *Template) execute(w io.Writer, m map[string]any, tf TagFunc) (err error) {
	var found bool
	buf := make([]byte, 0, 32) // Reusable buffer.
	for _, s := range t.segs {
		if !s.isTag {
			if _, err = w.Write(s.value); err != nil {
				return err
			}
			continue
		}
		if m != nil {
			if buf, found = appendTagValue(buf[:0], m, s.tag); found {
				if _, err = w.Write(buf); err != nil {
					return err
				}
				continue
			}
		}
		if tf != nil {
			if b, found := tf(s.tag); found {
				if _, err = w.Write(b); err != nil {
					return err
				}
				continue
			}
		}
		if t.defaults != nil {
			if buf, found = appendTagValue(buf[:0], t.defaults, s.tag); found {
				if _, err = w.Write(buf); err != nil {
					return err
				}
				continue
			}
		}
		if t.notFound != nil {
			err = t.notFound(w, s.tag)
		} else {
			_, err = w.Write([]byte(t.tagStart + s.tag + t.tagEnd))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func mustNil(err error) {
	if err != nil {
		panic(err)
	}
}
