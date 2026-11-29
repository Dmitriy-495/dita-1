package meta

import (
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidDefinition сообщает, что определение метаданных
// не прошло обязательную проверку.
var ErrInvalidDefinition = errors.New("invalid metadata definition")

// Definition описывает зарегистрированное в DITA определение.
//
// На первом этапе определение содержит только свою принадлежность
// модулю и техническое имя.
//
// В дальнейшем сюда будут добавляться описания свойств, событий
// и другие характеристики объектов. Сейчас намеренно не вводим
// неподтверждённые правила их устройства.
type Definition struct {
	// Module — техническое имя модуля, которому принадлежит определение.
	// Например, это может быть модуль ядра или модуль конфигурации.
	Module string

	// Name — техническое имя определения внутри своего модуля.
	Name string
}

// Validate проверяет минимальные требования к определению.
//
// Пока мы проверяем только наличие имени модуля и самого определения.
// Формат технических имён и дополнительные ограничения будут
// определены отдельно, когда появятся соответствующие требования.
func (d Definition) Validate() error {
	if strings.TrimSpace(d.Module) == "" {
		return fmt.Errorf("%w: module name is empty", ErrInvalidDefinition)
	}

	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("%w: definition name is empty", ErrInvalidDefinition)
	}

	return nil
}
