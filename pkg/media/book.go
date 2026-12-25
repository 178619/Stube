package media

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"html/template"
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
	TOCHTML   *template.HTML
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
	Li      []TOCEntry `xml:"li"`
}

type TOCEntry struct {
	A    *TOCLink `xml:"a"`
	Span *struct {
		Text string `xml:",innerxml"`
	} `xml:"span"`
	Ol *TOCList `xml:"ol"`
}

type TOCLink struct {
	Href string `xml:"href,attr"`
	Text string `xml:",innerxml"`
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

func parseTOCXHTML(z *zip.ReadCloser, toc item, r string) (*TOCList, error) {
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
			nav.Ol.normalize(path.Dir(toc.Href))
			return nav.Ol, nil
		}
	}
	return nil, errors.New("book: TOC contents cannot be found")
}

func (n *NavPoint) TOCEntry() TOCEntry {
	e := TOCEntry{
		A: &TOCLink{
			Href: n.Content.Src,
			Text: n.NavLabel.Text,
		},
	}
	if len(n.NavPoint) > 0 {
		e.Ol = &TOCList{XMLName: xml.Name{Local: "ol"}}
		for _, nav := range n.NavPoint {
			e.Ol.Li = append(e.Ol.Li, nav.TOCEntry())
		}
	}
	return e
}

func parseTOCNCX(z *zip.ReadCloser, toc item, r string) (*TOCList, error) {
	t, err := toc.read(z, r)
	if err != nil {
		return nil, errors.New("book: TOC file cannot be read")
	}
	var d TOCNCX
	if err = xml.Unmarshal([]byte(t), &d); err != nil {
		return nil, err
	}
	l := TOCList{XMLName: xml.Name{Local: "ol"}}
	for _, nav := range d.NavMap.NavPoint {
		l.Li = append(l.Li, nav.TOCEntry())
	}
	l.normalize(path.Dir(toc.Href))
	return &l, nil
}

func (r *Package) getTOC(z *zip.ReadCloser) (*TOCList, error) {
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

func (t *TOCList) XML() (string, error) {
	m, err := xml.Marshal(t)
	if err != nil {
		return "", err
	}
	return string(m), nil
}

func (t *TOCList) HTML() (template.HTML, error) {
	x, err := t.XML()
	if err != nil {
		return "", err
	}
	return template.HTML(x), nil
}

func (t *TOCList) normalize(p string) {
	if p == "." {
		return
	}
	for _, li := range t.Li {
		if li.A != nil {
			li.A.Href = path.Join(p, li.A.Href)
			li.A.Text = extractText(li.A.Text)
		}
		if li.Span != nil {
			li.Span.Text = extractText(li.Span.Text)
		}
		if li.Ol != nil {
			li.Ol.normalize(p)
		}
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
	t.normalize(path.Join("/o", replacer.Replace(p.Virtual), r.Root))
	h, err := t.HTML()
	if err != nil {
		return nil, err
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
		TOCHTML:  &h,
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
