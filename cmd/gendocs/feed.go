package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"time"

	"github.com/TheVicky1/GitVerse/internal/catalog"
	"github.com/TheVicky1/GitVerse/internal/webui"
)

type atomText struct {
	Type string `xml:"type,attr"`
	Body string `xml:",chardata"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
	Href string `xml:"href,attr"`
}

type atomEntry struct {
	Title   string    `xml:"title"`
	ID      string    `xml:"id"`
	Updated string    `xml:"updated"`
	Link    atomLink  `xml:"link"`
	Summary *atomText `xml:"summary,omitempty"`
}

type atomAuthor struct {
	Name string `xml:"name"`
	URI  string `xml:"uri"`
}

type atomDocument struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Lang    string      `xml:"xml:lang,attr"`
	Title   string      `xml:"title"`
	ID      string      `xml:"id"`
	Updated string      `xml:"updated"`
	Author  atomAuthor  `xml:"author"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

func atomFeed() ([]byte, error) {
	verified, err := time.Parse("2006-01-02", catalog.LastVerified)
	if err != nil {
		return nil, fmt.Errorf("parse catalog verification date: %w", err)
	}
	updated := verified.UTC().Format(time.RFC3339)
	feedURL := webui.SiteURL + "feed.xml"
	doc := atomDocument{
		Lang:    "en",
		Title:   "GitVerse Achievements",
		ID:      feedURL,
		Updated: updated,
		Author:  atomAuthor{Name: "GitVerse", URI: webui.SiteURL},
		Links: []atomLink{
			{Rel: "self", Type: "application/atom+xml", Href: feedURL},
			{Rel: "alternate", Type: "text/html", Href: webui.SiteURL + "achievements/"},
		},
	}
	for _, a := range catalog.Achievements {
		u := webui.SiteURL + "achievements/" + a.Slug + "/"
		e := atomEntry{
			Title:   a.Name,
			ID:      u,
			Updated: updated,
			Link:    atomLink{Rel: "alternate", Type: "text/html", Href: u},
		}
		if a.HowToEarn != "" {
			e.Summary = &atomText{Type: "text", Body: a.HowToEarn}
		}
		doc.Entries = append(doc.Entries, e)
	}
	var b bytes.Buffer
	b.WriteString(xml.Header)
	enc := xml.NewEncoder(&b)
	enc.Indent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode Atom feed: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	b.WriteByte(10)
	return b.Bytes(), nil
}
