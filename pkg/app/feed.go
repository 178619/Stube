package app

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/wybiral/feeds"
)

// buildFeed creates RSS feed attribute for App based on Library contents.
func buildFeed(a *App) {
	cfg := a.Config.Feed
	now := time.Now()
	f := &feeds.Feed{
		Title:       cfg.Title,
		Link:        &feeds.Link{Href: cfg.Link},
		Description: cfg.Description,
		Author:      &feeds.Author{},
		Created:     now,
		Copyright:   cfg.Copyright,
	}
	if cfg.Author != nil {
		f.Author = &feeds.Author{
			Name:  cfg.Author.Name,
			Email: cfg.Author.Email,
		}
	}
	var externalURL string
	if len(cfg.ExternalURL) > 0 {
		externalURL = cfg.ExternalURL
	} else if a.Tor != nil {
		onion, err := a.Tor.OnionKey.Onion()
		if err != nil {
			return
		}
		externalURL = fmt.Sprintf("http://%s.onion", onion.ServiceID)
	} else {
		addr := a.Listener.Addr().String()
		if hostname, err := os.Hostname(); err == nil {
			if _, port, err := net.SplitHostPort(addr); err == nil {
				externalURL = fmt.Sprintf("http://%s:%s", hostname, port)
			} else {
				externalURL = fmt.Sprintf("http://%s", hostname)
			}
		} else {
			externalURL = fmt.Sprintf("http://%s", addr)
		}
	}
	for _, v := range a.Library.Playlist() {
		u, err := url.Parse(externalURL)
		if err != nil {
			log.Println("Warning:", err)
			return
		}
		base := u.Path
		u.Path = path.Join(base, "v", v.ID)
		id := u.String()
		u.Path = path.Join(base, "f", v.ID)
		link := u.String()
		f.Items = append(f.Items, &feeds.Item{
			Id:          id,
			Title:       v.Title,
			Link:        &feeds.Link{Href: id},
			Description: v.Description,
			Enclosure: &feeds.Enclosure{
				Url:    link,
				Length: strconv.FormatInt(v.Size, 10),
				Type:   v.MIMEType,
			},
			Author:  f.Author,
			Created: v.Timestamp,
		})
	}
	feed, err := f.ToRss()
	if err != nil {
		return
	}
	a.Feed = []byte(feed)
}
