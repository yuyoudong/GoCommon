package v1

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// TimestampUnixMilli is a wrapper around time.Time which supports correct
// marshaling to YAML and JSON. Wrappers are provided for many of factory
// methods that the time package offers.
type TimestampUnixMilli struct {
	time.Time
}

// NewTimestampUnixMilli returns a wrapped instance of the provided time
func NewTimestampUnixMilli(t time.Time) TimestampUnixMilli {
	return TimestampUnixMilli{t}
}

// IsZero returns true if the value is nil or time is zero
func (t *TimestampUnixMilli) IsZero() bool {
	if t == nil {
		return true
	}
	return t.Time.IsZero()
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (t *TimestampUnixMilli) UnmarshalJSON(b []byte) error {
	if len(b) == 4 && string(b) == "null" {
		t.Time = time.Time{}
		return nil
	}

	var s int64
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	t.Time = time.UnixMilli(s).Local()
	return nil
}

// MarshalJSON  implements the json.Marshaler interface.
func (t TimestampUnixMilli) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		// Encode unset/nil objects as JSON's "null".
		return []byte("null"), nil
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%d", t.Time.UnixMilli())
	return buf.Bytes(), nil
}
