package atdata

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseIntegerVsFloat(t *testing.T) {
	assert := assert.New(t)

	cases := []struct {
		name string
		in   string
		want any
	}{
		{"plain integer", `{"a":123}`, int64(123)},
		{"negative integer", `{"a":-7}`, int64(-7)},
		{"zero integer", `{"a":0}`, int64(0)},
		{"integer-valued float", `{"a":123.0}`, Float(123.0)},
		{"fractional float", `{"a":123.456}`, Float(123.456)},
		{"negative float", `{"a":-1.5}`, Float(-1.5)},
		{"scientific notation", `{"a":1.5e2}`, Float(150.0)},
		{"exponent only", `{"a":1e3}`, Float(1000.0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			obj, err := UnmarshalJSON([]byte(tc.in))
			assert.NoError(err)
			assert.Equal(tc.want, obj["a"], "value type mismatch")
		})
	}
}

func TestRoundTripPreservesNumericKind(t *testing.T) {
	assert := assert.New(t)

	in := []byte(`{"i":1,"f":1.0,"big":2.5,"sci":1e3}`)
	obj, err := UnmarshalJSON(in)
	assert.NoError(err)

	// CBOR round-trip: int stays int, float stays float.
	cbor, err := MarshalCBOR(obj)
	assert.NoError(err)
	roundtrip, err := UnmarshalCBOR(cbor)
	assert.NoError(err)
	assert.Equal(obj, roundtrip)

	// JSON round-trip: float values must serialize as JSON floats so a second
	// decode can tell them apart from integers.
	j, err := json.Marshal(obj)
	assert.NoError(err)
	roundtrip2, err := UnmarshalJSON(j)
	assert.NoError(err)
	assert.Equal(obj, roundtrip2)
}

func TestFloatMarshalJSON(t *testing.T) {
	assert := assert.New(t)

	cases := []struct {
		in   Float
		want string
	}{
		{Float(1.0), "1.0"},
		{Float(0.0), "0.0"},
		{Float(-1.0), "-1.0"},
		{Float(123.456), "123.456"},
		{Float(1.5e20), "1.5e+20"},
	}
	for _, tc := range cases {
		got, err := tc.in.MarshalJSON()
		assert.NoError(err)
		assert.Equal(tc.want, string(got))
	}
}

func TestBlobSizeRejectsFloat(t *testing.T) {
	assert := assert.New(t)

	in := []byte(`{
		"blb": {
			"$type": "blob",
			"ref": {"$link": "bafkreiccldh766hwcnuxnf2wh6jgzepf2nlu2lvcllt63eww5p6chi4ity"},
			"mimeType": "image/jpeg",
			"size": 100.5
		}
	}`)
	_, err := UnmarshalJSON(in)
	assert.Error(err)
}
