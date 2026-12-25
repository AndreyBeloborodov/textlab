package algorithm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

var (
	ErrEmptyTraining  = errors.New("training data is empty")
	ErrNoMatch        = errors.New("no matching suffix found")
	ErrNoContinuation = errors.New("no continuation available")
)

const (
	predictionLength = 100
	hashBase         = uint64(257)
	hashStateVersion = 1
)

type hashState struct {
	Version   int      `json:"version"`
	Documents [][]byte `json:"documents"`
}

type HashAlgorithm struct{}

func NewHashAlgorithm() Algorithm {
	return &HashAlgorithm{}
}

// Train возвращает состояние обученной модели.
// Для HashAlgorithm состоянием является сам обучающий текст.
func (a *HashAlgorithm) Train(previousState []byte, data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, ErrEmptyTraining
	}

	state := hashState{Version: hashStateVersion}
	if len(previousState) > 0 {
		if err := json.Unmarshal(previousState, &state); err != nil {
			return nil, fmt.Errorf("decode hash state: %w", err)
		}
		if state.Version != hashStateVersion || len(state.Documents) == 0 {
			return nil, errors.New("invalid hash state")
		}
	}

	document := append([]byte(nil), data...)
	state.Documents = append(state.Documents, document)

	encoded, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("encode hash state: %w", err)
	}
	return encoded, nil

}

// Predict находит самое длинное совпадение суффикса input
// с обучающим текстом state и возвращает следующие байты.
func (a *HashAlgorithm) Predict(state []byte, input []byte) ([]byte, error) {
	if len(state) == 0 {
		return nil, ErrEmptyTraining
	}

	if len(input) == 0 {
		return nil, ErrNoMatch
	}

	var model hashState
	if err := json.Unmarshal(state, &model); err != nil {
		return nil, fmt.Errorf("decode hash state: %w", err)
	}
	if model.Version != hashStateVersion || len(model.Documents) == 0 {
		return nil, errors.New("invalid hash state")
	}

	bestLength := 0
	var bestDocument []byte
	bestPosition := -1
	for _, document := range model.Documents {
		length := longestSuffixLength(document, input)
		if length > bestLength {
			bestLength = length
			suffix := input[len(input)-length:]
			bestDocument = document
			bestPosition = findLeftmost(document, suffix)
		}
	}
	if bestLength == 0 {
		return nil, ErrNoMatch
	}

	if bestPosition == -1 {
		return nil, ErrNoMatch
	}

	start := bestPosition + bestLength

	if start >= len(bestDocument) {
		return nil, ErrNoContinuation
	}

	end := start + predictionLength
	if end > len(bestDocument) {
		end = len(bestDocument)
	}

	result := make([]byte, end-start)
	copy(result, bestDocument[start:end])

	return result, nil
}

// longestSuffixLength возвращает максимальную длину суффикса input,
// который встречается в state.
func longestSuffixLength(state []byte, input []byte) int {
	maxLength := len(input)
	if len(state) < maxLength {
		maxLength = len(state)
	}

	powers := make([]uint64, maxLength+1)
	powers[0] = 1

	for i := 1; i <= maxLength; i++ {
		powers[i] = powers[i-1] * hashBase
	}

	// Проверяем суффиксы input длиной от 1 до maxLength.
	// Для каждого размера проверка ищет вхождение в state.
	low := 1
	high := maxLength
	best := 0

	for low <= high {
		mid := low + (high-low)/2
		suffix := input[len(input)-mid:]

		if containsSubstring(state, suffix, powers[mid-1]) {
			best = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return best
}

// containsSubstring проверяет наличие pattern в text,
// используя rolling hash и дополнительное сравнение байтов.
func containsSubstring(text []byte, pattern []byte, highestPower uint64) bool {
	length := len(pattern)
	if length == 0 || length > len(text) {
		return false
	}

	targetHash := hashBytes(pattern)

	var windowHash uint64

	for i := 0; i < length; i++ {
		windowHash = windowHash*hashBase + uint64(text[i]) + 1
	}

	if windowHash == targetHash && bytes.Equal(text[:length], pattern) {
		return true
	}

	for i := length; i < len(text); i++ {
		outgoing := uint64(text[i-length]) + 1
		incoming := uint64(text[i]) + 1

		windowHash = (windowHash-outgoing*highestPower)*hashBase + incoming

		start := i - length + 1
		if windowHash == targetHash &&
			bytes.Equal(text[start:start+length], pattern) {
			return true
		}
	}

	return false
}

// findLeftmost возвращает индекс самого левого вхождения pattern в text.
// Возвращает -1, если совпадение не найдено.
func findLeftmost(text []byte, pattern []byte) int {
	if len(pattern) == 0 || len(pattern) > len(text) {
		return -1
	}

	return bytes.Index(text, pattern)
}

// hashBytes вычисляет полиномиальный хэш последовательности байтов.
func hashBytes(data []byte) uint64 {
	var hash uint64

	for _, b := range data {
		hash = hash*hashBase + uint64(b) + 1
	}

	return hash
}
