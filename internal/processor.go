package internal

import (
	"errors"
	"strings"
)

// Image містить дані про зображення та його сирі метадані
type Image struct {
	ID   string
	Data string
}

// Storage — інтерфейс для збереження результатів (Dependency Injection)
type Storage interface {
	SaveMetadata(imageID string, metadata map[string]string) error
}

// MetadataProcessor — основний сервіс обробки
type MetadataProcessor struct {
	storage Storage
}

func NewMetadataProcessor(s Storage) *MetadataProcessor {
	return &MetadataProcessor{storage: s}
}

// ParseAndSaveMetadata — функція парсингу (з Лаб №3), яка використовує інтерфейс
func (mp *MetadataProcessor) ParseAndSaveMetadata(img Image) error {
	if img.ID == "" {
		return errors.New("empty image ID")
	}

	metadata := make(map[string]string)
	// Симулюємо парсинг рядка формату "key1:value1;key2:value2"
	pairs := strings.Split(img.Data, ";")
	for _, pair := range pairs {
		if pair == "" {
			continue
		}
		kv := strings.Split(pair, ":")
		if len(kv) != 2 {
			return errors.New("invalid metadata format")
		}
		metadata[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}

	// Викликаємо метод інтерфейсу
	return mp.storage.SaveMetadata(img.ID, metadata)
}
