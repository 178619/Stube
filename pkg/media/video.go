package media

import (
	"os"
	"path"
	"strings"
	"time"

	"github.com/dhowden/tag"
)

// Video represents metadata for a single video.
type Video struct {
	ID          string
	Ref         string
	Title       string
	Album       string
	Artist      string
	Disc        int
	Track       int
	Description string
	Thumb       []byte
	ThumbType   string
	Timestamp   time.Time
	Modified    string
	Size        int64
	Path        string
	FileName    string
	MIMEType    string
	BaseName    string
}

var replacer = strings.NewReplacer("#", "%23")

// ParseVideo parses a video file's metadata and returns a Video.
func ParseVideo(p *Path, name string) (*Video, error) {
	pth := path.Join(p.Real, name)
	f, err := os.Open(pth)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := info.Size()
	timestamp := info.ModTime()
	modified := timestamp.Format("2006-01-02 03:04 PM")
	id := name
	if len(p.Virtual) > 0 {
		// if there's a prefix prepend it to the ID
		id = path.Join(p.Virtual, name)
	}
	ref := replacer.Replace(id)
	idx := strings.LastIndex(name, ".")
	var ext string
	var basename string
	if idx == -1 {
		ext = name
		basename = name
	} else {
		ext = strings.ToUpper(name[idx+1:])
		basename = name[:idx]
	}
	var disc int = 0
	var track int = 0
	var title, mimeType, album, comment string
	var pic *tag.Picture
	var artist string = ""
	m, err := tag.ReadFrom(f)
	if err != nil {
		if t, ok := EXTENSIONS[ext]; ok {
			mimeType = string(t.MIMEType)
		}
		switch ext {
		case "MP3":
			title = name
			mimeType = "audio/mpeg"
			album = ""
			comment = ""
		case "OGG":
			title = name
			mimeType = "audio/ogg"
			album = ""
			comment = ""
		case "WAV":
			title = name
			mimeType = "audio/wav"
			album = ""
			comment = ""
		case "WEBA":
			title = name
			mimeType = "audio/webm"
			album = ""
			comment = ""
		case "WEBM":
			title = name
			mimeType = "video/webm"
			album = ""
			comment = ""
		case "MKV":
			title = name
			mimeType = "video/matroska"
			album = ""
			comment = ""
		case "MOV":
			title = name
			mimeType = "video/quicktime"
			album = ""
			comment = ""
		default:
			return nil, err
		}
	} else {
		title = m.Title()
		// Default title is filename
		if title == "" {
			title = name
		}
		switch m.FileType() {
		case tag.MP3:
			mimeType = "audio/mpeg"
		case tag.FLAC:
			mimeType = "audio/flac"
		case tag.OGG:
			mimeType = "audio/ogg"
		default:
			mimeType = ""
		}
		if m.Format() == tag.MP4 {
			mimeType = "video/mp4"
			if _, err = f.Seek(0, 0); err == nil {
				if _, filetype, err := tag.Identify(f); err == nil {
					if filetype == tag.M4A || filetype == tag.M4B || filetype == tag.M4P {
						mimeType = "audio/mp4"
					}
				}
			}
		}
		album = m.Album()
		artist = m.Artist()
		comment = m.Comment()
		pic = m.Picture()
		disc, _ = m.Disc()
		track, _ = m.Track()
	}
	v := &Video{
		ID:          id,
		Ref:         ref,
		Title:       title,
		Album:       album,
		Artist:      artist,
		Disc:        disc,
		Track:       track,
		Description: comment,
		Timestamp:   timestamp,
		Modified:    modified,
		Size:        size,
		Path:        pth,
		FileName:    name,
		MIMEType:    mimeType,
		BaseName:    basename,
	}
	// Add thumbnail (if exists)
	if pic != nil {
		v.Thumb = pic.Data
		v.ThumbType = pic.MIMEType
	}
	return v, nil
}
