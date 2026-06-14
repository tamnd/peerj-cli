package peerj

import "fmt"

// Paper is an academic paper from PeerJ via CrossRef.
type Paper struct {
	Rank      int    `json:"rank"`
	DOI       string `json:"doi"`
	Title     string `json:"title"`
	Authors   string `json:"authors"`
	Journal   string `json:"journal"`
	Published string `json:"published"`
	Cited     int    `json:"cited"`
	URL       string `json:"url"`
}

// wire types for CrossRef API

type wireResponse struct {
	Message wireMessage `json:"message"`
}

type wireMessage struct {
	TotalResults int        `json:"total-results"`
	NextCursor   string     `json:"next-cursor"`
	Items        []wireItem `json:"items"`
}

type wireItem struct {
	DOI            string       `json:"DOI"`
	Title          []string     `json:"title"`
	Author         []wireAuthor `json:"author"`
	Published      wireDate     `json:"published"`
	Type           string       `json:"type"`
	ContainerTitle []string     `json:"container-title"`
	IsReferencedBy int          `json:"is-referenced-by-count"`
}

type wireAuthor struct {
	Given  string `json:"given"`
	Family string `json:"family"`
}

type wireDate struct {
	DateParts [][]int `json:"date-parts"`
}

func wireToPaper(w wireItem, rank int) Paper {
	title := ""
	if len(w.Title) > 0 {
		title = w.Title[0]
	}

	journal := ""
	if len(w.ContainerTitle) > 0 {
		journal = w.ContainerTitle[0]
	}

	published := publishedStr(w.Published)

	authors := authorsStr(w.Author)

	return Paper{
		Rank:      rank,
		DOI:       w.DOI,
		Title:     title,
		Authors:   authors,
		Journal:   journal,
		Published: published,
		Cited:     w.IsReferencedBy,
		URL:       "https://doi.org/" + w.DOI,
	}
}

func publishedStr(d wireDate) string {
	if len(d.DateParts) == 0 || len(d.DateParts[0]) == 0 {
		return ""
	}
	parts := d.DateParts[0]
	if len(parts) >= 2 {
		return fmt.Sprintf("%04d-%02d", parts[0], parts[1])
	}
	return fmt.Sprintf("%04d", parts[0])
}

func authorsStr(authors []wireAuthor) string {
	max := 3
	if len(authors) < max {
		max = len(authors)
	}
	parts := make([]string, 0, max)
	for i := 0; i < max; i++ {
		a := authors[i]
		initials := ""
		if len(a.Given) > 0 {
			initials = string([]rune(a.Given)[:1])
		}
		if a.Family != "" && initials != "" {
			parts = append(parts, a.Family+" "+initials)
		} else if a.Family != "" {
			parts = append(parts, a.Family)
		}
	}
	s := ""
	for i, p := range parts {
		if i > 0 {
			s += ", "
		}
		s += p
	}
	rs := []rune(s)
	if len(rs) > 80 {
		s = string(rs[:79]) + "..."
	}
	return s
}
