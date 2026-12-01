package llm

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/bercats/smart-campaign-composer/internal/content"
)

// fields turns the JSON text of the copy, while it arrives, into the text of each field. The
// text can be cut anywhere: inside a key, inside {{first_name}}, inside an escape. A piece
// never ends inside a letter, because every Client hands over whole code points.
//
// What it emits is a draft for the screen. The complete reply is decoded again, by
// encoding/json, before anything is validated. It reads what the schema allows, an object
// whose values are strings, and nothing else.
type fields struct {
	emit     func(field, text string)
	inString bool
	escaped  bool   // a backslash came: the next byte belongs to its escape
	value    bool   // a colon came: the string is a value, not a key
	key      string // the key read last, which names the value's field
	raw      []byte // the string as the JSON writes it, as far as it is not passed on
}

// write takes the next piece of the reply.
func (f *fields) write(piece string) {
	for i := range len(piece) { // by byte: a quote or a backslash is never part of another letter
		b := piece[i]
		switch {
		case !f.inString:
			switch b {
			case '"':
				f.inString = true
			case ':':
				f.value = true
			case ',':
				f.value = false
			}
		case f.escaped:
			f.escaped = false
			f.raw = append(f.raw, b)
		case b == '"':
			f.pass(true)
			f.inString = false
		default:
			f.escaped = b == '\\'
			f.raw = append(f.raw, b)
		}
	}
	f.pass(false)
}

// pass decodes what has arrived of the string. A key is taken whole, when it is closed. A
// value is emitted as far as it can be decoded now.
func (f *fields) pass(closed bool) {
	if !f.inString || !closed && !f.value {
		return
	}
	n := len(f.raw)
	if !closed {
		n = decodable(f.raw)
	}
	var text string
	json.Unmarshal([]byte(`"`+string(f.raw[:n])+`"`), &text) // text that is not JSON is left out of the draft
	f.raw = f.raw[n:]
	switch {
	case !f.value:
		f.key = text
	case text != "" && slices.Contains([]string{content.FieldSMS, content.FieldEmailSubject, content.FieldEmailBody}, f.key):
		f.emit(f.key, text)
	}
}

// decodable returns how much of raw, the inside of a JSON string, can be decoded now: all of
// it, unless it ends inside an escape or between the two halves of a surrogate pair.
func decodable(raw []byte) int {
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' {
			continue
		}
		size := 2 // \n, \" and the like
		if i+1 < len(raw) && raw[i+1] == 'u' {
			size = 6 // ç
		}
		if i+size > len(raw) {
			return i
		}
		// \ud83d is the first half of a letter and means nothing until \ude00 has followed.
		if size == 6 && raw[i+2]|0x20 == 'd' && strings.IndexByte("89abAB", raw[i+3]) >= 0 {
			if rest := raw[i+6:]; len(rest) < 6 && strings.HasPrefix(`\u`, string(rest[:min(len(rest), 2)])) {
				return i
			}
		}
		i += size - 1
	}
	return len(raw)
}
