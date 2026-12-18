package types

import (
	"encoding/json"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestNewZidFromString(t *testing.T) {
	const valid = "zid:us-east:widget:01890f3e-7c00-7cc2-98c4-dc0c0c07398f"

	t.Run("parses valid zid", func(t *testing.T) {
		z, err := NewZidFromString(valid)
		if err != nil {
			t.Fatalf("NewZidFromString(%q) error = %v", valid, err)
		}
		if z.Region() != Region("us-east") {
			t.Errorf("Region() = %q, want %q", z.Region(), "us-east")
		}
		if z.Kind() != Kind("widget") {
			t.Errorf("Kind() = %q, want %q", z.Kind(), "widget")
		}
		if got := z.ID().String(); got != "01890f3e-7c00-7cc2-98c4-dc0c0c07398f" {
			t.Errorf("ID() = %q, want %q", got, "01890f3e-7c00-7cc2-98c4-dc0c0c07398f")
		}
	})

	tests := []struct {
		name string
		id   string
	}{
		{name: "uppercase hex", id: "01890f3e-7c00-7cc2-98c4-dc0c0c0739AF"},
		{name: "invalid character", id: "01890f3e-7c00-7cc2-98c4-dc0c0c07398g"},
		{name: "wrong length", id: "01890f3e-7c00-7cc2-98c4-dc0c0c07398"},
		{name: "invalid uuid with allowed characters", id: "------------------------------------"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := "zid:us-east:widget:" + tt.id
			if z, err := NewZidFromString(input); err == nil {
				t.Errorf("NewZidFromString(%q) = %v, want error", input, z)
			}
		})
	}
}

func TestZidJSONEncoding(t *testing.T) {
	const value = `"zid:us-east:widget:01890f3e-7c00-7cc2-98c4-dc0c0c07398f"`
	z, err := NewZidFromString("zid:us-east:widget:01890f3e-7c00-7cc2-98c4-dc0c0c07398f")
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(z)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(data) != value {
		t.Errorf("json.Marshal() = %s, want %s", data, value)
	}

	var decoded Zid
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if decoded.String() != z.String() {
		t.Errorf("decoded Zid = %q, want %q", decoded.String(), z.String())
	}
}

func TestZidYAMLEncoding(t *testing.T) {
	const value = "zid:us-east:widget:01890f3e-7c00-7cc2-98c4-dc0c0c07398f\n"
	z, err := NewZidFromString("zid:us-east:widget:01890f3e-7c00-7cc2-98c4-dc0c0c07398f")
	if err != nil {
		t.Fatal(err)
	}

	data, err := yaml.Marshal(z)
	if err != nil {
		t.Fatalf("yaml.Marshal() error = %v", err)
	}
	if string(data) != value {
		t.Errorf("yaml.Marshal() = %q, want %q", data, value)
	}

	var decoded Zid
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("yaml.Unmarshal() error = %v", err)
	}
	if decoded.String() != z.String() {
		t.Errorf("decoded Zid = %q, want %q", decoded.String(), z.String())
	}
}
