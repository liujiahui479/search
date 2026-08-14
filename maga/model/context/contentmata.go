package context

type ContentMeta struct {
	QuestionID       int64
	QuestionToken    int64
	QuestionMemberID int64
	QuestionTopics   []int64
	AnswerCount      int64
	AnswerID         int64
	AnswerToken      int64
	AnswerMemberID   int64
	ArticleID        int64
	TopicToken       *string
	IsRegulate       bool
	TopicID          int64
	RoundTableToken  string
	NextContentTitle string
	ContentLen       int64
}
