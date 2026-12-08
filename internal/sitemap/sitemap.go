package sitemap

import (
	"bytes"
	"encoding/xml"
)

type Sitemap struct {
	XMLName      xml.Name     `xml:"urlset"`
	XMLNSContent string       `xml:"xmlns,attr"`
	URLs         []SitemapURL `xml:"url"`
}

type SitemapURL struct {
	Loc      string `xml:"loc"`
	LastMod  string `xml:"lastmod,omitempty"`
	Priority string `xml:"priority,omitempty"`
}

func NewSitemap(urls []SitemapURL) *Sitemap {
	return &Sitemap{
		XMLNSContent: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:         urls,
	}
}

func (s *Sitemap) ToXML() ([]byte, error) {
	buf := bytes.Buffer{}
	buf.WriteString(xml.Header)
	encoder := xml.NewEncoder(&buf)
	encoder.Indent("", "  ")
	err := encoder.Encode(s)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
