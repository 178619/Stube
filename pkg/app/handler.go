package app

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/178619/stube/pkg/media"
	"github.com/gorilla/mux"
)

type PlayData struct {
	Playing  *media.Video
	Playlist media.Playlist
	Captions []*media.Caption
}

type BookData struct {
	Book     *media.Book
	InitPage string
}

type MediaData struct {
	ID          string           `json:"id,omitempty"`
	Ref         string           `json:"ref,omitempty"`
	Title       string           `json:"title,omitempty"`
	Album       string           `json:"album"`
	Disc        int              `json:"disc"`
	Track       int              `json:"track"`
	Description string           `json:"description"`
	Modified    int64            `json:"modified"`
	Size        int64            `json:"size"`
	MIMEType    string           `json:"mimeType"`
	Captions    []CaptionSummary `json:"captions"`
}

type InfoResponse struct {
	Status string    `json:"status"`
	Data   MediaData `json:"data"`
}

type CaptionSummary struct {
	Ref     string `json:"ref"`
	SrcLang string `json:"srcLang"`
}

type FileData struct {
	Name      string          `json:"name"`
	Path      string          `json:"path"`
	MediaType media.MediaType `json:"mediaType,omitempty"`
}

type DirectoryData struct {
	Files []FileData `json:"files"`
}

type DirectoryResponse struct {
	Status string        `json:"status"`
	Data   DirectoryData `json:"data"`
}

type ErrorData struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Status string    `json:"status"`
	Error  ErrorData `json:"error"`
}

const (
	READER_HEAD = `<link type="text/css" rel="stylesheet" href="/static/const.css" /><link type="text/css" rel="stylesheet" href="/static/reader.css" /><script type="text/javascript" src="/static/reader.js"></script>`
)

func getId(r *http.Request) string {
	vars := mux.Vars(r)
	id := vars["id"]
	if prefix, ok := vars["prefix"]; ok {
		id = path.Join(prefix, id)
	}
	return id
}

func (a *App) executeTemplate(w http.ResponseWriter, name string, data any) {
	err := a.Templates.ExecuteTemplate(w, name, data)
	if err != nil {
		log.Println(err)
	}
}

// HTTP handler for /
func (a *App) indexHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("/")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "index.html", &struct{}{})
}

// HTTP handler for /v
func (a *App) homeHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("/v")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "home.html", PlayData{
		Playlist: a.Library.Playlist(),
	})
}

// HTTP handler for /m
func (a *App) albumHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("/m")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "album.html", PlayData{
		Playlist: a.Library.AlbumList(),
	})
}

// HTTP handler for /b
func (a *App) bookIndexHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("/b")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "book.html", struct {
		BookList media.BookList
	}{
		BookList: a.Library.BookList(),
	})
}

// HTTP handler for /v/id
func (a *App) pageHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)
	log.Printf("/v/%s", id)
	playing, ok := a.Library.Video(id)
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		a.executeTemplate(w, "video.html", PlayData{
			Playing:  &media.Video{ID: ""},
			Playlist: a.Library.Playlist(),
		})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "video.html", PlayData{
		Playing:  playing,
		Playlist: a.Library.Playlist(),
		Captions: a.Library.Captions(playing),
	})
}

// HTTP handler for /m/id
func (a *App) musicHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)
	log.Printf("/m/%s", id)
	playing, ok := a.Library.Video(id)
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		a.executeTemplate(w, "music.html", PlayData{
			Playing:  &media.Video{ID: ""},
			Playlist: a.Library.AlbumPlaylist(media.Album{}),
		})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "music.html", PlayData{
		Playing:  playing,
		Playlist: a.Library.AlbumPlaylist(playing.Album),
		Captions: a.Library.Captions(playing),
	})
}

// HTTP handler for /e/id
func (a *App) embedHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)
	log.Printf("/e/%s", id)
	playing, ok := a.Library.Video(id)
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		a.executeTemplate(w, "embed.html", PlayData{
			Playing: &media.Video{ID: ""},
		})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "embed.html", PlayData{
		Playing:  playing,
		Captions: a.Library.Captions(playing),
	})
}

