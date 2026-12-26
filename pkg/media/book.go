package media

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"slices"
	"strings"
)

// Book represents metadata for a single book.
type Book struct {
	ID        string
	Ref       string
	Title     string
	Creator   string
	Cover     []byte
	CoverType string
	Date      string
	Path      string
	FileName  string
	TOC       []TOCEntry
	Spine     []string
}

type Container struct {
	RootFiles struct {
		RootFile []struct {
			FullPath  string `xml:"full-path,attr"`
			MediaType string `xml:"media-type,attr"`
		} `xml:"rootfile"`
	} `xml:"rootfiles"`
}

type item struct {
	Href       string `xml:"href,attr"`
	Id         string `xml:"id,attr"`
	MediaType  string `xml:"media-type,attr"`
	Properties string `xml:"properties,attr"`
}

type Package struct {
	Root     string
	Metadata struct {
		Identifier string `xml:"identifier"`
		Title      string `xml:"title"`
		Creator    string `xml:"creator"`
		Language   string `xml:"language"`
		Date       string `xml:"date"`
		Meta       []struct {
			Name    string `xml:"name,attr"`
			Content string `xml:"content,attr"`
		} `xml:"meta"`
	} `xml:"metadata"`
	Manifest struct {
		Item []item `xml:"item"`
	} `xml:"manifest"`
	Spine struct {
		Toc     string `xml:"toc,attr"`
		Itemref []struct {
			Idref string `xml:"idref,attr"`
		} `xml:"itemref"`
	} `xml:"spine"`
}

type TOCList struct {
	XMLName xml.Name
	Li      []struct {
		A struct {
			Href string `xml:"href,attr"`
			Text string `xml:",innerxml"`
		} `xml:"a"`
		Span struct {
			Text string `xml:",innerxml"`
		} `xml:"span"`
		Ol *TOCList `xml:"ol"`
	} `xml:"li"`
}

type TOCEntry struct {
	Href     string
	Text     string
	Children []TOCEntry
}

type TOCXHTML struct {
	Head struct {
		Title string `xml:"title"`
		Meta  []struct {
			Name    string `xml:"name,attr"`
			Content string `xml:"content,attr"`
		} `xml:"meta"`
	} `xml:"head"`
	Body struct {
		Nav []struct {
			Type string   `xml:"type,attr"`
			Ol   *TOCList `xml:"ol"`
		} `xml:"nav"`
	} `xml:"body"`
}

type NavPoint struct {
	Id        string `xml:"id,attr"`
	PlayOrder int    `xml:"playOrder,attr"`
	NavLabel  struct {
		Text string `xml:"text"`
	} `xml:"navLabel"`
	Content struct {
		Src string `xml:"src,attr"`
	} `xml:"content"`
	NavPoint []NavPoint `xml:"navPoint"`
}

type TOCNCX struct {
	Head struct {
		Meta []struct {
			Name    string `xml:"name,attr"`
			Content string `xml:"content,attr"`
		} `xml:"meta"`
	} `xml:"head"`
	DocTitle struct {
		Text string `xml:"text"`
	} `xml:"docTitle"`
	NavMap struct {
		NavPoint []NavPoint `xml:"navPoint"`
	} `xml:"navMap"`
}

func extractText(s string) string {
	var result strings.Builder
	var t, q bool
	for _, c := range s {
		if t {
			if c == '"' {
				q = !q
			} else if c == '>' && !q {
				t = false
			}
			continue
		}
		if c == '<' {
			t = true
			continue
		}
		result.WriteRune(c)
	}
	return result.String()
}

func (i *item) read(z *zip.ReadCloser, r string) ([]byte, error) {
	return readFile(z, path.Join(r, i.Href))
}

func (i *item) hasProperty(p string) bool {
	return slices.Contains(strings.Fields(i.Properties), p)
}

func readFile(z *zip.ReadCloser, n string) ([]byte, error) {
	f, err := z.Reader.Open(n)
	if err != nil {
		return nil, errors.New("zip: failed to open file")
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, errors.New("zip: failed to read file")
	}
	return b, nil
}

func getRootFileName(z *zip.ReadCloser) (string, error) {
	t, err := readFile(z, "META-INF/container.xml")
	if err != nil {
		return "", err
	}
	var x Container
	if err = xml.Unmarshal([]byte(t), &x); err != nil {
		return "", err
	}
	if len(x.RootFiles.RootFile) == 0 {
		return "", errors.New("book: no rootfile")
	}
	return x.RootFiles.RootFile[0].FullPath, nil
}

func parseRootFile(z *zip.ReadCloser, n string) (*Package, error) {
	t, err := readFile(z, n)
	if err != nil {
		return nil, err
	}
	var x Package
	if err = xml.Unmarshal([]byte(t), &x); err != nil {
		return nil, err
	}
	x.Root = path.Dir(n)
	return &x, nil
}

