// Package assets validates imported media, detects its real kind from content
// and serves registered project assets through a scoped local handler.
package assets

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"scenekit/internal/project"
)

// Per-kind import bounds checked before copying or decoding.
const (
	MaxImageBytes = 64 << 20
	MaxAudioBytes = 256 << 20
	MaxVideoBytes = 2 << 30
	MaxFontBytes  = 20 << 20
)

var (
	// ErrUnsupportedMedia means the file type, suffix or content is not accepted.
	ErrUnsupportedMedia = errors.New("unsupported media")
	// ErrMediaTooLarge means the file exceeds the kind's size limit.
	ErrMediaTooLarge = errors.New("media file exceeds the size limit")
	// ErrCorruptMedia means the content does not match the declared media type.
	ErrCorruptMedia = errors.New("media file is not valid")
)

// Detected describes a validated source file ready for import.
type Detected struct {
	Kind      string
	Mime      string
	Ext       string
	SizeBytes int64
	MaxBytes  int64
	Width     int
	Height    int
}

type mediaSpec struct {
	kind     string
	mime     string
	ext      string
	maxBytes int64
	format   string
}

var extensionSpecs = map[string]mediaSpec{
	".png":  {project.AssetImage, "image/png", ".png", MaxImageBytes, "png"},
	".jpg":  {project.AssetImage, "image/jpeg", ".jpg", MaxImageBytes, "jpeg"},
	".jpeg": {project.AssetImage, "image/jpeg", ".jpeg", MaxImageBytes, "jpeg"},
	".webp": {project.AssetImage, "image/webp", ".webp", MaxImageBytes, "webp"},
	".gif":  {project.AssetImage, "image/gif", ".gif", MaxImageBytes, "gif"},
	".mp3":  {project.AssetAudio, "audio/mpeg", ".mp3", MaxAudioBytes, "mp3"},
	".wav":  {project.AssetAudio, "audio/wav", ".wav", MaxAudioBytes, "wav"},
	".ogg":  {project.AssetAudio, "audio/ogg", ".ogg", MaxAudioBytes, "ogg"},
	".mp4":  {project.AssetVideo, "video/mp4", ".mp4", MaxVideoBytes, "mp4"},
	".webm": {project.AssetVideo, "video/webm", ".webm", MaxVideoBytes, "webm"},
	".ttf":  {project.AssetFont, "font/ttf", ".ttf", MaxFontBytes, "ttf"},
}

// DetectFile validates a local source file by suffix, content signature, size
// and, for images and fonts, bounded header structure before import.
func DetectFile(path string) (Detected, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return Detected{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return Detected{}, fmt.Errorf("%w: choose a regular local file", ErrUnsupportedMedia)
	}
	ext := strings.ToLower(filepath.Ext(path))
	spec, ok := extensionSpecs[ext]
	if !ok {
		return Detected{}, fmt.Errorf("%w: %s is not a supported file type", ErrUnsupportedMedia, filepath.Base(path))
	}
	if info.Size() <= 0 {
		return Detected{}, fmt.Errorf("%w: the file is empty", ErrCorruptMedia)
	}
	if info.Size() > spec.maxBytes {
		return Detected{}, fmt.Errorf("%w: maximum size for this kind is %d MiB", ErrMediaTooLarge, spec.maxBytes>>20)
	}

	file, err := os.Open(path)
	if err != nil {
		return Detected{}, err
	}
	defer file.Close()

	header := make([]byte, 64)
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return Detected{}, err
	}
	header = header[:n]
	detected := Detected{
		Kind:      spec.kind,
		Mime:      spec.mime,
		Ext:       spec.ext,
		SizeBytes: info.Size(),
		MaxBytes:  spec.maxBytes,
	}
	switch spec.format {
	case "png", "jpeg", "gif":
		if err := checkImageMagic(spec.format, header); err != nil {
			return Detected{}, err
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return Detected{}, err
		}
		cfg, format, err := image.DecodeConfig(file)
		if err != nil || format != spec.format {
			return Detected{}, fmt.Errorf("%w: image header could not be decoded", ErrCorruptMedia)
		}
		if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > project.MaxImageDimension || cfg.Height > project.MaxImageDimension {
			return Detected{}, fmt.Errorf("%w: image dimensions must be between 1 and %d pixels", ErrUnsupportedMedia, project.MaxImageDimension)
		}
		detected.Width = cfg.Width
		detected.Height = cfg.Height
	case "webp":
		width, height, err := parseWebPDimensions(header, info.Size())
		if err != nil {
			return Detected{}, err
		}
		detected.Width = width
		detected.Height = height
	case "mp3":
		if !(len(header) >= 3 && string(header[:3]) == "ID3") && !(len(header) >= 2 && header[0] == 0xFF && header[1]&0xE0 == 0xE0) {
			return Detected{}, fmt.Errorf("%w: MP3 signature not found", ErrCorruptMedia)
		}
	case "wav":
		if len(header) < 12 || string(header[:4]) != "RIFF" || string(header[8:12]) != "WAVE" {
			return Detected{}, fmt.Errorf("%w: WAV signature not found", ErrCorruptMedia)
		}
	case "ogg":
		if len(header) < 4 || string(header[:4]) != "OggS" {
			return Detected{}, fmt.Errorf("%w: OGG signature not found", ErrCorruptMedia)
		}
	case "mp4":
		if len(header) < 12 || string(header[4:8]) != "ftyp" {
			return Detected{}, fmt.Errorf("%w: MP4 signature not found", ErrCorruptMedia)
		}
	case "webm":
		if len(header) < 4 || header[0] != 0x1A || header[1] != 0x45 || header[2] != 0xDF || header[3] != 0xA3 {
			return Detected{}, fmt.Errorf("%w: WebM signature not found", ErrCorruptMedia)
		}
	case "ttf":
		if err := checkTrueType(header, info.Size()); err != nil {
			return Detected{}, err
		}
	default:
		return Detected{}, fmt.Errorf("%w: unsupported format", ErrUnsupportedMedia)
	}
	return detected, nil
}

