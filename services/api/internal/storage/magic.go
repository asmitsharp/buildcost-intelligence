package storage

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// MaxUploadBytes enforces the 100 MB per-file limit from FR-004 / NFR-004.
const MaxUploadBytes int64 = 100 * 1024 * 1024

var (
	// ErrEmptyFile is returned for 0-byte uploads.
	ErrEmptyFile = errors.New("file is empty (0 bytes)")
	// ErrFileTooLarge is returned when file exceeds 100 MB.
	ErrFileTooLarge = errors.New("file exceeds 100 MB upload limit")
	// ErrUnsupportedFormat is returned for extensions or magic signatures outside V1 scope.
	ErrUnsupportedFormat = errors.New("unsupported file format or spoofed magic header")
)

// ValidateMagicBytes inspects file extension and binary magic header bytes to prevent spoofed uploads.
func ValidateMagicBytes(filename string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", ErrEmptyFile
	}
	if int64(len(data)) > MaxUploadBytes {
		return "", ErrFileTooLarge
	}

	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(filename)))
	switch ext {
	case ".pdf":
		// %PDF- may appear within first 1024 bytes per PDF spec
		head := data
		if len(head) > 1024 {
			head = head[:1024]
		}
		if !bytes.Contains(head, []byte("%PDF-")) {
			return "", fmt.Errorf("%w: invalid PDF magic signature", ErrUnsupportedFormat)
		}
		return "application/pdf", nil

	case ".xlsx":
		if len(data) < 4 || !bytes.Equal(data[:4], []byte{'P', 'K', 0x03, 0x04}) {
			return "", fmt.Errorf("%w: invalid XLSX OOXML zip signature", ErrUnsupportedFormat)
		}
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil

	case ".docx":
		if len(data) < 4 || !bytes.Equal(data[:4], []byte{'P', 'K', 0x03, 0x04}) {
			return "", fmt.Errorf("%w: invalid DOCX OOXML zip signature", ErrUnsupportedFormat)
		}
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document", nil

	case ".xls":
		oleHeader := []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
		if len(data) < 8 || !bytes.Equal(data[:8], oleHeader) {
			return "", fmt.Errorf("%w: invalid legacy XLS OLE2 signature", ErrUnsupportedFormat)
		}
		return "application/vnd.ms-excel", nil

	case ".dwg":
		if len(data) < 4 || !bytes.Equal(data[:4], []byte("AC10")) {
			return "", fmt.Errorf("%w: invalid DWG AC10xx signature", ErrUnsupportedFormat)
		}
		return "application/acad", nil

	case ".dxf":
		if !utf8.Valid(data) {
			return "", fmt.Errorf("%w: DXF must be valid ASCII/UTF-8 text", ErrUnsupportedFormat)
		}
		head := string(data)
		if len(head) > 4096 {
			head = head[:4096]
		}
		if !strings.Contains(head, "SECTION") && !strings.Contains(string(data), "ENTITIES") {
			return "", fmt.Errorf("%w: missing DXF SECTION/ENTITIES markers", ErrUnsupportedFormat)
		}
		return "application/dxf", nil

	case ".csv":
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return "", fmt.Errorf("%w: CSV must be valid UTF-8 text without NUL bytes", ErrUnsupportedFormat)
		}
		return "text/csv", nil

	case ".png":
		pngSig := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
		if len(data) < 8 || !bytes.Equal(data[:8], pngSig) {
			return "", fmt.Errorf("%w: invalid PNG magic header", ErrUnsupportedFormat)
		}
		return "image/png", nil

	case ".jpg", ".jpeg":
		if len(data) < 3 || data[0] != 0xFF || data[1] != 0xD8 || data[2] != 0xFF {
			return "", fmt.Errorf("%w: invalid JPEG magic header", ErrUnsupportedFormat)
		}
		return "image/jpeg", nil

	default:
		return "", fmt.Errorf("%w: extension %q not allowed", ErrUnsupportedFormat, ext)
	}
}
