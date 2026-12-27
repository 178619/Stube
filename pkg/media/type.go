package media

import (
	"io"
	"os"
	"path"
	"strings"
)

type MediaType string
type MIMEType string

const (
	AUDIO     MediaType = "AUDIO"
	VIDEO     MediaType = "VIDEO"
	IMAGE     MediaType = "IMAGE"
	CAPTION   MediaType = "CAPTION"
	DOCUMENT  MediaType = "DOCUMENT"
	BOOK      MediaType = "BOOK"
	ARCHIVE   MediaType = "ARCHIVE"
	DIRECTORY MediaType = "DIRECTORY"
	UNKNOWN   MediaType = ""
)

type FileType struct {
	MediaType MediaType
	MIMEType  MIMEType
}

func (t FileType) Is(s ...string) bool {
	for _, n := range s {
		if e, ok := EXTENSIONS[n]; ok {
			if t.MIMEType == e.MIMEType {
				return true
			}
		}
	}
	return false
}

func (t FileType) IsArchive() bool {
	return t.MediaType == ARCHIVE || t.Is("EPUB")
}

func (t FileType) IsZip() bool {
	return t.Is("ZIP", "EPUB")
}

var DIR = FileType{
	MediaType: DIRECTORY,
	MIMEType:  "inode/directory",
}

