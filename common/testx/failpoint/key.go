package failpoint

import (
	"context"
	"reflect"
)

var errorType = reflect.TypeFor[error]()

// KeyOf associates a key with its failpoint type.
type KeyOf[F any] interface {
	AnyKey
	// NewFailpoint returns a failpoint for the key, which is off.
	NewFailpoint() F
}

// AnyKey is a key of any kind.
type AnyKey interface {
	Name() string
	anyKey()
}

// Switch is a failpoint key for taking an alternate branch.
type Switch struct {
	key Key[bool]
}

// NewSwitch declares a named switch. It panics on duplicate names, wildcards, or an empty name or
// description. An empty name is reserved for the zero key.
func NewSwitch(name, description string, opts ...KeyOption) Switch {
	declare(name, description, nil, opts)
	return Switch{key: Key[bool]{name: name}}
}

// Name returns the failpoint name.
func (k Switch) Name() string {
	return k.key.name
}

// Description says where the failpoint fires and what tests use it for, as given to NewSwitch. It
// is empty for an undeclared key.
func (k Switch) Description() string {
	return k.key.Description()
}

func (k Switch) String() string {
	return k.key.name
}

func (k Switch) anyKey() {}

// NewFailpoint returns a failpoint for the switch, which is off.
func (k Switch) NewFailpoint() *SwitchFailpoint {
	return &SwitchFailpoint{engine: k.key.NewFailpoint()}
}

// Trip reports whether an On registration or a switch rule fires. A matching registration
// overrides rules, even if disabled. Otherwise the first matching rule decides.
//
// A nil Registry has no failpoints and no rules. See Registry.NeverExecuted for execution tracking.
func (k Switch) Trip(registry *Registry, scope ...ScopeValue) bool {
	if registry == nil {
		return false
	}
	fp, result := registry.resolve(k.key.name, scope)
	if fp == nil {
		return result.fired
	}
	typed, ok := fp.(*Failpoint[bool])
	if !ok {
		return false
	}
	on, _, _ := typed.execute(context.Background(), registry, nil, scope)
	return on
}

// FaultKey is a failpoint key for injecting an error or delay.
type FaultKey struct {
	key Key[error]
}

// NewFaultKey declares a fault key with the same name and description requirements as NewSwitch.
func NewFaultKey(name, description string, opts ...KeyOption) FaultKey {
	declare(name, description, errorType, opts)
	return FaultKey{key: Key[error]{name: name}}
}

// Name returns the failpoint name.
func (k FaultKey) Name() string {
	return k.key.Name()
}

// Description returns the declared description.
func (k FaultKey) Description() string {
	return k.key.Description()
}

func (k FaultKey) String() string {
	return k.key.String()
}

func (k FaultKey) anyKey() {}

// NewFailpoint returns a failpoint for the fault key, which is off.
func (k FaultKey) NewFailpoint() *Failpoint[error] {
	return k.key.NewFailpoint()
}

// Fail uses a matching registration or the first matching rule. It returns a configured error, or
// nil if no error is configured or a wait completes or is released. If ctx ends during a Block,
// Pause, or rule delay, Fail returns ctx.Err().
//
// A nil Registry has no failpoints or rules. See Registry.NeverExecuted for execution tracking.
func (k FaultKey) Fail(ctx context.Context, registry *Registry, scope ...ScopeValue) error {
	return k.FailWith(ctx, registry, nil, scope...)
}

// FailWith is Fail with an argument for callbacks configured by CallWith.
func (k FaultKey) FailWith(ctx context.Context, registry *Registry, arg any, scope ...ScopeValue) error {
	if registry == nil {
		return nil
	}
	fp, result := registry.resolve(k.key.name, scope)
	if fp == nil {
		if result.delay > 0 {
			return waitDelay(ctx, result.delay, nil)
		}
		return result.err
	}
	typed, ok := fp.(*Failpoint[error])
	if !ok {
		return nil
	}
	value, _, err := typed.execute(ctx, registry, arg, scope)
	if err != nil {
		return err
	}
	return value
}

// Key is the key of a failpoint that gives a call site a value of type T. Only test registrations
// fire value keys.
type Key[T any] struct {
	name string
}

// NewKey declares a value key with the same name and description requirements as NewSwitch.
// Use NewFaultKey for error keys.
func NewKey[T any](name, desc string, opts ...KeyOption) Key[T] {
	valueType := reflect.TypeFor[T]()
	if valueType == errorType {
		//nolint:forbidigo // declaring an error key with NewKey is a programming error
		panic("failpoint: use NewFaultKey for error keys")
	}
	declare(name, desc, valueType, opts)
	return Key[T]{name: name}
}

// UndeclaredKey returns an undeclared value key for internal use, such as behind a test hook.
// It stays out of the inventory and requires no description. The name must be unique.
func UndeclaredKey[T any](name string) Key[T] {
	return Key[T]{name: name}
}

// Name returns the failpoint name.
func (k Key[T]) Name() string {
	return k.name
}

// Description returns the declared description or an empty string for an undeclared key.
func (k Key[T]) Description() string {
	return declaredDescription(k.name)
}

func (k Key[T]) String() string {
	return k.name
}

func (k Key[T]) anyKey() {}

// NewFailpoint returns a failpoint for the key, which is off.
func (k Key[T]) NewFailpoint() *Failpoint[T] {
	return &Failpoint[T]{name: k.name}
}

// Execute returns the value that the failpoint for the scope sets, and true. It returns the zero
// value and false if no failpoint applies, the failpoint is off, or a blocked or paused execution resumes.
// It uses the same registration lookup as Switch.Trip.
//
// A nil Registry has no failpoints. See Registry.NeverExecuted for execution tracking.
func (k Key[T]) Execute(registry *Registry, scope ...ScopeValue) (value T, ok bool) {
	return k.ExecuteWith(registry, nil, scope...)
}

// ExecuteWith is Execute with an argument for callbacks configured by CallWith.
func (k Key[T]) ExecuteWith(registry *Registry, arg any, scope ...ScopeValue) (value T, ok bool) {
	if registry == nil {
		return value, false
	}
	fp, ok := registry.lookup(k.name, scope).(*Failpoint[T])
	if !ok {
		return value, false
	}
	value, ok, _ = fp.execute(context.Background(), registry, arg, scope)
	return value, ok
}
