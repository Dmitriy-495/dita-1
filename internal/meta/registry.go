package meta

import (
	"errors"
	"sort"
	"sync"
)

// ErrAlreadyRegistered сообщает о попытке повторно зарегистрировать
// определение с тем же именем в том же модуле.
var ErrAlreadyRegistered = errors.New("metadata definition already registered")

// definitionKey — внутренний составной ключ реестра.
//
// Имя определения уникально в пределах своего модуля.
// Поэтому два разных модуля могут иметь определения с одинаковым Name.
type definitionKey struct {
	module string
	name   string
}

// Registry хранит зарегистрированные определения метаданных.
//
// На этом этапе реестр существует в памяти процесса.
// Позже мы сможем заменить или дополнить механизм хранения,
// не меняя смысл самой операции регистрации.
//
// sync.RWMutex защищает реестр от одновременного изменения и чтения
// из разных горутин.
type Registry struct {
	mu          sync.RWMutex
	definitions map[definitionKey]Definition
}

// NewRegistry создаёт пустой готовый к работе реестр.
//
// Карта создаётся сразу, чтобы Register мог безопасно добавлять
// в неё первые определения.
func NewRegistry() *Registry {
	return &Registry{
		definitions: make(map[definitionKey]Definition),
	}
}

// Register проверяет и регистрирует новое определение.
//
// Порядок работы:
//  1. Проверяем обязательные поля.
//  2. Формируем составной ключ из имени модуля и определения.
//  3. Блокируем реестр для безопасного изменения.
//  4. Проверяем, нет ли уже такого определения.
//  5. Сохраняем определение.
func (r *Registry) Register(definition Definition) error {
	if err := definition.Validate(); err != nil {
		return err
	}

	key := definitionKey{
		module: definition.Module,
		name:   definition.Name,
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.definitions[key]; exists {
		return ErrAlreadyRegistered
	}

	r.definitions[key] = definition

	return nil
}

// Get возвращает определение по имени модуля и имени определения.
//
// Второе возвращаемое значение показывает, найдено ли определение.
// Если его нет, возвращается нулевое значение Definition и false.
func (r *Registry) Get(module, name string) (Definition, bool) {
	key := definitionKey{
		module: module,
		name:   name,
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	definition, exists := r.definitions[key]

	return definition, exists
}

// List возвращает все зарегистрированные определения.
//
// Возвращается отдельный срез, а не внутренняя карта реестра.
// Поэтому вызывающий код не может изменить внутреннее состояние Registry.
//
// Сортировка обеспечивает стабильный и предсказуемый порядок результата.
func (r *Registry) List() []Definition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Definition, 0, len(r.definitions))

	for _, definition := range r.definitions {
		result = append(result, definition)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Module == result[j].Module {
			return result[i].Name < result[j].Name
		}

		return result[i].Module < result[j].Module
	})

	return result
}
