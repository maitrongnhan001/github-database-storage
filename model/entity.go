package model

import (
	"encoding/json"
	"fmt"
	"maps"
)

// Entity is a dynamic JSON object. When decoded with encoding/json, numbers
// become float64, as with unmarshaling into map[string]any.
type Entity struct {
	fields map[string]any
}

// NewEntity returns an empty document.
func NewEntity() Entity {
	return Entity{fields: make(map[string]any)}
}

// EntityFromMap returns an Entity with a defensive copy of m.
func EntityFromMap(m map[string]any) Entity {
	if m == nil {
		return NewEntity()
	}
	return Entity{fields: maps.Clone(m)}
}

// ParseEntity decodes a JSON object into an Entity.
func ParseEntity(data []byte) (Entity, error) {
	var e Entity
	if err := json.Unmarshal(data, &e); err != nil {
		return Entity{}, err
	}
	return e, nil
}

// MustParseEntity decodes data like ParseEntity and panics on error.
func MustParseEntity(data []byte) Entity {
	e, err := ParseEntity(data)
	if err != nil {
		panic(err)
	}
	return e
}

// Get returns the value for key and whether it was present.
func (e Entity) Get(key string) (any, bool) {
	if e.fields == nil {
		return nil, false
	}
	v, ok := e.fields[key]
	return v, ok
}

// Set assigns key to v, mutating the receiver.
func (e *Entity) Set(key string, v any) {
	if e.fields == nil {
		e.fields = make(map[string]any)
	}
	e.fields[key] = v
}

// MarshalJSON implements json.Marshaler.
func (e Entity) MarshalJSON() ([]byte, error) {
	if e.fields == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(e.fields)
}

// UnmarshalJSON implements json.Unmarshaler.
func (e *Entity) UnmarshalJSON(data []byte) error {
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	if m == nil {
		m = make(map[string]any)
	}
	e.fields = m
	return nil
}

// UnmarshalEntities re-marshals each entity to JSON and unmarshals into T.
func UnmarshalEntities[T any](entities []Entity) ([]T, error) {
	out := make([]T, 0, len(entities))
	for i, ent := range entities {
		b, err := json.Marshal(ent)
		if err != nil {
			return nil, fmt.Errorf("entity %d: marshal: %w", i, err)
		}
		var t T
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, fmt.Errorf("entity %d: unmarshal: %w", i, err)
		}
		out = append(out, t)
	}
	return out, nil
}
