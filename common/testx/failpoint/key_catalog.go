package failpoint

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
)

var (
	keysMu       sync.Mutex
	declaredKeys = map[string]keyInfo{}
)

type keyInfo struct {
	description string
	noChaos     bool
	// valueType is nil for a Switch, error for a FaultKey, and T for a Key[T].
	valueType reflect.Type
}

// KeyOption changes how a key is declared.
type KeyOption func(*keyInfo)

// NoChaos declares a key that rules never fire. Use it for a key whose firing is not legal
// behavior of the production code, such as a test's synchronization point. A pattern skips the key
// and a rule that names it is an error; a failpoint that a test registers still fires it.
func NoChaos(info *keyInfo) {
	info.noChaos = true
}

// KeyClass distinguishes keys declared with NoChaos.
type KeyClass int

const (
	// KeyClassChaos is the default class for keys declared without NoChaos.
	// Rules also require a matching key kind.
	KeyClassChaos KeyClass = iota
	// KeyClassNoChaos is the class of a key declared with NoChaos.
	KeyClassNoChaos
)

func (c KeyClass) String() string {
	if c == KeyClassNoChaos {
		return "NoChaos"
	}
	return "Chaos"
}

// KeyKind distinguishes switches, fault keys, and generic value keys.
type KeyKind string

const (
	KeyKindSwitch KeyKind = "switch"
	KeyKindFault  KeyKind = "fault"
	KeyKindValue  KeyKind = "value"
)

// KeyInfo describes a declared key.
type KeyInfo struct {
	Name        string
	Description string
	Class       KeyClass
	Kind        KeyKind
	// ValueType is nil for a switch, error for a fault key, and T for a Key[T].
	ValueType reflect.Type
	// Switch is set for KeyKindSwitch and zero otherwise.
	Switch Switch
}

// Keys returns the declared keys sorted by name.
func Keys() []KeyInfo {
	keysMu.Lock()
	defer keysMu.Unlock()
	keys := make([]KeyInfo, 0, len(declaredKeys))
	for _, name := range slices.Sorted(maps.Keys(declaredKeys)) {
		info := declaredKeys[name]
		key := KeyInfo{Name: name, Description: info.description, ValueType: info.valueType}
		if info.noChaos {
			key.Class = KeyClassNoChaos
		}
		switch info.valueType {
		case nil:
			key.Kind = KeyKindSwitch
			key.Switch = Switch{key: Key[bool]{name: name}}
		case errorType:
			key.Kind = KeyKindFault
		default:
			key.Kind = KeyKindValue
		}
		keys = append(keys, key)
	}
	return keys
}

// A description is required so every declaration can be reported.
func declare(name, desc string, valueType reflect.Type, opts []KeyOption) {
	if name == "" {
		//nolint:forbidigo // an empty key name is a programming error
		panic("failpoint: empty key name")
	}
	if strings.Contains(name, "*") {
		//nolint:forbidigo // a name with a wildcard cannot be named exactly by a rule
		panic(fmt.Sprintf("failpoint: key %q contains \"*\", which a rule reads as a pattern", name))
	}
	if desc == "" {
		//nolint:forbidigo // an undocumented key is a programming error
		panic(fmt.Sprintf("failpoint: key %q has no description", name))
	}
	keysMu.Lock()
	defer keysMu.Unlock()
	if _, ok := declaredKeys[name]; ok {
		//nolint:forbidigo // duplicate key is a programming error
		panic(fmt.Sprintf("failpoint: duplicate key %q", name))
	}
	info := keyInfo{description: desc, valueType: valueType}
	for _, opt := range opts {
		opt(&info)
	}
	declaredKeys[name] = info
}

func declaredDescription(name string) string {
	keysMu.Lock()
	defer keysMu.Unlock()
	return declaredKeys[name].description
}

func isDeclared(name string) bool {
	keysMu.Lock()
	defer keysMu.Unlock()
	_, ok := declaredKeys[name]
	return ok
}
