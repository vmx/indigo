package lexicon

import (
	"encoding/json"
	"testing"

	"github.com/bluesky-social/indigo/atproto/atdata"

	"github.com/stretchr/testify/assert"
)

// floatLexicon is a self-contained lexicon used to exercise the SchemaFloat
// parsing and validation paths.
const floatLexicon = `{
  "lexicon": 1,
  "id": "example.lexicon.floatRecord",
  "defs": {
    "main": {
      "type": "record",
      "key": "literal:demo",
      "record": {
        "type": "object",
        "required": ["temp"],
        "properties": {
          "temp": {"type": "float"},
          "ratio": {"type": "float", "minimum": 0.0, "maximum": 1.0},
          "pi": {"type": "float", "const": 3.14},
          "anglesRad": {"type": "float", "enum": [0.0, 1.5707963, 3.1415927]}
        }
      }
    }
  }
}`

func loadFloatCatalog(t *testing.T) Catalog {
	t.Helper()
	cat := NewBaseCatalog()
	var sf SchemaFile
	if err := json.Unmarshal([]byte(floatLexicon), &sf); err != nil {
		t.Fatalf("parsing float lexicon: %v", err)
	}
	if err := cat.AddSchemaFile(sf); err != nil {
		t.Fatalf("loading float lexicon: %v", err)
	}
	return cat
}

func TestSchemaFloatParse(t *testing.T) {
	assert := assert.New(t)

	var sf SchemaFile
	err := json.Unmarshal([]byte(floatLexicon), &sf)
	assert.NoError(err)

	def, ok := sf.Defs["main"]
	assert.True(ok)
	rec, ok := def.Inner.(SchemaRecord)
	assert.True(ok)

	tempDef, ok := rec.Record.Properties["temp"]
	assert.True(ok)
	_, ok = tempDef.Inner.(SchemaFloat)
	assert.True(ok, "temp field should parse as SchemaFloat")
}

func TestSchemaFloatValidate(t *testing.T) {
	cat := loadFloatCatalog(t)

	cases := []struct {
		name    string
		record  string
		wantErr bool
	}{
		{
			"plain float accepted",
			`{"$type":"example.lexicon.floatRecord","temp":98.6}`,
			false,
		},
		{
			"integer rejected for float field",
			`{"$type":"example.lexicon.floatRecord","temp":42}`,
			true,
		},
		{
			"float-shaped integer (1.0) accepted",
			`{"$type":"example.lexicon.floatRecord","temp":1.0}`,
			false,
		},
		{
			"in-range float accepted",
			`{"$type":"example.lexicon.floatRecord","temp":0.0,"ratio":0.5}`,
			false,
		},
		{
			"out-of-range float rejected",
			`{"$type":"example.lexicon.floatRecord","temp":0.0,"ratio":2.0}`,
			true,
		},
		{
			"const match accepted",
			`{"$type":"example.lexicon.floatRecord","temp":0.0,"pi":3.14}`,
			false,
		},
		{
			"const mismatch rejected",
			`{"$type":"example.lexicon.floatRecord","temp":0.0,"pi":3.0}`,
			true,
		},
		{
			"enum hit accepted",
			`{"$type":"example.lexicon.floatRecord","temp":0.0,"anglesRad":1.5707963}`,
			false,
		},
		{
			"enum miss rejected",
			`{"$type":"example.lexicon.floatRecord","temp":0.0,"anglesRad":2.0}`,
			true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert := assert.New(t)
			data, err := atdata.UnmarshalJSON([]byte(tc.record))
			assert.NoError(err)
			err = ValidateRecord(cat, data, "example.lexicon.floatRecord", 0)
			if tc.wantErr {
				assert.Error(err)
			} else {
				assert.NoError(err)
			}
		})
	}
}

func TestSchemaFloatCheckSchema(t *testing.T) {
	assert := assert.New(t)

	// max < min is rejected.
	bad := SchemaFloat{Type: "float", Minimum: ptrFloat(2.0), Maximum: ptrFloat(1.0)}
	assert.Error(bad.CheckSchema())

	// const + default together is rejected.
	both := SchemaFloat{Type: "float", Default: ptrFloat(1.0), Const: ptrFloat(2.0)}
	assert.Error(both.CheckSchema())

	// wrong type tag is rejected.
	wrong := SchemaFloat{Type: "integer"}
	assert.Error(wrong.CheckSchema())

	// minimal valid schema is accepted.
	ok := SchemaFloat{Type: "float"}
	assert.NoError(ok.CheckSchema())
}

func ptrFloat(f float64) *float64 { return &f }