var EXTENSIONS = map[string]FileType{
	"7Z":    {MIMEType: "application/x-7z-compressed"}, // ARCHIVE
	"APNG":  {IMAGE, "image/apng"},
	"AVI":   {VIDEO, "video/x-msvideo"},
	"BMP":   {IMAGE, "image/bmp"},
	"CSS":   {DOCUMENT, "text/css"},
	"DOC":   {MIMEType: "application/msword"},
	"DOCX":  {MIMEType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
	"EPUB":  {BOOK, "application/epub+zip"},
	"FLAC":  {AUDIO, "audio/flac"},
	"GIF":   {IMAGE, "image/gif"},
	"GZ":    {MIMEType: "application/gzip"}, // ARCHIVE
	"HTM":   {DOCUMENT, "text/html"},
	"HTML":  {DOCUMENT, "text/html"},
	"ICO":   {IMAGE, "image/vnd.microsoft.icon"},
	"JS":    {DOCUMENT, "text/javascript"},
	"JSON":  {DOCUMENT, "application/json"},
	"JPEG":  {IMAGE, "image/jpeg"},
	"JPG":   {IMAGE, "image/jpeg"},
	"LZH":   {MIMEType: "application/x-lzh-compressed"}, // ARCHIVE
	"M4A":   {AUDIO, "audio/mp4"},
	"M4B":   {AUDIO, "audio/mp4"}, // audio/x-m4b
	"M4P":   {AUDIO, "audio/mp4"}, // audio/x-m4p
	"M4V":   {VIDEO, "video/mp4"}, // video/x-m4v
	"MD":    {DOCUMENT, "text/markdown"},
	"MKV":   {VIDEO, "video/matroska"},
	"MOV":   {VIDEO, "video/quicktime"},
	"MP3":   {AUDIO, "audio/mpeg"},
	"MP4":   {VIDEO, "video/mp4"},
	"NCX":   {DOCUMENT, "application/x-dtbncx+xml"},
	"ODP":   {MIMEType: "application/vnd.oasis.opendocument.presentation"},
	"ODS":   {MIMEType: "application/vnd.oasis.opendocument.spreadsheet"},
	"ODT":   {MIMEType: "application/vnd.oasis.opendocument.text"},
	"OGA":   {AUDIO, "audio/ogg"},
	"OGG":   {AUDIO, "audio/ogg"}, // ambiguous
	"OGV":   {VIDEO, "video/ogg"},
	"OPUS":  {AUDIO, "audio/ogg"},
	"OPF":   {DOCUMENT, "application/oebps-package+xml"},
	"OTF":   {MIMEType: "font/otf"},
	"PDF":   {DOCUMENT, "application/pdf"},
	"PNG":   {IMAGE, "image/png"},
	"PPT":   {MIMEType: "application/vnd.ms-powerpoint"},
	"PPTX":  {MIMEType: "application/vnd.openxmlformats-officedocument.presentationml.presentation"},
	"RAR":   {MIMEType: "application/vnd.rar"},
	"SVG":   {IMAGE, "image/svg+xml"},
	"TAR":   {MIMEType: "application/x-tar"}, // ARCHIVE
	"TGZ":   {MIMEType: "application/gzip"},  // ARCHIVE
	"TIF":   {IMAGE, "image/tiff"},
	"TIFF":  {IMAGE, "image/tiff"},
	"TTF":   {MIMEType: "font/ttf"},
	"TXT":   {DOCUMENT, "text/plain"},
	"VTT":   {CAPTION, "text/vtt"},
	"WASM":  {MIMEType: "application/wasm"},
	"WAV":   {AUDIO, "audio/wav"},
	"WAVE":  {AUDIO, "audio/wav"},
	"WEBA":  {AUDIO, "audio/webm"},
	"WEBM":  {VIDEO, "video/webm"}, // ambiguous
	"WEBP":  {IMAGE, "image/webp"},
	"WOFF":  {MIMEType: "font/woff"},
	"WOFF2": {MIMEType: "font/woff2"},
	"XHTML": {DOCUMENT, "application/xhtml+xml"},
	"XLS":   {MIMEType: "application/vnd.ms-excel"},
	"XLSX":  {MIMEType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
	"XML":   {DOCUMENT, "application/xml"},
	"ZIP":   {ARCHIVE, "application/zip"},
}

type FileSignature struct {
	FileType  FileType
	Signature []byte
}

var SIGNATURES = []FileSignature{
	{EXTENSIONS["PNG"], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}},
	{EXTENSIONS["JPEG"], []byte{0xFF, 0xD8, 0xFF}},
	{EXTENSIONS["GIF"], []byte{0x47, 0x49, 0x46, 0x38, 0x37, 0x61}},
	{EXTENSIONS["GIF"], []byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61}},
	{EXTENSIONS["MP4"], []byte{0x00, 0x00, 0x00, 0x00, 0x66, 0x74, 0x79, 0x70}},
	{EXTENSIONS["MKV"], []byte{0x1A, 0x45, 0xDF, 0xA3}}, // MKV / WebM
	{EXTENSIONS["MP3"], []byte{0x49, 0x44, 0x33}},       // ID3v2
	{EXTENSIONS["FLAC"], []byte{0x66, 0x4C, 0x61, 0x43}},
	{EXTENSIONS["VTT"], []byte{0x57, 0x45, 0x42, 0x56, 0x54, 0x54}},
	{EXTENSIONS["PDF"], []byte{0x25, 0x50, 0x44, 0x46, 0x2D}},
	{EXTENSIONS["ZIP"], []byte{0x50, 0x4B, 0x03, 0x04}}, // ambiguous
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

func getFileTypeFromExtension(fp string) FileType {
	name := path.Base(fp)
	idx := strings.LastIndex(name, ".")
	if idx != -1 {
		if e, ok := EXTENSIONS[strings.ToUpper(name[idx+1:])]; ok {
			return e
		}
	}
	return FileType{}
}

func getFileTypeFromContent(fp string) FileType {
	b, err := read(fp, 8)
	if err == nil {
		for i := range SIGNATURES {
			if match(b, SIGNATURES[i].Signature) {
				return SIGNATURES[i].FileType
			}
		}
	}
	return FileType{}
}

// getFileType returns FileType from a given file path.
func getFileType(fp string) FileType {
	if t := getFileTypeFromExtension(fp); t.MIMEType != "" {
		return t
	}
	if t := getFileTypeFromContent(fp); t.MIMEType != "" {
		return t
	}
	return FileType{}
}
