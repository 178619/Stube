package media

import "sort"

// Playlist holds an array of videos capable of sorting by Timestamp.
type Playlist []*Video

// Len returns length of array (for sorting).
func (p Playlist) Len() int {
	return len(p)
}

// Swap swaps two values in array by index (for sorting).
func (p Playlist) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

// Less returns true if p[i] Timestamp is after p[j] (for sorting).
func (p Playlist) Less(i, j int) bool {
	return p[i].Timestamp.After(p[j].Timestamp)
}

// SortByTrack stably sorts the playlist by disc and track number (for sorting).
func (p Playlist) SortByTrack() {
	sort.SliceStable(p, func(i, j int) bool {
		return p[i].Disc<<16+p[i].Track < p[j].Disc<<16+p[j].Track
	})
}

// SortByAlbum sorts the playlist by album (for sorting).
func (p Playlist) SortByAlbum() {
	sort.Slice(p, func(i, j int) bool {
		return p[i].Album.Name < p[j].Album.Name || p[i].Album.Name == p[j].Album.Name && p[i].Album.Artist < p[j].Album.Artist
	})
}

type PathList []*Path

// Len returns length of array (for sorting).
func (p PathList) Len() int {
	return len(p)
}

// Swap swaps two values in array by index (for sorting).
func (p PathList) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

// Less returns true if p[i] Timestamp is after p[j] (for sorting).
func (p PathList) Less(i, j int) bool {
	return p[i].Base < p[j].Base
}

type BookList []*Book

// Len returns length of array (for sorting).
func (p BookList) Len() int {
	return len(p)
}

// Swap swaps two values in array by index (for sorting).
func (p BookList) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

// Less returns true if p[i] Timestamp is after p[j] (for sorting).
func (p BookList) Less(i, j int) bool {
	return p[i].Title < p[j].Title
}
