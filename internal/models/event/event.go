package event

import (
	"strings"
	"time"

	"github.com/alexsergivan/transliterator"
)

const maxSlugSize = 20

type Event struct {
	Title     string    `json:"title"`
	Text      string    `json:"text"`
	Slug      string    `json:"slug"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Creator   int64     `json:"creator"`
	ID        int64     `json:"id"`
	IsClosed  bool      `json:"is_closed"`
}

func (e *Event) SetSlug() {
	title := strings.ToLower(e.Title)
	title = strings.Trim(title, " ")
	title = strings.Replace(title, " ", "-", -1)
	title = title[:20]
	tr := transliterator.NewTransliterator(nil)
	result := tr.Transliterate(title, "ru")
	e.Slug = result
}
