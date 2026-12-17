package media

import (
	"errors"
	"log"
	"os"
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
	Index    map[string]*Path
	Videos   map[string]*Video
	Captions map[string]*Caption
	Images   map[string]*Image
}

// NewLibrary returns new instance of Library.
func NewLibrary() *Library {
	lib := &Library{
		Paths:    make(map[string]*Path),
		Index:    make(map[string]*Path),
		Videos:   make(map[string]*Video),
		Captions: make(map[string]*Caption),
		Images:   make(map[string]*Image),
	}
	return lib
}

func (lib *Library) GetPath(vp string) (*Path, error) {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	if p, ok := lib.Index[vp]; ok {
		return p, nil
	}
	return nil, errors.New("media: path not found")
}

func (lib *Library) GetChildren(vp string) []*Path {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	dirs := make([]*Path, 0)
	for _, p := range lib.Paths {
		if p.Virtual == vp || !strings.HasPrefix(p.Virtual, path.Clean(vp)+"/") && vp != "" {
			continue
		}
		rest := strings.TrimPrefix(p.Virtual, vp)
		rest = strings.TrimPrefix(rest, "/")
		if rest == "" || strings.Contains(rest, "/") {
			continue
		}
		dirs = append(dirs, p)
	}
	return dirs
}

func (lib *Library) addPath(p *Path) error {
	// make sure new path doesn't collide with existing ones
	if _, ok := lib.Paths[p.Real]; ok {
		return errors.New("media: duplicate library path")
	}
	lib.Paths[p.Real] = p
	return nil
}

// AddPath adds a media path to the library.
func (lib *Library) AddPath(p *Path) error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	err := lib.addPath(p)
	if err != nil {
		return err
	}
	log.Println("Added Path:", p.Real)
	return nil
}

func (lib *Library) AddDir(fp string) (*Path, error) {
	fp = filepath.ToSlash(fp)
	lib.mu.RLock()
	parent, ok := lib.Paths[path.Dir(fp)]
	lib.mu.RUnlock()
	if !ok {
		return nil, errors.New("media: path not found")
	} else if parent.MediaType != DIRECTORY {
		return nil, errors.New("media: path tree does not resolve")
	}
	p := &Path{
		Real:      fp,
		Virtual:   path.Join(parent.Virtual, path.Base(fp)),
		MediaType: DIRECTORY,
		Base:      path.Base(fp),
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
		if strings.HasPrefix(sp.Real, prefix) {
			delete(lib.Paths, id)
			delete(lib.Index, sp.Virtual)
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
	log.Println("Removed:", p.Real)
	return nil
}

// Import adds all valid videos from a given path.
func (lib *Library) Import(p *Path) error {
	files, err := os.ReadDir(p.Real)
	if err != nil {
		return err
	}
	for _, info := range files {
		if info.IsDir() {
			n := &Path{
				Real:      path.Join(p.Real, info.Name()),
				Virtual:   path.Join(p.Virtual, info.Name()),
				MediaType: DIRECTORY,
				Base:      info.Name(),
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
		err = lib.Add(path.Join(p.Real, info.Name()))
		if err != nil {
			// Ignore files that can't be parsed
			log.Println("Ignored:", path.Join(p.Real, info.Name()))
			continue
		}
	}
	return nil
}

func (lib *Library) parse(p *Path, base string, t MediaType) error {
	if _, ok := lib.Index[path.Join(p.Virtual, base)]; ok {
		return errors.New("media: duplicate library path")
	}
	switch t {
	case CAPTION:
		v, err := ParseCaption(p, base)
		if err != nil {
			return err
		}
		lib.Captions[v.ID] = v
	case IMAGE:
		v, err := ParseImage(p, base)
		if err != nil {
			return err
		}
		lib.Images[v.ID] = v
	case AUDIO, VIDEO:
		v, err := ParseVideo(p, base)
		if err != nil {
			return err
		}
		lib.Videos[v.ID] = v
	}
	return nil
}

// Add adds a single file from a given file path.
func (lib *Library) Add(fp string) error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	fp = filepath.ToSlash(fp)
	d := path.Dir(fp)
	p, ok := lib.Paths[d]
	if !ok {
		return errors.New("media: path not found")
	}
	t, err := Type(fp)
	if err != nil {
		return err
	}
	base := path.Base(fp)
	np := &Path{
		Real:      fp,
		Virtual:   path.Join(p.Virtual, base),
		MediaType: t,
		Base:      base,
	}
	err = lib.addPath(np)
	if err != nil {
		return err
	}
	err = lib.parse(p, base, t)
	if err != nil {
		delete(lib.Paths, fp)
		return err
	}
	lib.Index[np.Virtual] = np
	log.Println("Added:", fp)
	return nil
}

// Remove removes a single file from a given file path.
func (lib *Library) Remove(fp string) {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	fp = filepath.ToSlash(fp)
	p, ok := lib.Paths[fp]
	if !ok {
		return
	}
	switch p.MediaType {
	case CAPTION:
		if v, ok := lib.Captions[p.Virtual]; ok {
			delete(lib.Captions, p.Virtual)
			log.Println("Removed:", v.Path)
		}
	case IMAGE:
		if v, ok := lib.Images[p.Virtual]; ok {
			delete(lib.Images, p.Virtual)
			log.Println("Removed:", v.Path)
		}
	case AUDIO, VIDEO:
		if v, ok := lib.Videos[p.Virtual]; ok {
			delete(lib.Videos, p.Virtual)
			log.Println("Removed:", v.Path)
		}
	}
	delete(lib.Paths, fp)
	delete(lib.Index, p.Virtual)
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