func checkImageMagic(format string, header []byte) error {
	switch format {
	case "png":
		if len(header) < 24 || header[0] != 0x89 || header[1] != 'P' || header[2] != 'N' || header[3] != 'G' ||
			header[4] != 0x0D || header[5] != 0x0A || header[6] != 0x1A || header[7] != 0x0A {
			return fmt.Errorf("%w: PNG signature not found", ErrCorruptMedia)
		}
	case "jpeg":
		if len(header) < 3 || header[0] != 0xFF || header[1] != 0xD8 || header[2] != 0xFF {
			return fmt.Errorf("%w: JPEG signature not found", ErrCorruptMedia)
		}
	case "gif":
		if len(header) < 6 || (string(header[:6]) != "GIF87a" && string(header[:6]) != "GIF89a") {
			return fmt.Errorf("%w: GIF signature not found", ErrCorruptMedia)
		}
	}
	return nil
}

func parseWebPDimensions(header []byte, size int64) (int, int, error) {
	if len(header) < 30 || string(header[:4]) != "RIFF" || string(header[8:12]) != "WEBP" {
		return 0, 0, fmt.Errorf("%w: WebP signature not found", ErrCorruptMedia)
	}
	var width, height int
	switch string(header[12:16]) {
	case "VP8X":
		width = 1 + int(uint32(header[24])|uint32(header[25])<<8|uint32(header[26])<<16)
		height = 1 + int(uint32(header[27])|uint32(header[28])<<8|uint32(header[29])<<16)
	case "VP8 ":
		if header[23] != 0x9D || header[24] != 0x01 || header[25] != 0x2A {
			return 0, 0, fmt.Errorf("%w: WebP frame header is invalid", ErrCorruptMedia)
		}
		width = int(binary.LittleEndian.Uint16(header[26:28]) & 0x3FFF)
		height = int(binary.LittleEndian.Uint16(header[28:30]) & 0x3FFF)
	case "VP8L":
		if header[20] != 0x2F {
			return 0, 0, fmt.Errorf("%w: WebP lossless header is invalid", ErrCorruptMedia)
		}
		bits := binary.LittleEndian.Uint32(header[21:25])
		width = int(bits&0x3FFF) + 1
		height = int((bits>>14)&0x3FFF) + 1
	default:
		return 0, 0, fmt.Errorf("%w: unsupported WebP chunk", ErrCorruptMedia)
	}
	if width <= 0 || height <= 0 || width > project.MaxImageDimension || height > project.MaxImageDimension {
		return 0, 0, fmt.Errorf("%w: image dimensions must be between 1 and %d pixels", ErrUnsupportedMedia, project.MaxImageDimension)
	}
	if size < 30 {
		return 0, 0, fmt.Errorf("%w: WebP file is truncated", ErrCorruptMedia)
	}
	return width, height, nil
}

func checkTrueType(header []byte, size int64) error {
	if len(header) < 12 {
		return fmt.Errorf("%w: TTF header is truncated", ErrCorruptMedia)
	}
	sfnt := binary.BigEndian.Uint32(header[:4])
	if sfnt != 0x00010000 && string(header[:4]) != "true" {
		return fmt.Errorf("%w: only TrueType (.ttf) fonts are supported", ErrUnsupportedMedia)
	}
	numTables := int(binary.BigEndian.Uint16(header[4:6]))
	if numTables == 0 || numTables > 512 {
		return fmt.Errorf("%w: TTF table directory is invalid", ErrCorruptMedia)
	}
	if int64(12+16*numTables) > size {
		return fmt.Errorf("%w: TTF table directory is truncated", ErrCorruptMedia)
	}
	return nil
}
