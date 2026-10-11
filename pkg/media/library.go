package media

import (
	"errors"
	"io/ioutil"
	"log"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Library manages importing and retrieving video data.
type Library struct {
	mu       sync.RWMutex
	Paths    map[string]*Path
	Videos   map[string]*Video
	Captions map[string]*Caption
	Images   map[string]*Image
}

// NewLibrary returns new instance of Library.
func NewLibrary() *Library {
	lib := &Library{
		Paths:    make(map[string]*Path),
		Videos:   make(map[string]*Video),
		Captions: make(map[string]*Caption),
		Images:   make(map[string]*Image),
	}
	return lib
}

// AddPath adds a media path to the library.
func (lib *Library) AddPath(p *Path) error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	// make sure new path doesn't collide with existing ones
	for _, p2 := range lib.Paths {
		if p.Path == p2.Path {
			return errors.New("media: duplicate library path")
		}
	}
	lib.Paths[p.Path] = p
	log.Println("Added Path:", p.Path)
	return nil
}

func (lib *Library) AddDir(fp string) (*Path, error) {
	fp = filepath.ToSlash(fp)
	lib.mu.RLock()
	parent, ok := lib.Paths[path.Dir(fp)]
	lib.mu.RUnlock()
	if !ok {
		return nil, errors.New("media: path not found")
	}
	p := &Path{
		Path:   fp,
		Prefix: path.Join(parent.Prefix, path.Base(fp)),
	}
	if err := lib.AddPath(p); err != nil {
		return nil, err
	}
	return p, lib.Import(p)
}

func (lib *Library) RemovePath(fp string) error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	p, ok := lib.Paths[fp]
	if !ok {
		return errors.New("media: path not found")
	}
	delete(lib.Paths, fp)
	prefix := fp + "/"
	for id, sp := range lib.Paths {
		if sp.Path == fp || strings.HasPrefix(sp.Path, prefix) {
			delete(lib.Paths, id)
		}
	}
	for id, v := range lib.Videos {
		if v.Path == fp || strings.HasPrefix(v.Path, prefix) {
			delete(lib.Videos, id)
		}
	}
	for id, v := range lib.Images {
		if v.Path == fp || strings.HasPrefix(v.Path, prefix) {
			delete(lib.Images, id)
		}
	}
	for id, v := range lib.Captions {
		if v.Path == fp || strings.HasPrefix(v.Path, prefix) {
			delete(lib.Captions, id)
		}
	}
	log.Println("Removed Path:", p.Path)
	return nil
}

// Import adds all valid videos from a given path.
func (lib *Library) Import(p *Path) error {
	files, err := ioutil.ReadDir(p.Path)
	if err != nil {
		return err
	}
	for _, info := range files {
		if info.IsDir() {
			n := &Path{
				Path:   path.Join(p.Path, info.Name()),
				Prefix: path.Join(p.Prefix, info.Name()),
			}
			err := lib.AddPath(n)
			if err != nil {
				return err
			}
			err = lib.Import(n)
			if err != nil {
				return err
			}
			continue
		}
		err = lib.Add(path.Join(p.Path, info.Name()))
		if err != nil {
			// Ignore files that can't be parsed
			log.Println("Ignored:", path.Join(p.Path, info.Name()))
			continue
		}
	}
	return nil
}

// Add adds a single video from a given file path.
func (lib *Library) Add(fp string) error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	fp = filepath.ToSlash(fp)
	d := path.Dir(fp)
	p, ok := lib.Paths[d]
	if !ok {
		return errors.New("media: path not found")
	}
	n := path.Base(fp)
	switch strings.ToUpper(n)[strings.LastIndex(n, ".")+1:] {
	case "VTT":
		v, err := ParseCaption(p, n)
		if err != nil {
			return err
		}
		if lib.Captions[v.ID] != nil {
			return errors.New("media: duplicate library path")
		}
		lib.Captions[v.ID] = v
		log.Println("Added:", v.Path)
		return nil
	case "PNG", "BMP", "GIF", "WEBP", "JPG", "JPEG":
		v, err := ParseImage(p, n)
		if err != nil {
			return err
		}
		if lib.Images[v.ID] != nil {
			return errors.New("media: duplicate library path")
		}
		lib.Images[v.ID] = v
		log.Println("Added:", v.Path)
		return nil
	default:
		v, err := ParseVideo(p, n)
		if err != nil {
			return err
		}
		if lib.Videos[v.ID] != nil {
			return errors.New("media: duplicate library path")
		}
		lib.Videos[v.ID] = v
		log.Println("Added:", v.Path)
		return nil
	}
}

// Remove removes a single video from a given file path.
func (lib *Library) Remove(fp string) {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	fp = filepath.ToSlash(fp)
	d := path.Dir(fp)
	p, ok := lib.Paths[d]
	if !ok {
		return
	}
	n := path.Base(fp)
	id := n
	if len(p.Prefix) > 0 {
		id = path.Join(p.Prefix, id)
	}
	switch strings.ToUpper(n)[strings.LastIndex(n, ".")+1:] {
	case "VTT":
		if v, ok := lib.Captions[id]; ok {
			delete(lib.Captions, id)
			log.Println("Removed:", v.Path)
		}
	case "PNG", "BMP", "GIF", "WEBP", "JPG", "JPEG":
		if v, ok := lib.Images[id]; ok {
			delete(lib.Images, id)
			log.Println("Removed:", v.Path)
		}
	default:
		if v, ok := lib.Videos[id]; ok {
			delete(lib.Videos, id)
			log.Println("Removed:", v.Path)
		}
	}
}

// Playlist returns a sorted Playlist of all videos.
func (lib *Library) Playlist() Playlist {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	pl := make(Playlist, len(lib.Videos))
	i := 0
	for _, v := range lib.Videos {
		pl[i] = v
		i++
	}
	sort.Sort(pl)
	return pl
}

// AlbumPlaylist returns a Playlist of videos in album, sorted by disc and track.
func (lib *Library) AlbumPlaylist(album string) Playlist {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	var pl Playlist
	for _, v := range lib.Videos {
		if v.Album == album {
			pl = append(pl, v)
		}
	}
	sort.Sort(pl)
	pl.SortByTrack()
	return pl
}

// Playlist returns a sorted Playlist of all videos.
func (lib *Library) ImageList() ImageList {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	pl := make(ImageList, len(lib.Images))
	i := 0
	for _, v := range lib.Images {
		pl[i] = v
		i++
	}
	sort.Sort(pl)
	return pl
}
