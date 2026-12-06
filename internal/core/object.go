package core

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrEmptyObjectType = errors.New("object type cannot be empty")
	ErrInvalidTime     = errors.New("operation time cannot be earlier than object creation")
)

// Object — универсальная модель объекта DITA.
//
// Все типы объектов платформы используют общие реквизиты.
// Специализированные реквизиты будут определяться конкретными типами.
type Object struct {
	// ID — глобальный идентификатор объекта.
	// Создаётся платформой и не должен изменяться.
	ID string

	// ObjectType определяет конкретный тип объекта.
	ObjectType string

	// Универсальные реквизиты объекта.
	Name        string
	Description string

	// Системные реквизиты жизненного цикла.
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletionMark bool
}

// NewObject создаёт новый объект с UUID и системными реквизитами.
//
// Время нормализуется к UTC.
// Тип объекта обязателен.
func NewObject(objectType string, now time.Time) (Object, error) {
	objectType = strings.TrimSpace(objectType)
	if objectType == "" {
		return Object{}, ErrEmptyObjectType
	}

	id, err := newUUID()
	if err != nil {
		return Object{}, fmt.Errorf("generate object UUID: %w", err)
	}

	now = now.UTC()

	return Object{
		ID:           id,
		ObjectType:   objectType,
		CreatedAt:    now,
		UpdatedAt:    now,
		DeletionMark: false,
	}, nil
}

// UpdateCommonFields изменяет универсальные реквизиты объекта.
//
// Обновление времени происходит только при фактическом изменении
// значений. Системные идентификатор и тип объекта не изменяются.
func (o *Object) UpdateCommonFields(name, description string, now time.Time) error {
	if name == o.Name && description == o.Description {
		return nil
	}

	now = now.UTC()
	if now.Before(o.CreatedAt) {
		return ErrInvalidTime
	}

	o.Name = name
	o.Description = description
	o.UpdatedAt = now

	return nil
}

// SetDeletionMark устанавливает или снимает пометку удаления.
//
// Повторная установка того же значения не изменяет UpdatedAt.
// Физического удаления этот метод не выполняет.
func (o *Object) SetDeletionMark(mark bool, now time.Time) error {
	if mark == o.DeletionMark {
		return nil
	}

	now = now.UTC()
	if now.Before(o.CreatedAt) {
		return ErrInvalidTime
	}

	o.DeletionMark = mark
	o.UpdatedAt = now

	return nil
}

// newUUID генерирует UUID версии 4 средствами стандартной библиотеки Go.
func newUUID() (string, error) {
	var data [16]byte

	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}

	// Устанавливаем версию UUID 4.
	data[6] = (data[6] & 0x0f) | 0x40

	// Устанавливаем вариант RFC 4122.
	data[8] = (data[8] & 0x3f) | 0x80

	encoded := hex.EncodeToString(data[:])

	return fmt.Sprintf(
		"%s-%s-%s-%s-%s",
		encoded[0:8],
		encoded[8:12],
		encoded[12:16],
		encoded[16:20],
		encoded[20:32],
	), nil
}
