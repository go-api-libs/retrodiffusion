package retrodiffusion

import (
	"fmt"
	"strconv"
	"strings"
	"uuid"
)

// Error is what the API says went wrong: its message, with the code and the request it was, or every message there is,
// each with where in the request it is.
func (e Error) Error() string {
	switch d := e.Detail; {
	case d.ErrorWithCode != nil:
		if d.ErrorWithCode.RequestID == uuid.Nil() {
			return fmt.Sprintf("%s (code: %s)", d.ErrorWithCode.Message, d.ErrorWithCode.Code)
		}

		return fmt.Sprintf("%s (code: %s, request ID: %s)", d.ErrorWithCode.Message, d.ErrorWithCode.Code, d.ErrorWithCode.RequestID)
	case len(d.ErrorsWithLocation) > 0:
		msgs := make([]string, len(d.ErrorsWithLocation))
		for i, l := range d.ErrorsWithLocation {
			msgs[i] = l.message()
		}

		return strings.Join(msgs, "; ")
	default:
		return d.String
	}
}

// message is the message after where it is, as "body.width: field required (value_error.missing)".
func (e ErrorWithLocation) message() string {
	b := &strings.Builder{}

	for i, loc := range e.Loc {
		if i > 0 {
			b.WriteByte('.')
		}

		if loc.Int != nil {
			b.WriteString(strconv.Itoa(*loc.Int))
		} else {
			b.WriteString(loc.String)
		}
	}

	if len(e.Loc) > 0 {
		b.WriteString(": ")
	}

	b.WriteString(e.Msg)

	if e.Type != "" {
		fmt.Fprintf(b, " (%s)", e.Type)
	}

	return b.String()
}
