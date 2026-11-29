package core

import "testing"

// Проверяем, что Core создаётся и предоставляет
// работоспособный реестр метаданных.
func TestNewCreatesCoreWithMetaRegistry(t *testing.T) {
	platform := New()

	if platform == nil {
		t.Fatal("New() returned nil")
	}

	registry := platform.MetaRegistry()

	if registry == nil {
		t.Fatal("MetaRegistry() returned nil")
	}
}

// Проверяем, что повторное обращение к Core возвращает
// один и тот же принадлежащий ему экземпляр реестра.
func TestMetaRegistryReturnsSameInstance(t *testing.T) {
	platform := New()

	first := platform.MetaRegistry()
	second := platform.MetaRegistry()

	if first != second {
		t.Fatal("MetaRegistry() returned different instances")
	}
}
