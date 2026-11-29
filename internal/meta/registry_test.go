package meta

import (
	"errors"
	"reflect"
	"testing"
)

// Проверяем полный базовый цикл:
// создание реестра, регистрацию определения и его получение.
func TestRegistryRegisterAndGet(t *testing.T) {
	registry := NewRegistry()

	want := Definition{
		Module: "core",
		Name:   "object",
	}

	if err := registry.Register(want); err != nil {
		t.Fatalf("Register() returned unexpected error: %v", err)
	}

	got, exists := registry.Get("core", "object")
	if !exists {
		t.Fatal("Get() did not find registered definition")
	}

	if got != want {
		t.Fatalf("Get() = %#v, want %#v", got, want)
	}
}

// Проверяем, что нельзя дважды зарегистрировать одно определение
// в пределах одного и того же модуля.
func TestRegistryRejectsDuplicateDefinition(t *testing.T) {
	registry := NewRegistry()

	definition := Definition{
		Module: "core",
		Name:   "object",
	}

	if err := registry.Register(definition); err != nil {
		t.Fatalf("first Register() returned unexpected error: %v", err)
	}

	err := registry.Register(definition)
	if !errors.Is(err, ErrAlreadyRegistered) {
		t.Fatalf("second Register() error = %v, want %v", err, ErrAlreadyRegistered)
	}
}

// Проверяем, что разные модули могут иметь определения
// с одинаковым техническим именем.
func TestRegistryAllowsSameNameInDifferentModules(t *testing.T) {
	registry := NewRegistry()

	definitions := []Definition{
		{Module: "core", Name: "object"},
		{Module: "catalogs", Name: "object"},
	}

	for _, definition := range definitions {
		if err := registry.Register(definition); err != nil {
			t.Fatalf("Register(%#v) returned unexpected error: %v", definition, err)
		}
	}

	if got := len(registry.List()); got != 2 {
		t.Fatalf("List() length = %d, want 2", got)
	}
}

// Проверяем, что некорректные определения не попадают в реестр.
func TestRegistryRejectsInvalidDefinition(t *testing.T) {
	tests := []struct {
		name       string
		definition Definition
	}{
		{
			name:       "empty module",
			definition: Definition{Name: "object"},
		},
		{
			name:       "empty name",
			definition: Definition{Module: "core"},
		},
		{
			name:       "empty module and name",
			definition: Definition{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := NewRegistry()

			err := registry.Register(test.definition)
			if !errors.Is(err, ErrInvalidDefinition) {
				t.Fatalf("Register() error = %v, want %v", err, ErrInvalidDefinition)
			}

			if got := len(registry.List()); got != 0 {
				t.Fatalf("List() length = %d, want 0", got)
			}
		})
	}
}

// Проверяем, что List возвращает определения в стабильном порядке.
func TestRegistryListIsSorted(t *testing.T) {
	registry := NewRegistry()

	definitions := []Definition{
		{Module: "catalogs", Name: "goods"},
		{Module: "core", Name: "object"},
		{Module: "catalogs", Name: "counterparties"},
	}

	for _, definition := range definitions {
		if err := registry.Register(definition); err != nil {
			t.Fatalf("Register() returned unexpected error: %v", err)
		}
	}

	want := []Definition{
		{Module: "catalogs", Name: "counterparties"},
		{Module: "catalogs", Name: "goods"},
		{Module: "core", Name: "object"},
	}

	if got := registry.List(); !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %#v, want %#v", got, want)
	}
}

// Проверяем, что изменение полученного списка не изменяет реестр.
func TestRegistryListReturnsIndependentSlice(t *testing.T) {
	registry := NewRegistry()

	definition := Definition{
		Module: "core",
		Name:   "object",
	}

	if err := registry.Register(definition); err != nil {
		t.Fatalf("Register() returned unexpected error: %v", err)
	}

	list := registry.List()
	list[0].Name = "changed"

	got, exists := registry.Get("core", "object")
	if !exists || got != definition {
		t.Fatalf("registry was changed through List(): got %#v, exists %v", got, exists)
	}
}
