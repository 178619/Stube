package media

// Path represents a media library path.
type Path struct {
	Path      string // Real Path
	Prefix    string // Virtual Path
	MediaType MediaType
	Base      string
	MIMEType  string
}
