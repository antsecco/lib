package types

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"regexp"

	"github.com/google/uuid"
)

type Kind string
type Region string

var segmentRe = regexp.MustCompile("^[a-z0-9-]+$")

func is_valid(s string) bool {
	return segmentRe.MatchString(s)
}

func (k Kind) IsValid() bool {
	return is_valid(string(k))
}

func (r Region) IsValid() bool {
	return is_valid(string(r))
}

type Zid struct {
	kind   Kind
	region Region
	id     uuid.UUID
}

func NewZid(region Region, kind Kind) (*Zid, error) {
	if !region.IsValid() {
		return nil, fmt.Errorf("zid: invalid region %q", region)
	}
	if !kind.IsValid() {
		return nil, fmt.Errorf("zid: invalid kind %q", kind)
	}
	if u, err := uuid.NewV7(); err != nil {
		return nil, err
	} else {
		return &Zid{
			region: region,
			kind:   kind,
			id:     u,
		}, nil
	}
}

func NewMustZid(region Region, kind Kind) *Zid {
	if z, err := NewZid(region, kind); err != nil {
		panic(err)
	} else {
		return z
	}
}

const zidReg = "^zid:([0-9a-z-]+):([0-9a-z-]+):([0-9a-f-]{36})$"

var zidRe = regexp.MustCompile(zidReg)

func NewZidFromString(s string) (z *Zid, rerr error) {

	parts := zidRe.FindStringSubmatch(s)
	if parts == nil {
		return nil, fmt.Errorf("zid (%s): invalid format", s)
	}

	r, k, i := parts[1], parts[2], parts[3]
	u, err := uuid.Parse(i)
	if err != nil {
		return nil, fmt.Errorf("zid (%s): invalid uuid %w", s, err)
	}
	if u.Version() != 7 {
		return nil, fmt.Errorf("zid (%s): invalid uuid version %d", s, u.Version())
	}
	return &Zid{region: Region(r), kind: Kind(k), id: u}, nil
}

func (z Zid) Kind() Kind {
	return z.kind
}

func (z Zid) Region() Region {
	return z.region
}

func (z Zid) ID() uuid.UUID {
	return z.id
}

func (z Zid) String() string {
	return fmt.Sprintf("zid:%s:%s:%s", z.region, z.kind, z.id)
}

func (z Zid) Validate() error {
	if !z.region.IsValid() {
		return fmt.Errorf("zid (%s): invalid region %q", z, z.region)
	}
	if !z.kind.IsValid() {
		return fmt.Errorf("zid (%s): invalid kind %q", z, z.kind)
	}
	if z.id.Version() != 7 {
		return fmt.Errorf("zid (%s): invalid uuid version %d", z, z.id.Version())
	}
	return nil
}

func (z Zid) Value() (driver.Value, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}
	return z.String(), nil
}

func (z *Zid) Scan(src any) error {
	var s string
	switch v := src.(type) {
	case string:
		s = v
	case []byte:
		s = string(v)
	case nil:
		return errors.New("zid: cannot scan NULL into Zid")
	default:
		return fmt.Errorf("zid: cannot scan %T into Zid", src)
	}
	parsed, err := NewZidFromString(s)
	if err != nil {
		return err
	}
	*z = *parsed
	return nil
}
