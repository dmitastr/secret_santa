package event

type Event struct {
	Title   string `json:"title"`
	Text    string `json:"text"`
	Creator int64  `json:"creator"`
}
