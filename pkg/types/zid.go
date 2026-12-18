package types

import (
	"fmt"
	"regexp"

	"github.com/google/uuid"
)

type Kind string
type Region string

func is_valid(s string) bool {
	b, err := regexp.MatchString(string(s), "^[a-z0-9-]+$")
	return (err == nil) && b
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

func NewZidFromString(s string) (z *Zid, rerr error) {

	parts := regexp.MustCompile(zidReg).FindStringSubmatch(s)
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

func (z *Zid) Kind() Kind {
	return z.kind
}

func (z *Zid) Region() Region {
	return z.region
}

func (z *Zid) ID() uuid.UUID {
	return z.id
}

func (z *Zid) String() string {
	return fmt.Sprintf("zid:%s:%s:%s", z.region, z.kind, z.id)
}

func (z *Zid) Value() (string, error) {
	return z.String(), nil
}
