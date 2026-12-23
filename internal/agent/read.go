package agent

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
)

// Read takes the JSON object out of an answer into a struct. Small slips are
// mended here, because asking again costs a whole answer: a comma too many, a
// line break inside a text, a missing bracket at the end, or a value of the
// wrong kind ("outline": true where a colour is wanted).
func Read(answer string, into any) error {
	raw := object(answer)
	if raw == "" {
		return errors.New("the AI did not answer in the form Mascut needs")
	}
	err := json.Unmarshal([]byte(raw), into)
	if err == nil {
		return nil
	}
	var loose any
	if json.Unmarshal([]byte(raw), &loose) != nil {
		if json.Unmarshal([]byte(mend(raw)), &loose) != nil {
			return err
		}
	}
	good, ok := suit(loose, reflect.TypeOf(into).Elem())
	if !ok {
		return err
	}
	data, e := json.Marshal(good)
	if e != nil {
		return err
	}
	reflect.ValueOf(into).Elem().SetZero()
	return json.Unmarshal(data, into)
}

// object cuts the JSON object out of an answer. One that was cut off runs to
// the end.
func object(s string) string {
	from := strings.Index(s, "{")
	if from < 0 {
		return ""
	}
	s = s[from:]
	depth, quoted := 0, false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case quoted && c == '\\':
			i++
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '{' || c == '[':
			depth++
		case c == '}' || c == ']':
			if depth--; depth == 0 {
				return s[:i+1]
			}
		}
	}
	return s
}

// mend repairs JSON that a strict reader refuses: comments, commas before a
// bracket, line breaks inside a text, brackets that do not match.
func mend(s string) string {
	var b strings.Builder
	var open []byte
	quoted := false
	comma := false // held back until something follows it
	put := func(c byte) {
		if comma && c != '}' && c != ']' {
			b.WriteByte(',')
		}
		comma = false
		b.WriteByte(c)
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quoted {
			switch {
			case c == '\\' && i+1 < len(s):
				b.WriteByte(c)
				i++
				b.WriteByte(s[i])
			case c == '\n':
				b.WriteString(`\n`)
			case c == '\t':
				b.WriteString(`\t`)
			case c == '\r':
			default:
				b.WriteByte(c)
				quoted = c != '"'
			}
			continue
		}
		switch c {
		case ' ', '\n', '\t', '\r':
		case '/':
			if i+1 < len(s) && s[i+1] == '/' {
				for i < len(s) && s[i] != '\n' {
					i++
				}
			}
		case ',':
			comma = b.Len() > 0
		case '"':
			quoted = true
			put(c)
		case '{', '[':
			open = append(open, c+2) // } and ] stand two after { and [
			put(c)
		case '}', ']':
			// One left open further in is closed first; one too many is left out.
			at := strings.LastIndexByte(string(open), c)
			if at < 0 {
				continue
			}
			for len(open) > at {
				put(open[len(open)-1])
				open = open[:len(open)-1]
			}
			if len(open) == 0 {
				return b.String()
			}
		default:
			put(c)
		}
	}
	if quoted {
		b.WriteByte('"')
	}
	for i := len(open) - 1; i >= 0; i-- {
		put(open[i])
	}
	return b.String()
}

// suit makes a value fit a Go type. What cannot be made to fit is left out,
// so that one odd field does not cost the whole answer.
func suit(v any, t reflect.Type) (any, bool) {
	if v == nil {
		return nil, true
	}
	if reflect.PointerTo(t).Implements(reflect.TypeFor[json.Unmarshaler]()) {
		data, err := json.Marshal(v)
		return v, err == nil && json.Unmarshal(data, reflect.New(t).Interface()) == nil
	}
	switch t.Kind() {
	case reflect.Pointer:
		return suit(v, t.Elem())
	case reflect.Interface:
		return v, true
	case reflect.String:
		switch x := v.(type) {
		case string:
			return x, true
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64), true
		case []any: // lines of code, or one word in a list
			var lines []string
			for _, l := range x {
				if s, ok := l.(string); ok {
					lines = append(lines, s)
				}
			}
			return strings.Join(lines, "\n"), len(lines) > 0
		}
		return nil, false
	case reflect.Bool:
		switch x := v.(type) {
		case bool:
			return x, true
		case string:
			b, err := strconv.ParseBool(strings.ToLower(x))
			return b, err == nil
		}
		return nil, false
	case reflect.Float64, reflect.Float32, reflect.Int, reflect.Int64, reflect.Int32:
		var f float64
		switch x := v.(type) {
		case float64:
			f = x
		case string:
			var err error
			if f, err = strconv.ParseFloat(strings.TrimRight(strings.TrimSpace(x), "%s"), 64); err != nil {
				return nil, false
			}
		default:
			return nil, false
		}
		if k := t.Kind(); k != reflect.Float64 && k != reflect.Float32 {
			return int64(f), true
		}
		return f, true
	case reflect.Slice, reflect.Array:
		x, ok := v.([]any)
		if !ok {
			if _, text := v.(string); text && t.Elem().Kind() != reflect.String {
				return nil, false
			}
			x = []any{v} // one where a list is wanted
		}
		out := []any{}
		for _, e := range x {
			if g, ok := suit(e, t.Elem()); ok {
				out = append(out, g)
			}
		}
		return out, true
	case reflect.Map:
		x, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		out := map[string]any{}
		for k, e := range x {
			if g, ok := suit(e, t.Elem()); ok {
				out[k] = g
			}
		}
		return out, true
	case reflect.Struct:
		x, ok := v.(map[string]any)
		if !ok {
			return nil, false
		}
		out := map[string]any{}
		for k, e := range x {
			f, known := field(t, k)
			if !known {
				continue
			}
			if g, ok := suit(e, f); ok {
				out[k] = g
			}
		}
		return out, true
	}
	return v, true
}

// field finds the type of a struct's JSON field, also in embedded structs.
func field(t reflect.Type, name string) (reflect.Type, bool) {
	for _, f := range reflect.VisibleFields(t) {
		if f.Anonymous || !f.IsExported() {
			continue
		}
		tag, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if tag == "" {
			tag = f.Name
		}
		if strings.EqualFold(tag, name) {
			return f.Type, true
		}
	}
	return nil, false
}
