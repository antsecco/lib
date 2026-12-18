package types

import (
	"testing"

	"github.com/google/uuid"
)

func TestKindRegionIsValid(t *testing.T) {
	for _, s := range []string{"widget", "us-east-1", "a"} {
		if !Kind(s).IsValid() || !Region(s).IsValid() {
			t.Errorf("%q should be valid", s)
		}
	}
	for _, s := range []string{"", "Widget", "us_east", "a:b", "a b"} {
		if Kind(s).IsValid() || Region(s).IsValid() {
			t.Errorf("%q should be invalid", s)
		}
	}
}

func TestNewZidValidatesSegments(t *testing.T) {
	if _, err := NewZid("US", "widget"); err == nil {
		t.Error("want error for invalid region")
	}
	if _, err := NewZid("us-east", "wid:get"); err == nil {
		t.Error("want error for invalid kind")
	}
	z, err := NewZid("us-east", "widget")
	if err != nil {
		t.Fatal(err)
	}
	if err := z.Validate(); err != nil {
		t.Errorf("Validate() = %v", err)
	}
}

func TestZidValidate(t *testing.T) {
	if err := (Zid{}).Validate(); err == nil {
		t.Error("uninitialized Zid should be invalid")
	}
	if err := (Zid{region: "us-east", kind: "widget", id: uuid.New()}).Validate(); err == nil {
		t.Error("uuid v4 should be invalid")
	}
	if err := (Zid{region: "US", kind: "widget", id: uuid.Must(uuid.NewV7())}).Validate(); err == nil {
		t.Error("bad region should be invalid")
	}
}

func TestZidValueScan(t *testing.T) {
	const s = "zid:us-east:widget:01890f3e-7c00-7cc2-98c4-dc0c0c07398f"
	z, err := NewZidFromString(s)
	if err != nil {
		t.Fatal(err)
	}
	v, err := z.Value()
	if err != nil || v != s {
		t.Fatalf("Value() = %v, %v; want %q", v, err, s)
	}
	if _, err := (Zid{}).Value(); err == nil {
		t.Error("Value() of uninitialized Zid should fail")
	}

	for _, src := range []any{s, []byte(s), *z, z} {
		var got Zid
		if err := got.Scan(src); err != nil {
			t.Fatalf("Scan(%T) error = %v", src, err)
		}
		if got != *z {
			t.Errorf("Scan(%T) = %v, want %v", src, got, z)
		}
	}

	for _, src := range []any{nil, "zid:bad", 42, Zid{}, (*Zid)(nil)} {
		if err := new(Zid).Scan(src); err == nil {
			t.Errorf("Scan(%v) should fail", src)
		}
	}
}
