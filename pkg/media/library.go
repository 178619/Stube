package media

import (
	"archive/zip"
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
	paths    map[string]*Path
	index    map[string]*Path
	videos   map[string]*Video
	captions map[string]*Caption
	books    map[string]*Book
}

// NewLibrary returns new instance of Library.
func NewLibrary() *Library {
	lib := &Library{
		paths:    make(map[string]*Path),
		index:    make(map[string]*Path),
		videos:   make(map[string]*Video),
		captions: make(map[string]*Caption),
		books:    make(map[string]*Book),
	}
	return lib
}

// Index returns a single path from virtual path.
func (lib *Library) Index(vp string) (*Path, bool) {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	p, ok := lib.index[vp]
	return p, ok
}

func (lib *Library) children(vp string) []*Path {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	dirs := make([]*Path, 0)
	for _, p := range lib.paths {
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

// Children returns a list of child paths from virtual path.
func (lib *Library) Children(vp string) []*Path {
	dirs := lib.children(vp)
	sort.Slice(dirs, func(i, j int) bool {
		if dirs[i].FileType.MediaType != dirs[j].FileType.MediaType {
			if dirs[i].FileType.MediaType == DIRECTORY {
				return true
			}
			if dirs[j].FileType.MediaType == DIRECTORY {
				return false
			}
			// return dirs[i].MediaType < dirs[j].MediaType
		}
		return dirs[i].Virtual < dirs[j].Virtual
	})
	return dirs
}

func (lib *Library) addPath(p *Path) error {
	// make sure new path doesn't collide with existing ones
	if _, ok := lib.paths[p.Real]; ok {
		return errors.New("media: duplicate library path")
	}
	lib.paths[p.Real] = p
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

// AddDir adds a directory to the library and imports its children.
func (lib *Library) AddDir(fp string) (*Path, error) {
	fp = filepath.ToSlash(fp)
	parent, ok := lib.Path(path.Dir(fp))
	if !ok {
		return nil, errors.New("media: path not found")
	} else if parent.FileType.MediaType != DIRECTORY {
		return nil, errors.New("media: path tree does not resolve")
	}
	p := &Path{
		Real:     fp,
		Virtual:  path.Join(parent.Virtual, path.Base(fp)),
		FileType: DIR,
		Base:     path.Base(fp),
	}
	if err := lib.AddPath(p); err != nil {
		return nil, err
	}
	return p, lib.Import(p)
}

func (lib *Library) RemovePath(fp string) error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	p, ok := lib.paths[fp]
	if !ok {
		return errors.New("media: path not found")
	}
	delete(lib.paths, fp)
	if p.FileType.IsArchive() {
		delete(lib.index, p.Virtual)
	}
	prefix := fp + "/"
	for id, sp := range lib.paths {
		if strings.HasPrefix(sp.Real, prefix) {
			delete(lib.paths, id)
			delete(lib.index, sp.Virtual)
		}
	}
	for id, v := range lib.videos {
		if v.Path == fp || strings.HasPrefix(v.Path, prefix) {
			delete(lib.videos, id)
		}
	}
	for id, v := range lib.captions {
		if v.Path == fp || strings.HasPrefix(v.Path, prefix) {
			delete(lib.captions, id)
		}
	}
	for id, v := range lib.books {
		if v.Path == fp || strings.HasPrefix(v.Path, prefix) {
			delete(lib.books, id)
		}
	}
	log.Println("Removed:", p.Real)
	return nil
}

// Import adds all valid files from a given path.
func (lib *Library) Import(p *Path) error {
	files, err := os.ReadDir(p.Real)
	if err != nil {
		return err
	}
	for _, info := range files {
		if info.IsDir() {
			n := &Path{
				Real:     path.Join(p.Real, info.Name()),
				Virtual:  path.Join(p.Virtual, info.Name()),
				FileType: DIR,
				Base:     info.Name(),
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
	if _, ok := lib.index[path.Join(p.Virtual, base)]; ok {
		return errors.New("media: duplicate library path")
	}
	switch t {
	case CAPTION:
		v, err := ParseCaption(p, base)
		if err != nil {
			return err
		}
		lib.captions[v.ID] = v
	case AUDIO, VIDEO:
		v, err := ParseVideo(p, base)
		if err != nil {
			return err
		}
		lib.videos[v.ID] = v
	}
	return nil
}

func (lib *Library) addArchiveDir(np *Path, name string) error {
	return lib.addPath(&Path{
		Real:     path.Join(np.Real, name),
		Virtual:  path.Join(np.Virtual, name),
		Base:     path.Base(name),
		FileType: DIR,
		Archive:  np,
	})
}

func (lib *Library) addZip(np *Path) error {
	z, err := zip.OpenReader(np.Real)
	if err != nil && err != zip.ErrInsecurePath {
		return err
	}
	defer z.Close()
	for _, f := range z.File {
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if !filepath.IsLocal(name) {
			log.Printf("Warning: %s has path %s trying to escape, skipped", np.Real, name)
			continue
		}
		n := f.FileInfo()
		r := path.Join(np.Real, name)
		if n.IsDir() {
			if _, ok := lib.paths[r]; ok {
				continue
			}
			err := lib.addArchiveDir(np, name)
			if err != nil {
				log.Println("Warning: Failed to add", r)
				continue
			}
			log.Println("Added Path:", r)
		} else {
			p := &Path{
				Real:     r,
				Virtual:  path.Join(np.Virtual, name),
				Base:     path.Base(name),
				FileType: getFileTypeFromExtension(name),
				Archive:  np,
			}
			err := lib.addPath(p)
			if err != nil {
				log.Println("Warning: Failed to add", r)
				continue
			}
			lib.index[p.Virtual] = p
		}
		d := name
		for {
			d = path.Dir(d)
			if d == "." {
				break
			}
			if _, ok := lib.paths[path.Join(np.Real, d)]; !ok {
				lib.addArchiveDir(np, d)
			}
		}
	}
	if np.FileType.MediaType == BOOK {
		v, err := ParseBook(np, z)
		if err != nil {
			return err
		}
		lib.books[v.ID] = v
	}
	return nil
}

// Add adds a single file from a given file path.
func (lib *Library) Add(fp string) error {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	fp = filepath.ToSlash(fp)
	d := path.Dir(fp)
	p, ok := lib.paths[d]
	if !ok {
		return errors.New("media: path not found")
	}
	t := getFileType(fp)
	base := path.Base(fp)
	np := &Path{
		Real:     fp,
		Virtual:  path.Join(p.Virtual, base),
		FileType: t,
		Base:     base,
	}
	err := lib.addPath(np)
	if err != nil {
		return err
	}
	err = lib.parse(p, base, t.MediaType)
	if err != nil {
		delete(lib.paths, fp)
		return err
	}
	lib.index[np.Virtual] = np
	if t.IsZip() {
		err := lib.addZip(np)
		if err != nil {
			log.Printf("Warning: Failed to read %s, %v", fp, err)
		}
	}
	log.Println("Added:", fp)
	return nil
}

// Remove removes a single file from a given file path.
func (lib *Library) Remove(fp string) {
	lib.mu.Lock()
	defer lib.mu.Unlock()
	fp = filepath.ToSlash(fp)
	p, ok := lib.paths[fp]
	if !ok {
		return
	}
	switch p.FileType.MediaType {
	case CAPTION:
		if v, ok := lib.captions[p.Virtual]; ok {
			delete(lib.captions, p.Virtual)
			log.Println("Removed:", v.Path)
		}
	case AUDIO, VIDEO:
		if v, ok := lib.videos[p.Virtual]; ok {
			delete(lib.videos, p.Virtual)
			log.Println("Removed:", v.Path)
		}
	}
	delete(lib.paths, fp)
	delete(lib.index, p.Virtual)
}

// Playlist returns a sorted Playlist of all videos.
func (lib *Library) Playlist() Playlist {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	pl := make(Playlist, len(lib.videos))
	i := 0
	for _, v := range lib.videos {
		pl[i] = v
		i++
	}
	sort.Sort(pl)
	return pl
}

// AlbumPlaylist returns a Playlist of videos in album, sorted by disc and track.
func (lib *Library) AlbumPlaylist(album Album) Playlist {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	var pl Playlist
	for _, v := range lib.videos {
		if v.Album == album {
			pl = append(pl, v)
		}
	}
	sort.Sort(pl)
	pl.SortByTrack()
	return pl
}

// AlbumList returns a list of the first track of albums.
func (lib *Library) AlbumList() Playlist {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	m := make(map[Album]*Video)
	for _, v := range lib.videos {
		if v.Album.Name == "" {
			continue
		}
		p, ok := m[v.Album]
		a, b := 0, 0
		if ok {
			a, b = v.Disc<<16+v.Track, p.Disc<<16+p.Track
		}
		if !ok || a < b || a == b && v.Timestamp.After(p.Timestamp) {
			m[v.Album] = v
		}
	}
	pl := make(Playlist, 0, len(m))
	for _, v := range m {
		pl = append(pl, v)
	}
	pl.SortByAlbum()
	return pl
}

// ImageList returns a sorted PathList.
func (lib *Library) ImageList(prefix string) PathList {
	var pl PathList
	for _, v := range lib.children(prefix) {
		if v.FileType.MediaType == IMAGE {
			pl = append(pl, v)
		}
	}
	sort.Sort(pl)
	return pl
}

// BookList returns a sorted list of all Books.
func (lib *Library) BookList() BookList {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	pl := make(BookList, len(lib.books))
	i := 0
	for _, v := range lib.books {
		pl[i] = v
		i++
	}
	sort.Sort(pl)
	return pl
}

// Path returns a single path from file path.
func (lib *Library) Path(fp string) (*Path, bool) {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	v, ok := lib.paths[fp]
	return v, ok
}

// Directories returns all Directory Paths.
func (lib *Library) Directories() []*Path {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	d := []*Path{}
	for _, v := range lib.paths {
		if v.FileType.MediaType != DIRECTORY || v.Archive != nil {
			continue
		}
		d = append(d, v)
	}
	return d
}

// Video returns a single video from ID.
func (lib *Library) Video(id string) (*Video, bool) {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	v, ok := lib.videos[id]
	return v, ok
}

// Captions returns Captions of a video.
func (lib *Library) Captions(v *Video) []*Caption {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	captions := []*Caption{}
	d := path.Dir(v.ID)
	b := path.Base(v.ID)
	n := b
	if idx := strings.LastIndex(b, "."); idx != -1 {
		n = b[:idx]
	}
	for _, c := range lib.captions {
		if d == path.Dir(c.ID) && (b == c.Origin || n == c.Origin) {
			captions = append(captions, c)
		}
	}
	return captions
}

// Book returns a single book from ID.
func (lib *Library) Book(id string) (*Book, bool) {
	lib.mu.RLock()
	defer lib.mu.RUnlock()
	b, ok := lib.books[id]
	return b, ok
}
