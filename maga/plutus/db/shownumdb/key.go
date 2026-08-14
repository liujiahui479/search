package shownumdb

const (
	Article = "article"
	Answer  = "answer"
)

type Key struct {
	ContentType string
	ContentID   int64
}
