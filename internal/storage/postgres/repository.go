package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Dmitriy-495/dita-1/internal/core"
)

// Actor описывает пользователя, от имени которого выполняется операция.
//
// Пока полноценная подсистема пользователей ещё не реализована,
// идентификатор и имя пользователя передаются вызывающей стороной.
type Actor struct {
	ID        string
	Name      string
	SessionID string
}

// Repository отвечает за сохранение и получение базовых объектов Core.
//
// Он не содержит бизнес-логики конкретных типов объектов.
// Его задача — обеспечить работу с общими реквизитами и журналами.
type Repository struct {
	db *sql.DB
}

// NewRepository создаёт репозиторий поверх существующего подключения PostgreSQL.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// check проверяет готовность репозитория и данные пользователя.
func (r *Repository) check(actor Actor) error {
	if r == nil || r.db == nil {
		return errors.New("PostgreSQL repository is not initialized")
	}

	if strings.TrimSpace(actor.Name) == "" {
		return errors.New("actor name is required")
	}

	return nil
}

// nullableString преобразует пустую строку в SQL NULL.
//
// Это позволяет не передавать фиктивные UUID для ещё не реализованных
// подсистем пользователей и пользовательских сессий.
func nullableString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return value
}

// insertAudit записывает успешную операцию в журнал регистрации.
//
// Журнал регистрации не связан внешним ключом с core_objects.
// Поэтому записи аудита сохраняются даже после физического удаления объекта.
func insertAudit(
	ctx context.Context,
	tx *sql.Tx,
	actor Actor,
	object core.Object,
	operation string,
	details map[string]any,
) (string, error) {
	// Преобразуем дополнительные сведения операции в JSONB.
	if details == nil {
		details = map[string]any{}
	}

	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return "", fmt.Errorf("marshal audit details: %w", err)
	}

	var auditID string

	err = tx.QueryRowContext(ctx, `
		INSERT INTO core_audit_log (
			id,
			occurred_at,
			actor_id,
			actor_name,
			session_id,
			object_type,
			object_id,
			operation,
			result,
			details
		)
		VALUES (
			gen_random_uuid(),
			now(),
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			'SUCCESS',
			$7::jsonb
		)
		RETURNING id::text
	`,
		nullableString(actor.ID),
		actor.Name,
		nullableString(actor.SessionID),
		object.ObjectType,
		object.ID,
		operation,
		string(detailsJSON),
	).Scan(&auditID)

	if err != nil {
		return "", fmt.Errorf("insert audit record: %w", err)
	}

	return auditID, nil
}

// insertChange записывает изменение одного реквизита объекта.
//
// Старое и новое значения хранятся отдельно от журнала регистрации.
// Это позволяет в дальнейшем восстанавливать историю изменений.
func insertChange(
	ctx context.Context,
	tx *sql.Tx,
	auditID string,
	object core.Object,
	property string,
	oldValue any,
	newValue any,
) error {
	oldJSON, err := json.Marshal(oldValue)
	if err != nil {
		return fmt.Errorf("marshal old value: %w", err)
	}

	newJSON, err := json.Marshal(newValue)
	if err != nil {
		return fmt.Errorf("marshal new value: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO core_change_history (
			id,
			audit_event_id,
			object_type,
			object_id,
			property_name,
			old_value,
			new_value
		)
		VALUES (
			gen_random_uuid(),
			$1,
			$2,
			$3,
			$4,
			$5::jsonb,
			$6::jsonb
		)
	`,
		auditID,
		object.ObjectType,
		object.ID,
		property,
		string(oldJSON),
		string(newJSON),
	)

	if err != nil {
		return fmt.Errorf("insert change history: %w", err)
	}

	return nil
}

// Create сохраняет новый объект Core.
//
// Создание объекта и запись CREATE в журнал регистрации
// выполняются в одной транзакции.
func (r *Repository) Create(
	ctx context.Context,
	actor Actor,
	object core.Object,
) error {
	if err := r.check(actor); err != nil {
		return err
	}

	if strings.TrimSpace(object.ID) == "" {
		return errors.New("object ID is required")
	}

	if strings.TrimSpace(object.ObjectType) == "" {
		return errors.New("object type is required")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO core_objects (
			id,
			object_type,
			name,
			description,
			created_at,
			updated_at,
			deletion_mark
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`,
		object.ID,
		object.ObjectType,
		object.Name,
		object.Description,
		object.CreatedAt,
		object.UpdatedAt,
		object.DeletionMark,
	)

	if err != nil {
		return fmt.Errorf("insert Core object: %w", err)
	}

	_, err = insertAudit(
		ctx,
		tx,
		actor,
		object,
		"CREATE",
		nil,
	)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create transaction: %w", err)
	}

	return nil
}

