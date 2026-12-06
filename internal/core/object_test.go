package core

import (
	"errors"
	"regexp"
	"testing"
	"time"
)

func TestNewObject(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.FixedZone("test", 3*60*60))

	object, err := NewObject("Catalog", now)
	if err != nil {
		t.Fatalf("NewObject() error = %v", err)
	}

	if object.ID == "" {
		t.Fatal("object ID is empty")
	}

	uuidPattern := regexp.MustCompile(
		`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
	)

	if !uuidPattern.MatchString(object.ID) {
		t.Fatalf("invalid UUID: %s", object.ID)
	}

	if object.ObjectType != "Catalog" {
		t.Fatalf("unexpected object type: %s", object.ObjectType)
	}

	if !object.CreatedAt.Equal(now.UTC()) {
		t.Fatal("CreatedAt was not normalized to UTC")
	}

	if !object.UpdatedAt.Equal(object.CreatedAt) {
		t.Fatal("UpdatedAt must equal CreatedAt on creation")
	}

	if object.DeletionMark {
		t.Fatal("new object must not have deletion mark")
	}
}

func TestNewObjectRejectsEmptyType(t *testing.T) {
	_, err := NewObject("   ", time.Now())

	if !errors.Is(err, ErrEmptyObjectType) {
		t.Fatalf("expected ErrEmptyObjectType, got %v", err)
	}
}

func TestUpdateCommonFields(t *testing.T) {
	created := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)

	object, err := NewObject("Catalog", created)
	if err != nil {
		t.Fatal(err)
	}

	if err := object.UpdateCommonFields("Метаданные", "Описание", updated); err != nil {
		t.Fatal(err)
	}

	if object.Name != "Метаданные" {
		t.Fatalf("unexpected name: %s", object.Name)
	}

	if object.Description != "Описание" {
		t.Fatalf("unexpected description: %s", object.Description)
	}

	if !object.UpdatedAt.Equal(updated) {
		t.Fatal("UpdatedAt was not updated")
	}
}

func TestUpdateCommonFieldsWithoutChanges(t *testing.T) {
	created := time.Now().UTC()

	object, err := NewObject("Catalog", created)
	if err != nil {
		t.Fatal(err)
	}

	if err := object.UpdateCommonFields("", "", created.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if !object.UpdatedAt.Equal(created) {
		t.Fatal("UpdatedAt changed without actual changes")
	}
}

func TestUpdateCommonFieldsRejectsEarlierTime(t *testing.T) {
	created := time.Now().UTC()

	object, err := NewObject("Catalog", created)
	if err != nil {
		t.Fatal(err)
	}

	err = object.UpdateCommonFields("Новое имя", "", created.Add(-time.Minute))

	if !errors.Is(err, ErrInvalidTime) {
		t.Fatalf("expected ErrInvalidTime, got %v", err)
	}
}

func TestSetDeletionMark(t *testing.T) {
	created := time.Now().UTC()

	object, err := NewObject("Catalog", created)
	if err != nil {
		t.Fatal(err)
	}

	markedAt := created.Add(time.Minute)

	if err := object.SetDeletionMark(true, markedAt); err != nil {
		t.Fatal(err)
	}

	if !object.DeletionMark {
		t.Fatal("deletion mark was not set")
	}

	if !object.UpdatedAt.Equal(markedAt) {
		t.Fatal("UpdatedAt was not updated")
	}

	// Снимаем пометку удаления.
	unmarkedAt := markedAt.Add(time.Minute)

	if err := object.SetDeletionMark(false, unmarkedAt); err != nil {
		t.Fatal(err)
	}

	if object.DeletionMark {
		t.Fatal("deletion mark was not removed")
	}

	if !object.UpdatedAt.Equal(unmarkedAt) {
		t.Fatal("UpdatedAt was not updated after unmarking")
	}
}

func TestSetDeletionMarkIsIdempotent(t *testing.T) {
	created := time.Now().UTC()

	object, err := NewObject("Catalog", created)
	if err != nil {
		t.Fatal(err)
	}

	if err := object.SetDeletionMark(false, created.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if !object.UpdatedAt.Equal(created) {
		t.Fatal("UpdatedAt changed without changing deletion mark")
	}
}