func (a *App) serveFile(w http.ResponseWriter, r *http.Request, p *media.Path, i bool) {
	if p.Archive != nil {
		if p.Archive.FileType.IsZip() {
			z, err := zip.OpenReader(p.Archive.Real)
			if err != nil && err != zip.ErrInsecurePath {
				w.WriteHeader(500)
				return
			}
			defer z.Close()
			zp, _ := strings.CutPrefix(p.Real, p.Archive.Real)
			f, err := z.Reader.Open(zp[1:])
			if err != nil {
				w.WriteHeader(500)
				return
			}
			defer f.Close()
			var o io.Reader = f
			var l int64 = 0
			if i && p.Archive.FileType.Is("EPUB") && p.FileType.Is("XHTML", "HTML") {
				d, err := io.ReadAll(f)
				if err != nil {
					w.WriteHeader(500)
					return
				}
				c := string(d)
				if x := strings.Index(c, "</head>"); x != -1 {
					c = c[:x] + READER_HEAD + c[x:]
					l += int64(len(READER_HEAD))
				}
				if x := strings.LastIndex(c, "</body>"); x != -1 {
					if b, ok := a.Library.Book(p.Archive.Virtual); ok {
						if v := slices.Index(b.Spine, zp[1:]); v != -1 {
							var n strings.Builder
							n.WriteString(`<nav id="i-r-nav">`)
							if v != 0 {
								n.WriteString(`<a id="i-r-prev" href="/o/`)
								n.WriteString(b.Ref)
								n.WriteString(`/`)
								n.WriteString(b.Spine[v-1])
								n.WriteString(`">Previous</a>`)
							}
							if v+1 < len(b.Spine) {
								n.WriteString(`<a id="i-r-next" href="/o/`)
								n.WriteString(b.Ref)
								n.WriteString(`/`)
								n.WriteString(b.Spine[v+1])
								n.WriteString(`">Next</a>`)
							}
							n.WriteString(`</nav>`)
							c = c[:x] + n.String() + c[x:]
							l += int64(n.Len())
						}
					}
				}
				o = strings.NewReader(c)
			}
			if mt := string(p.FileType.MIMEType); mt != "" {
				w.Header().Set("Content-Type", mt)
			}
			if s, err := f.Stat(); err == nil {
				m := s.ModTime()
				l += s.Size()
				w.Header().Set("Content-Length", fmt.Sprintf("%d", l))
				if !m.IsZero() {
					w.Header().Set("Last-Modified", m.UTC().Format(http.TimeFormat))
				}
			}
			if i {
				w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": p.Base}))
			} else {
				w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": p.Base}))
			}
			w.Header().Set("X-Content-Type-Options", "nosniff")
			io.Copy(w, o)
			return
		}
		w.WriteHeader(422)
		return
	}
	f, err := os.Open(p.Real)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	defer f.Close()
	if mt := string(p.FileType.MIMEType); mt != "" {
		w.Header().Set("Content-Type", mt)
	}
	var m time.Time
	if s, err := f.Stat(); err == nil {
		m = s.ModTime()
	}
	if i {
		w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": p.Base}))
	} else {
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": p.Base}))
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, p.Base, m, f)
}

// HTTP handler for /f/id
func (a *App) fileHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)
	log.Printf("/f/%s", id)
	p, ok := a.Library.Index(id)
	if !ok {
		w.WriteHeader(404)
		return
	}
	a.serveFile(w, r, p, false)
}

// HTTP handler for /o/id
func (a *App) inlineHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)
	log.Printf("/o/%s", id)
	p, ok := a.Library.Index(id)
	if !ok {
		w.WriteHeader(404)
		return
	}
	a.serveFile(w, r, p, true)
}

// HTTP handler for /b/id
func (a *App) bookHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)
	log.Printf("/b/%s", id)
	book, ok := a.Library.Book(id)
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		a.executeTemplate(w, "reader.html", BookData{
			Book: &media.Book{ID: ""},
		})
		return
	}
	init := ""
	if len(book.Spine) > 0 {
		init = book.Spine[0]
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "reader.html", BookData{
		Book:     book,
		InitPage: init,
	})
}

