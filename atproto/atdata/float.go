package atdata

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Represents a non-integer number from the atproto data model.
//
// In atproto JSON, numbers are split into two distinct types: integers (digit-only
// literals) and floats (anything containing a decimal point or exponent). This
// wrapper carries the "float" half of that split so the distinction survives a
// round-trip through map[string]any.
//
// In CBOR, marshals to a float (major type 7).
type Float float64

func (f Float) MarshalJSON() ([]byte, error) {
	v := float64(f)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, fmt.Errorf("cannot marshal NaN or Inf as JSON float")
	}
	s := strconv.FormatFloat(v, 'g', -1, 64)
	// Ensure the JSON literal is recognizable as a float (atproto's
	// integer-vs-float discriminator is the presence of '.', 'e', or 'E').
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return []byte(s), nil
}
