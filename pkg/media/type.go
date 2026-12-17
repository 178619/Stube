package media

import (
	"io"
	"os"
	"path"
	"strings"
)

type MediaType string

const (
	AUDIO     MediaType = "AUDIO"
	VIDEO     MediaType = "VIDEO"
	IMAGE     MediaType = "IMAGE"
	CAPTION   MediaType = "CAPTION"
	DOCUMENT  MediaType = "DOCUMENT"
	ARCHIVE   MediaType = "ARCHIVE"
	DIRECTORY MediaType = "DIRECTORY"
	UNKNOWN   MediaType = ""
)

type FileSignature struct {
	Name      string
	Type      MediaType
	Signature []byte
}

var SIGNATURES = []FileSignature{
	{
		Name:      "PNG",
		Type:      IMAGE,
		Signature: []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A},
	},
	{
		Name:      "JPEG",
		Type:      IMAGE,
		Signature: []byte{0xFF, 0xD8, 0xFF},
	},
	{
		Name:      "GIF",
		Type:      IMAGE,
		Signature: []byte{0x47, 0x49, 0x46, 0x38, 0x37, 0x61},
	},
	{
		Name:      "GIF",
		Type:      IMAGE,
		Signature: []byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61},
	},
	{
		Name:      "MP4",
		Type:      VIDEO,
		Signature: []byte{0x00, 0x00, 0x00, 0x00, 0x66, 0x74, 0x79, 0x70},
	},
	{
		Name:      "MATROSKA", // MKV / WebM
		Type:      VIDEO,
		Signature: []byte{0x1A, 0x45, 0xDF, 0xA3},
	},
	{
		Name:      "MP3", // ID3v2
		Type:      AUDIO,
		Signature: []byte{0x49, 0x44, 0x33},
	},
	{
		Name:      "FLAC",
		Type:      AUDIO,
		Signature: []byte{0x66, 0x4C, 0x61, 0x43},
	},
	{
		Name:      "VTT",
		Type:      CAPTION,
		Signature: []byte{0x57, 0x45, 0x42, 0x56, 0x54, 0x54},
	},
	{
		Name:      "PDF",
		Type:      DOCUMENT,
		Signature: []byte{0x25, 0x50, 0x44, 0x46, 0x2D},
	},
	{
		Name:      "ZIP",
		Type:      ARCHIVE,
		Signature: []byte{0x50, 0x4B, 0x03, 0x04},
	},
	{
		Name:      "RIFF", // WAVE / AVI / WebP
		Type:      UNKNOWN,
		Signature: []byte{0x52, 0x49, 0x46, 0x46},
	},
}

func read(fp string, n uint64) ([]byte, error) {
	f, err := os.Open(fp)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b := make([]byte, n)
	_, err = io.ReadFull(f, b)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func match(b []byte, s []byte) bool {
	if len(b) < len(s) {
		return false
	}
	for i := range s {
		if s[i] != 0x00 && b[i] != s[i] {
			return false
		}
	}
	return true
}

// Type returns MediaType from a given file path.
func Type(fp string) (MediaType, error) {
	n := path.Base(fp)
	b, err := read(fp, 8)
	if err == io.ErrUnexpectedEOF || err == io.EOF {
	} else if err != nil {
		return UNKNOWN, err
	} else {
		for i := range SIGNATURES {
			if match(b, SIGNATURES[i].Signature) {
				if SIGNATURES[i].Type != UNKNOWN {
					return SIGNATURES[i].Type, nil
				}
				break
			}
		}
	}
	idx := strings.LastIndex(n, ".")
	if idx == -1 {
		return UNKNOWN, nil
	}
	switch strings.ToUpper(n[idx+1:]) {
	case "VTT":
		return CAPTION, nil
	case "PNG", "BMP", "GIF", "WEBP", "JPG", "JPEG", "ICO", "SVG", "TIFF", "TIF":
		return IMAGE, nil
	case "MP4", "MKV", "AVI", "MOV", "OGV", "M4V":
		return VIDEO, nil
	case "MP3", "WAV", "WAVE", "FLAC", "OGA", "M4A", "M4B", "M4P", "OPUS", "DSF", "WEBA":
		return AUDIO, nil
	case "OGG":
		return AUDIO, nil
	case "WEBM":
		return VIDEO, nil
	case "PDF", "HTM", "HTML", "TXT":
		return DOCUMENT, nil
	case "ZIP", "7Z", "TAR", "TGZ", "TXZ", "RAR", "LZH":
		return ARCHIVE, nil
	case "EPUB", "DOCX", "PPTX", "XLSX", "ODT", "ODP", "ODS":
		return ARCHIVE, nil
	}
	return UNKNOWN, nil
}
