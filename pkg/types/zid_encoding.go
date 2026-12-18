package types

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

func (z Zid) MarshalJSON() ([]byte, error) {
	return json.Marshal(z.String())
}

func (z *Zid) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("decode zid as string: %w", err)
	}
	parsed, err := NewZidFromString(value)
	if err != nil {
		return err
	}
	*z = *parsed
	return nil
}

func (z Zid) MarshalYAML() (interface{}, error) {
	return z.String(), nil
}

func (z *Zid) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode || node.Tag != "!!str" {
		return fmt.Errorf("decode zid: expected a YAML string")
	}
	parsed, err := NewZidFromString(node.Value)
	if err != nil {
		return err
	}
	*z = *parsed
	return nil
}
