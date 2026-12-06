package main

import (
	"log"

	"github.com/Dmitriy-495/dita-1/internal/core"
)

// main — точка входа исполняемого приложения DITA.
//
// Здесь создаётся Core — фундамент платформы.
// В дальнейшем здесь будет запускаться жизненный цикл DITA.
func main() {
	// Инициализируем ядро платформы.
	platform := core.New()

	// Получаем реестр метаданных, принадлежащий Core.
	registry := platform.MetaRegistry()

	// Сообщаем о готовности платформенного фундамента.
	log.Printf(
		"DITA 1.0.0: Core initialized, metadata definitions: %d",
		len(registry.List()),
	)
}