// Get возвращает объект по его UUID.
//
// Чтение и регистрация READ выполняются в одной транзакции.
// Помеченные на удаление объекты остаются доступными для чтения.
func (r *Repository) Get(
	ctx context.Context,
	actor Actor,
	objectType string,
	id string,
) (core.Object, error) {
	var object core.Object

	if err := r.check(actor); err != nil {
		return object, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return object, fmt.Errorf("begin read transaction: %w", err)
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		SELECT
			id::text,
			object_type,
			name,
			description,
			created_at,
			updated_at,
			deletion_mark
		FROM core_objects
		WHERE id = $1 AND object_type = $2
	`,
		id,
		objectType,
	).Scan(
		&object.ID,
		&object.ObjectType,
		&object.Name,
		&object.Description,
		&object.CreatedAt,
		&object.UpdatedAt,
		&object.DeletionMark,
	)

	if err != nil {
		return object, fmt.Errorf("get Core object: %w", err)
	}

	_, err = insertAudit(
		ctx,
		tx,
		actor,
		object,
		"READ",
		nil,
	)
	if err != nil {
		return core.Object{}, err
	}

	if err := tx.Commit(); err != nil {
		return core.Object{}, fmt.Errorf("commit read transaction: %w", err)
	}

	return object, nil
}

// getForUpdate читает объект с блокировкой строки.
//
// FOR UPDATE защищает объект от параллельного изменения
// до завершения текущей транзакции.
func getForUpdate(
	ctx context.Context,
	tx *sql.Tx,
	objectType string,
	id string,
) (core.Object, error) {
	var object core.Object

	err := tx.QueryRowContext(ctx, `
		SELECT
			id::text,
			object_type,
			name,
			description,
			created_at,
			updated_at,
			deletion_mark
		FROM core_objects
		WHERE id = $1 AND object_type = $2
		FOR UPDATE
	`,
		id,
		objectType,
	).Scan(
		&object.ID,
		&object.ObjectType,
		&object.Name,
		&object.Description,
		&object.CreatedAt,
		&object.UpdatedAt,
		&object.DeletionMark,
	)

	if err != nil {
		return object, fmt.Errorf("lock Core object: %w", err)
	}

	return object, nil
}

// UpdateCommonFields изменяет общие реквизиты name и description.
//
// В историю записываются только действительно изменившиеся значения.

func (r *Repository) UpdateCommonFields(
	ctx context.Context,
	actor Actor,
	objectType string,
	id string,
	name string,
	description string,
	now time.Time,
) error {
	if err := r.check(actor); err != nil {
		return err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update transaction: %w", err)
	}
	defer tx.Rollback()

	// Блокируем строку объекта, чтобы параллельные изменения
	// не перезаписали результаты друг друга.
	object, err := getForUpdate(ctx, tx, objectType, id)
	if err != nil {
		return err
	}

	// Сохраняем старые значения для отдельной истории изменений.
	oldName := object.Name
	oldDescription := object.Description

	// Изменяем общие реквизиты средствами самой модели Core.
	if err := object.UpdateCommonFields(name, description, now); err != nil {
		return fmt.Errorf("update Core object fields: %w", err)
	}

	// Если значения не изменились, не создаём лишние записи
	// в журнале регистрации и истории.
	if oldName == object.Name && oldDescription == object.Description {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit unchanged update: %w", err)
		}
		return nil
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE core_objects
		SET name = $1,
		    description = $2,
		    updated_at = $3
		WHERE id = $4
	`,
		object.Name,
		object.Description,
		object.UpdatedAt,
		object.ID,
	)
	if err != nil {
		return fmt.Errorf("save Core object fields: %w", err)
	}

	auditID, err := insertAudit(
		ctx,
		tx,
		actor,
		object,
		"UPDATE",
		nil,
	)
	if err != nil {
		return err
	}

	if oldName != object.Name {
		if err := insertChange(
			ctx, tx, auditID, object,
			"name", oldName, object.Name,
		); err != nil {
			return err
		}
	}

	if oldDescription != object.Description {
		if err := insertChange(
			ctx, tx, auditID, object,
			"description", oldDescription, object.Description,
		); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update transaction: %w", err)
	}

	return nil
}

// SetDeletionMark устанавливает или снимает пометку удаления.
//
// Физически объект не удаляется.
// Для физического удаления позднее будет реализована отдельная
// процедура Core с проверкой ссылок.
func (r *Repository) SetDeletionMark(
	ctx context.Context,
	actor Actor,
	objectType string,
	id string,
	mark bool,
	now time.Time,
) error {
	if err := r.check(actor); err != nil {
		return err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin deletion mark transaction: %w", err)
	}
	defer tx.Rollback()

	// Блокируем объект на время изменения.
	object, err := getForUpdate(ctx, tx, objectType, id)
	if err != nil {
		return err
	}

	oldMark := object.DeletionMark

	// Изменяем состояние средствами модели Core.
	if err := object.SetDeletionMark(mark, now); err != nil {
		return fmt.Errorf("set Core object deletion mark: %w", err)
	}

	// Повторная установка уже установленной пометки
	// или повторное снятие пометки не создаёт лишних событий.
	if oldMark == object.DeletionMark {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit unchanged deletion mark: %w", err)
		}
		return nil
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE core_objects
		SET deletion_mark = $1,
		    updated_at = $2
		WHERE id = $3
	`,
		object.DeletionMark,
		object.UpdatedAt,
		object.ID,
	)
	if err != nil {
		return fmt.Errorf("save Core object deletion mark: %w", err)
	}

	// DELETE означает установку пометки удаления.
	// PURGE будет использоваться для физического удаления.
	operation := "DELETE"
	if !mark {
		operation = "UPDATE"
	}

	auditID, err := insertAudit(
		ctx,
		tx,
		actor,
		object,
		operation,
		nil,
	)
	if err != nil {
		return err
	}

	if err := insertChange(
		ctx,
		tx,
		auditID,
		object,
		"deletion_mark",
		oldMark,
		object.DeletionMark,
	); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit deletion mark transaction: %w", err)
	}

	return nil
}
