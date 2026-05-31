package internal

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// StorageMock — фейкова реалізація нашого інтерфейсу через testify/mock
type StorageMock struct {
	mock.Mock
}

func (m *StorageMock) SaveMetadata(imageID string, metadata map[string]string) error {
	args := m.Called(imageID, metadata)
	return args.Error(0)
}

// ==========================================
// ЕТАП 1: UNIT-ТЕСТУВАННЯ ТА MOCKING
// ==========================================
func TestParseAndSaveMetadata_Success(t *testing.T) {
	// Створюємо екземпляр моку
	mockStorage := new(StorageMock)

	// Очікуємо, що метод SaveMetadata буде викликаний з конкретними параметрами і поверне nil
	mockStorage.On("SaveMetadata", "img42", map[string]string{"Format": "PNG", "Size": "1024"}).Return(nil)

	processor := NewMetadataProcessor(mockStorage)
	img := Image{
		ID:   "img42",
		Data: "Format:PNG;Size:1024",
	}

	// Виконуємо тест
	err := processor.ParseAndSaveMetadata(img)

	// Перевірки за допомогою testify/assert
	assert.NoError(t, err)
	// Перевіряємо, чи викликався метод інтерфейсу насправді
	mockStorage.AssertExpectations(t)
}

// ParseRawData — функція парсингу метаданих (з Лаб №3)
func ParseRawData(data string) (map[string]string, error) {
	if len(data) > 500 {
		return nil, errors.New("input string is too long")
	}

	res := make(map[string]string)
	pairs := strings.Split(data, ";")
	for _, p := range pairs {
		if p == "" {
			continue
		}

		kv := strings.Split(p, ":")
		if len(kv) != 2 {
			return nil, errors.New("invalid metadata pair format")
		}

		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])

		if key == "" {
			return nil, errors.New("empty metadata key")
		}

		res[key] = val
	}
	return res, nil
}

// FuzzParseRawData — автоматичний пошук панік
func FuzzParseRawData(f *testing.F) {
	f.Add("Format:JPG;Size:2048")
	f.Add("Camera:Sony;ISO:400;Exposure:1/125")
	f.Add("   Width : 1920 ; Height : 1080   ")
	f.Add("")

	f.Fuzz(func(t *testing.T, data string) {
		_, _ = ParseRawData(data)
	})
}

// Неоптимізована версія з Лаб №3 (виділяє багато пам'яті через strings.Split)
func ParseOld(data string) int {
	return len(strings.Split(data, ";"))
}

// Оптимізована версія (працює без алокацій пам'яті в купі)
func ParseOptimized(data string) int {
	count := 1
	for i := 0; i < len(data); i++ {
		if data[i] == ';' {
			count++
		}
	}
	return count
}

// Бенчмарк для старої версії коду
func BenchmarkParseOld(b *testing.B) {
	input := "Format:PNG;Size:1024;Author:Daxarchik;Location:Kyiv;Year:2026;Device:iPhone"
	for i := 0; i < b.N; i++ {
		ParseOld(input)
	}
}

// Бенчмарк для оптимізованої версії коду
func BenchmarkParseOptimized(b *testing.B) {
	input := "Format:PNG;Size:1024;Author:Daxarchik;Location:Kyiv;Year:2026;Device:iPhone"
	for i := 0; i < b.N; i++ {
		ParseOptimized(input)
	}
}