func (n TOCList) TOCEntry() []TOCEntry {
	l := make([]TOCEntry, len(n.Li))
	for i, nav := range n.Li {
		l[i] = TOCEntry{
			Href: nav.A.Href,
		}
		if nav.A.Text != "" {
			l[i].Text = nav.A.Text
		} else if nav.Span.Text != "" {
			l[i].Text = nav.Span.Text
		}
		if nav.Ol != nil {
			l[i].Children = nav.Ol.TOCEntry()
		}
	}
	return l
}

func parseTOCXHTML(z *zip.ReadCloser, toc item, r string) ([]TOCEntry, error) {
	t, err := toc.read(z, r)
	if err != nil {
		return nil, errors.New("book: TOC file cannot be read")
	}
	var d TOCXHTML
	if err = xml.Unmarshal([]byte(t), &d); err != nil {
		return nil, err
	}
	for _, nav := range d.Body.Nav {
		if nav.Type == "toc" {
			if nav.Ol == nil {
				return nil, errors.New("book: TOC file is malformed")
			}
			e := nav.Ol.TOCEntry()
			for i := range e {
				e[i].normalize(path.Dir(toc.Href))
			}
			return e, nil
		}
	}
	return nil, errors.New("book: TOC contents cannot be found")
}

func (n *NavPoint) TOCEntry() TOCEntry {
	e := TOCEntry{
		Href: n.Content.Src,
		Text: n.NavLabel.Text,
	}
	if len(n.NavPoint) > 0 {
		for _, nav := range n.NavPoint {
			e.Children = append(e.Children, nav.TOCEntry())
		}
	}
	return e
}

func parseTOCNCX(z *zip.ReadCloser, toc item, r string) ([]TOCEntry, error) {
	t, err := toc.read(z, r)
	if err != nil {
		return nil, errors.New("book: TOC file cannot be read")
	}
	var d TOCNCX
	if err = xml.Unmarshal([]byte(t), &d); err != nil {
		return nil, err
	}
	l := make([]TOCEntry, len(d.NavMap.NavPoint))
	for i, nav := range d.NavMap.NavPoint {
		e := nav.TOCEntry()
		e.normalize(path.Dir(toc.Href))
		l[i] = e
	}
	return l, nil
}

func (r *Package) getTOC(z *zip.ReadCloser) ([]TOCEntry, error) {
	for _, i := range r.Manifest.Item {
		if i.hasProperty("nav") {
			return parseTOCXHTML(z, i, r.Root)
		}
	}
	for _, i := range r.Manifest.Item {
		if i.Id == r.Spine.Toc {
			return parseTOCNCX(z, i, r.Root)
		}
	}
	return nil, errors.New("book: TOC file cannot be found")
}

func (t *TOCEntry) normalize(p string) {
	if t.Text != "" {
		t.Text = extractText(t.Text)
	}
	for i := range t.Children {
		t.Children[i].normalize(p)
	}
	if p == "." {
		return
	}
	if t.Href != "" {
		t.Href = path.Join(p, t.Href)
	}
}

// ParseBook parses an ePub file's metadata and returns a Book.
func ParseBook(p *Path, z *zip.ReadCloser) (*Book, error) {
	n, err := getRootFileName(z)
	if err != nil {
		return nil, err
	}
	r, err := parseRootFile(z, n)
	if err != nil {
		return nil, err
	}
	t, err := r.getTOC(z)
	if err != nil {
		return nil, err
	}
	for i := range t {
		t[i].normalize(path.Join("/o", replacer.Replace(p.Virtual), r.Root))
	}
	var cover *item
	for _, i := range r.Manifest.Item {
		if i.hasProperty("cover-image") {
			cover = &i
			break
		}
	}
	if cover == nil {
		for _, meta := range r.Metadata.Meta {
			if meta.Name == "cover" {
				for _, i := range r.Manifest.Item {
					if i.Id == meta.Content {
						cover = &i
						break
					}
				}
				break
			}
		}
	}
	title := r.Metadata.Title
	if title == "" {
		title = p.Base
	}
	spine := make([]string, len(r.Spine.Itemref))
	for i, f := range r.Spine.Itemref {
		for _, m := range r.Manifest.Item {
			if m.Id == f.Idref {
				spine[i] = path.Join(r.Root, m.Href)
				break
			}
		}
		if spine[i] == "" {
			return nil, errors.New("book: reference does not resolve")
		}
	}

	b := &Book{
		ID:       p.Virtual,
		Ref:      replacer.Replace(p.Virtual),
		Title:    title,
		Creator:  r.Metadata.Creator,
		Date:     r.Metadata.Date,
		Path:     p.Real,
		FileName: p.Base,
		TOC:      t,
		Spine:    spine,
	}
	if cover != nil {
		if c, err := cover.read(z, r.Root); err == nil {
			b.Cover = c
			b.CoverType = cover.MediaType
		}
	}
	return b, nil
}
