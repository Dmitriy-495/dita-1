package core

import "github.com/Dmitriy-495/dita-1/internal/meta"

// Core — центральный объект платформы DITA.
//
// Core объединяет общие механизмы платформы.
// Прикладная функциональность конкретных решений
// не должна размещаться непосредственно в Core.
type Core struct {
	// metaRegistry хранит определения объектов платформы
	// и подключаемых модулей.
	metaRegistry *meta.Registry
}

// New создаёт новый экземпляр Core.
//
// Здесь инициализируются общие механизмы платформы.
// По мере развития DITA их состав будет расширяться.
func New() *Core {
	return &Core{
		metaRegistry: meta.NewRegistry(),
	}
}

// MetaRegistry возвращает реестр метаданных Core.
//
// Реестр принадлежит экземпляру Core и используется
// механизмами платформы и подключаемыми модулями.
func (c *Core) MetaRegistry() *meta.Registry {
	return c.metaRegistry
}
