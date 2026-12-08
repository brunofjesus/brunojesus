package rss

import (
	"bytes"
	"encoding/xml"
	"time"
)

type Feed struct {
	XMLName      xml.Name `xml:"rss"`
	Version      string   `xml:"version,attr"`
	XMLNSContent string   `xml:"xmlns:content,attr"`
	Channel      Channel  `xml:"channel"`
}

type Channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Items       []Item `xml:"item"`
}

type Item struct {
	Title   string      `xml:"title"`
	Link    string      `xml:"link"`
	GUID    string      `xml:"guid"`
	PubDate string      `xml:"pubDate"`
	Content ItemContent `xml:"content:encoded"`
}

type ItemContent struct {
	XMLName xml.Name `xml:"content:encoded"`
	Content string   `xml:",cdata"`
}

func NewFeed(title, link, description string, items []Item) *Feed {
	return &Feed{
		Version:      "2.0",
		XMLNSContent: "http://purl.org/rss/1.0/modules/content/",
		Channel: Channel{
			Title:       title,
			Link:        link,
			Description: description,
			Items:       items,
		},
	}
}

func (f *Feed) ToXML() ([]byte, error) {
	buf := bytes.Buffer{}
	buf.WriteString(xml.Header)
	encoder := xml.NewEncoder(&buf)
	encoder.Indent("", "  ")
	err := encoder.Encode(f)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func NewItem(title, link string, date time.Time, html string) Item {
	return Item{
		Title:   title,
		Link:    link,
		GUID:    link,
		PubDate: date.Format(time.RFC1123Z),
		Content: ItemContent{Content: html},
	}
}