// HTTP handler for /t/id
func (a *App) thumbHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)
	log.Printf("/t/%s", id)
	m, ok := a.Library.Index(id)
	if !ok {
		w.WriteHeader(404)
		return
	}
	switch m.FileType.MediaType {
	case media.VIDEO, media.AUDIO:
		m, ok := a.Library.Video(id)
		if !ok {
			w.WriteHeader(500)
			return
		}
		if m.ThumbType == "" {
			break
		}
		w.Header().Set("Cache-Control", "public, max-age=7776000")
		w.Header().Set("Content-Type", m.ThumbType)
		w.Write(m.Thumb)
		return
	case media.BOOK:
		m, ok := a.Library.Book(id)
		if !ok {
			w.WriteHeader(500)
			return
		}
		if m.CoverType == "" {
			break
		}
		w.Header().Set("Cache-Control", "public, max-age=7776000")
		w.Header().Set("Content-Type", m.CoverType)
		w.Write(m.Cover)
		return
	default:
		w.WriteHeader(422)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, "static/default.png")
}

// HTTP handler for /i/id
func (a *App) imageHandler(w http.ResponseWriter, r *http.Request) {
	prefix := getId(r)
	log.Printf("/i/%s", prefix)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "image.html", &struct {
		ImageList media.PathList
		Prefix    string
	}{
		ImageList: a.Library.ImageList(prefix),
		Prefix:    prefix,
	})
}

// HTTP handler for /d/prefix
func (a *App) dirHandler(w http.ResponseWriter, r *http.Request) {
	prefix := getId(r)
	log.Printf("/d/%s", prefix)

	dirs := a.Library.Children(prefix)
	parentPrefix := ""
	if prefix != "" {
		parentPrefix = path.Dir(prefix)
		if parentPrefix == "." {
			parentPrefix = ""
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "directory.html", &struct {
		Prefix       string
		ParentPrefix string
		Paths        []*media.Path
	}{
		Prefix:       prefix,
		ParentPrefix: parentPrefix,
		Paths:        dirs,
	})
}

// HTTP handler for /n/id
func (a *App) infoHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)
	log.Printf("/n/%s", id)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	p, ok := a.Library.Index(id)
	if !ok || p.FileType.MediaType == media.ARCHIVE {
		files := a.Library.Children(id)
		if len(files) > 0 {
			d := []FileData{}
			for _, f := range files {
				d = append(d, FileData{f.Base, f.Virtual, f.FileType.MediaType})
			}
			w.WriteHeader(200)
			json.NewEncoder(w).Encode(DirectoryResponse{
				Status: "success",
				Data:   DirectoryData{d},
			})
			return
		}
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status: "error",
			Error:  ErrorData{404, "File Not Found"},
		})
		return
	}

	playing, ok := a.Library.Video(p.Virtual)
	if !ok {
		w.WriteHeader(422)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status: "error",
			Error:  ErrorData{422, "Unprocessable Content"},
		})
		return
	}

	matchedCaptions := []CaptionSummary{}
	for _, m := range a.Library.Captions(playing) {
		matchedCaptions = append(matchedCaptions, CaptionSummary{
			Ref:     m.Ref,
			SrcLang: m.SrcLang,
		})
	}

	json.NewEncoder(w).Encode(InfoResponse{
		Status: "success",
		Data: MediaData{
			ID:          playing.ID,
			Ref:         playing.Ref,
			Title:       playing.Title,
			Album:       playing.Album.Name,
			Disc:        playing.Disc,
			Track:       playing.Track,
			Description: playing.Description,
			Modified:    playing.Timestamp.UnixMilli(),
			Size:        playing.Size,
			MIMEType:    playing.MIMEType,
			Captions:    matchedCaptions,
		},
	})
}

// HTTP handler for /feed.xml
func (a *App) rssHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("/feed.xml")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Content-Type", "text/xml")
	w.Write(a.Feed)
}
