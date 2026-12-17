package app

import (
	"encoding/json"
	"log"
	"net/http"
	"path"
	"sort"

	"github.com/178619/stube/pkg/media"
	"github.com/gorilla/mux"
)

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

type ErrorResponse struct {
	Status string `json:"status"`
	Error  struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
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
	a.executeTemplate(w, "home.html", &struct {
		Playlist media.Playlist
	}{
		Playlist: a.Library.Playlist(),
	})
}

// HTTP handler for /v/id
func (a *App) pageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	prefix, ok := vars["prefix"]
	if ok {
		id = path.Join(prefix, id)
	}
	log.Printf("/v/%s", id)
	playing, ok := a.Library.Videos[id]
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		a.executeTemplate(w, "video.html", &struct {
			Playing  *media.Video
			Playlist media.Playlist
			Captions map[string]*media.Caption
		}{
			Playing:  &media.Video{ID: ""},
			Playlist: a.Library.Playlist(),
			Captions: a.Library.Captions,
		})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "video.html", &struct {
		Playing  *media.Video
		Playlist media.Playlist
		Captions map[string]*media.Caption
	}{
		Playing:  playing,
		Playlist: a.Library.Playlist(),
		Captions: a.Library.Captions,
	})
}

// HTTP handler for /m/id
func (a *App) musicHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	prefix, ok := vars["prefix"]
	if ok {
		id = path.Join(prefix, id)
	}
	log.Printf("/m/%s", id)
	playing, ok := a.Library.Videos[id]
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		a.executeTemplate(w, "music.html", &struct {
			Playing  *media.Video
			Playlist media.Playlist
			Captions map[string]*media.Caption
		}{
			Playing:  &media.Video{ID: ""},
			Playlist: a.Library.AlbumPlaylist(""),
			Captions: a.Library.Captions,
		})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "music.html", &struct {
		Playing  *media.Video
		Playlist media.Playlist
		Captions map[string]*media.Caption
	}{
		Playing:  playing,
		Playlist: a.Library.AlbumPlaylist(playing.Album),
		Captions: a.Library.Captions,
	})
}

// HTTP handler for /e/id
func (a *App) embedHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	prefix, ok := vars["prefix"]
	if ok {
		id = path.Join(prefix, id)
	}
	log.Printf("/e/%s", id)
	playing, ok := a.Library.Videos[id]
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		a.executeTemplate(w, "embed.html", &struct {
			Playing  *media.Video
			Captions map[string]*media.Caption
		}{
			Playing:  &media.Video{ID: ""},
			Captions: a.Library.Captions,
		})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	a.executeTemplate(w, "embed.html", &struct {
		Playing  *media.Video
		Captions map[string]*media.Caption
	}{
		Playing:  playing,
		Captions: a.Library.Captions,
	})
}

// HTTP handler for /f/id
func (a *App) fileHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	prefix, ok := vars["prefix"]
	if ok {
		id = path.Join(prefix, id)
	}
	log.Printf("/f/%s", id)
	p, err := a.Library.GetPath(id)
	if err != nil {
		w.WriteHeader(404)
		return
	}
	switch p.MediaType {
	case media.CAPTION:
		w.Header().Set("Content-Type", "text/vtt")
	case media.IMAGE:
		m, ok := a.Library.Images[id]
		if !ok {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", m.MIMEType)
	case media.VIDEO, media.AUDIO:
		m, ok := a.Library.Videos[id]
		if !ok {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", m.MIMEType)
	}
	w.Header().Set("Content-Disposition", "attachment; filename=\""+p.Base+"\"")
	http.ServeFile(w, r, p.Real)
}

// HTTP handler for /t/id
func (a *App) thumbHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	prefix, ok := vars["prefix"]
	if ok {
		id = path.Join(prefix, id)
	}
	log.Printf("/t/%s", id)
	m, ok := a.Library.Videos[id]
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

	dirs := a.Library.GetChildren(prefix)
	sort.Slice(dirs, func(i, j int) bool {
		if dirs[i].MediaType != dirs[j].MediaType {
			if dirs[i].MediaType == media.DIRECTORY {
				return true
			}
			if dirs[j].MediaType == media.DIRECTORY {
				return false
			}
			// return dirs[i].MediaType < dirs[j].MediaType
		}
		return dirs[i].Virtual < dirs[j].Virtual
	})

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
	playing, ok := a.Library.Videos[id]
	if !ok {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(ErrorResponse{
			Status: "error",
			Error: struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}{Code: 404, Message: "File Not Found"},
		})
		return
	}

	matchedCaptions := []CaptionSummary{}
	for _, m := range a.Library.Captions {
		if m.Origin == playing.FileName || m.Origin == playing.BaseName {
			matchedCaptions = append(matchedCaptions, CaptionSummary{
				Ref:     m.Ref,
				SrcLang: m.SrcLang,
			})
		}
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
