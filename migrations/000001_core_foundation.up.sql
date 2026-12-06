-- DITA 1.0.0
-- Core Foundation
--
-- Базовая схема хранения универсальных объектов платформы.
-- Специализированные данные будут храниться в отдельных
-- типизированных таблицах, связанных с core_objects.

-- ============================================================
-- 1. Универсальные объекты
-- ============================================================

CREATE TABLE core_objects (
    -- UUID генерируется платформой, а не базой данных.
    id UUID PRIMARY KEY,

    -- Тип объекта определяет его специализированную модель.
    object_type TEXT NOT NULL,

    -- Универсальные реквизиты.
    name TEXT,
    description TEXT,

    -- Системные реквизиты жизненного цикла.
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deletion_mark BOOLEAN NOT NULL DEFAULT FALSE,

    CONSTRAINT core_objects_type_not_empty
        CHECK (length(trim(object_type)) > 0),

    CONSTRAINT core_objects_timestamps_valid
        CHECK (updated_at >= created_at)
);

CREATE INDEX idx_core_objects_type
    ON core_objects (object_type);

CREATE INDEX idx_core_objects_deletion_mark
    ON core_objects (deletion_mark)
    WHERE deletion_mark = TRUE;


-- ============================================================
-- 2. Ссылки между объектами
-- ============================================================

CREATE TABLE core_object_references (
    id UUID PRIMARY KEY,

    -- Объект, содержащий ссылку.
    source_object_id UUID NOT NULL,

    -- Объект, на который ссылаются.
    target_object_id UUID NOT NULL,

    -- Назначение ссылки определяется конкретным типом объекта.
    reference_type TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL,

    CONSTRAINT core_references_source_fk
        FOREIGN KEY (source_object_id)
        REFERENCES core_objects (id)
        ON DELETE CASCADE,

    -- Нельзя физически удалить объект, на который ссылаются.
    CONSTRAINT core_references_target_fk
        FOREIGN KEY (target_object_id)
        REFERENCES core_objects (id)
        ON DELETE RESTRICT,

    CONSTRAINT core_references_type_not_empty
        CHECK (length(trim(reference_type)) > 0),

    CONSTRAINT core_references_no_self_reference
        CHECK (source_object_id <> target_object_id),

    CONSTRAINT core_references_unique
        UNIQUE (source_object_id, target_object_id, reference_type)
);

CREATE INDEX idx_core_references_target
    ON core_object_references (target_object_id);

CREATE INDEX idx_core_references_source
    ON core_object_references (source_object_id);


-- ============================================================
-- 3. Журнал регистрации
-- ============================================================

CREATE TABLE core_audit_log (
    id UUID PRIMARY KEY,

    occurred_at TIMESTAMPTZ NOT NULL,

    -- Идентификатор пользователя.
    -- NULL допускается для системных операций.
    actor_id UUID,

    -- Имя пользователя на момент события.
    -- Сохраняется независимо от дальнейшей судьбы учётной записи.
    actor_name TEXT,

    -- Идентификатор сеанса, если он существует.
    session_id UUID,

    -- Сохраняем тип и UUID объекта непосредственно в журнале.
    -- Внешнего ключа на core_objects намеренно нет:
    -- журнал должен переживать физическое удаление объектов.
    object_type TEXT NOT NULL,
    object_id UUID NOT NULL,

    operation TEXT NOT NULL,

    -- Успешное выполнение или отказ.
    result TEXT NOT NULL,

    -- Дополнительные сведения о событии.
    details JSONB NOT NULL DEFAULT '{}'::JSONB,

    CONSTRAINT core_audit_operation_valid
        CHECK (
            operation IN (
                'CREATE',
                'READ',
                'UPDATE',
                'DELETE',
                'PURGE'
            )
        ),

    CONSTRAINT core_audit_result_valid
        CHECK (result IN ('SUCCESS', 'FAILURE'))
);

CREATE INDEX idx_core_audit_object
    ON core_audit_log (object_type, object_id, occurred_at);

CREATE INDEX idx_core_audit_actor
    ON core_audit_log (actor_id, occurred_at);

CREATE INDEX idx_core_audit_occurred_at
    ON core_audit_log (occurred_at);


-- ============================================================
-- 4. История изменений реквизитов
-- ============================================================

CREATE TABLE core_change_history (
    id UUID PRIMARY KEY,

    -- Связь с событием UPDATE в журнале регистрации.
    audit_event_id UUID NOT NULL,

    object_type TEXT NOT NULL,
    object_id UUID NOT NULL,

    -- Имя изменённого реквизита.
    property_name TEXT NOT NULL,

    -- Старое и новое значения.
    -- JSONB позволяет хранить значения разных типов.
    old_value JSONB,
    new_value JSONB,

    CONSTRAINT core_change_history_audit_fk
        FOREIGN KEY (audit_event_id)
        REFERENCES core_audit_log (id)
        ON DELETE RESTRICT,

    CONSTRAINT core_change_history_property_not_empty
        CHECK (length(trim(property_name)) > 0)
);

CREATE INDEX idx_core_change_history_object
    ON core_change_history (object_type, object_id);

CREATE INDEX idx_core_change_history_audit
    ON core_change_history (audit_event_id);
