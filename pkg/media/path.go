package media

// Path represents a media library path.
type Path struct {
	Real     string
	Virtual  string
	FileType FileType
	Base     string
	Archive  *Path
}
