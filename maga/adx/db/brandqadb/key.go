package brandqadb

const (
	ContentTypeAnswer   = "answer"
	ContentTypeQuestion = "question"
	ContentTypeArticle  = "article"
)

type Key struct {
	ContentID   int64
	ContentType string
}
