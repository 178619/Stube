package media

// Path represents a media library path.
type Path struct {
	Real      string
	Virtual   string
	MediaType MediaType
	Base      string
	MIMEType  string
}
