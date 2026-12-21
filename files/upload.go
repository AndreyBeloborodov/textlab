// Package files provides validation for uploaded text files.
package files

import (
	"errors"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const MaxUploadSize int64 = 10 << 20 // 10 MiB

var (
	ErrInvalidName = errors.New("file name must have a .txt extension")
	ErrTooLarge    = errors.New("file exceeds the maximum size")
	ErrInvalidUTF8 = errors.New("file must use UTF-8 encoding")
	ErrEmpty       = errors.New("file must not be empty")
	ErrNilReader   = errors.New("file reader must not be nil")
)

// Upload contains a validated text file. Content preserves the original text,
// including leading and trailing whitespace.
type Upload struct {
	Name    string
	Content string
}

// Validator reads and validates uploaded files.
type Validator interface {
	Read(name string, src io.Reader) (Upload, error)
}

// TextUploadValidator validates UTF-8 TXT files up to MaxUploadSize.
type TextUploadValidator struct{}

// NewTextUploadValidator creates a validator for uploaded TXT files.
func NewTextUploadValidator() *TextUploadValidator {
	return &TextUploadValidator{}
}

// Read reads a file while enforcing its size limit, then validates its name,
// encoding, and non-empty content.
func (v *TextUploadValidator) Read(name string, src io.Reader) (Upload, error) {
	if src == nil {
		return Upload{}, ErrNilReader
	}

	if !strings.EqualFold(filepath.Ext(name), ".txt") {
		return Upload{}, ErrInvalidName
	}

	content, err := io.ReadAll(io.LimitReader(src, MaxUploadSize+1))
	if err != nil {
		return Upload{}, err
	}
	if int64(len(content)) > MaxUploadSize {
		return Upload{}, ErrTooLarge
	}
	if !utf8.Valid(content) {
		return Upload{}, ErrInvalidUTF8
	}
	if strings.TrimSpace(string(content)) == "" {
		return Upload{}, ErrEmpty
	}

	return Upload{
		Name:    filepath.Base(name),
		Content: string(content),
	}, nil
}
