package media

import (
	"os"
	"path"
	"time"
)

type Image struct {
	ID        string
	Ref       string
	Modified  string
	Size      int64
	Path      string
	Timestamp time.Time
	FileName  string
	FileType  string
	Parent    string
}

func ParseImage(p *Path, name string) (*Image, error) {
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
	v := &Image{
		ID:        id,
		Ref:       ref,
		Modified:  modified,
		Size:      size,
		Path:      pth,
		Timestamp: timestamp,
		FileName:  name,
		Parent:    p.Virtual,
	}
	return v, nil
}
