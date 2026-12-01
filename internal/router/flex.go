package router

import (
	"fmt"
	"strings"
)

// flexNum accepts JSON numbers and numeric strings (GL returns some counters as strings).
type flexNum float64

func (f *flexNum) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	var v float64
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	if _, err := fmt.Sscan(s, &v); err != nil {
		*f = 0
		return nil
	}
	*f = flexNum(v)
	return nil
}

// flexBool accepts true/false, 0/1 and their string forms.
type flexBool bool

func (f *flexBool) UnmarshalJSON(b []byte) error {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(string(b)), `"`)) {
	case "true", "1", "yes", "on":
		*f = true
	default:
		*f = false
	}
	return nil
}
