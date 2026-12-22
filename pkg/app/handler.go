package app

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"path"
	"strings"

	"github.com/178619/stube/pkg/media"
	"github.com/gorilla/mux"
)

type PlayData struct {
	Playing  *media.Video
	Playlist media.Playlist
	Captions []*media.Caption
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

// HTTP handler for /v/id
func (a *App) pageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if prefix, ok := vars["prefix"]; ok {
		id = path.Join(prefix, id)
	}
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
	vars := mux.Vars(r)
	id := vars["id"]
	if prefix, ok := vars["prefix"]; ok {
		id = path.Join(prefix, id)
	}
	log.Printf("/m/%s", id)
	playing, ok := a.Library.Video(id)
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		a.executeTemplate(w, "music.html", PlayData{
			Playing:  &media.Video{ID: ""},
			Playlist: a.Library.AlbumPlaylist(""),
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
	vars := mux.Vars(r)
	id := vars["id"]
	if prefix, ok := vars["prefix"]; ok {
		id = path.Join(prefix, id)
	}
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

// HTTP handler for /f/id
func (a *App) fileHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if prefix, ok := vars["prefix"]; ok {
		id = path.Join(prefix, id)
	}
	log.Printf("/f/%s", id)
	p, ok := a.Library.Index(id)
	if !ok {
		w.WriteHeader(404)
		return
	}
	if p.Archive != nil {
		switch p.Archive.FileType.MIMEType {
		case media.EXTENSIONS["ZIP"].MIMEType:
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
			if p.FileType.MIMEType != "" {
				w.Header().Set("Content-Type", string(p.FileType.MIMEType))
			}
			if s, err := f.Stat(); err == nil {
				w.Header().Set("Content-Length", fmt.Sprintf("%d", s.Size()))
			}
			w.Header().Set("Content-Disposition", "attachment; filename=\""+p.Base+"\"")
			io.Copy(w, f)
			return
		default:
			w.WriteHeader(422)
			return
		}
	}
	if p.FileType.MIMEType != "" {
		w.Header().Set("Content-Type", string(p.FileType.MIMEType))
	}
	w.Header().Set("Content-Disposition", "attachment; filename=\""+p.Base+"\"")
	http.ServeFile(w, r, p.Real)
}

// HTTP handler for /t/id
func (a *App) thumbHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if prefix, ok := vars["prefix"]; ok {
		id = path.Join(prefix, id)
	}
	log.Printf("/t/%s", id)
	m, ok := a.Library.Video(id)
	if !ok {
		w.WriteHeader(404)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=7776000")
	if m.ThumbType == "" {
		w.Header().Set("Content-Type", "image/png")
		http.ServeFile(w, r, "static/default.png")
	} else {
		w.Header().Set("Content-Type", m.ThumbType)
		w.Write(m.Thumb)
	}
}

// HTTP handler for /i/id
func (a *App) imageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prefix, ok := vars["prefix"]
	if !ok {
		prefix = ""
	}
	log.Printf("/i/%s", prefix)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "image.html", &struct {
		ImageList media.ImageList
		Prefix    string
	}{
		ImageList: a.Library.ImageList(),
		Prefix:    prefix,
	})
}

// HTTP handler for /d/prefix
func (a *App) dirHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prefix, ok := vars["prefix"]
	if !ok {
		prefix = ""
	}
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
	vars := mux.Vars(r)
	id := vars["id"]
	if prefix, ok := vars["prefix"]; ok {
		id = path.Join(prefix, id)
	}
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
			Album:       playing.Album,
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
