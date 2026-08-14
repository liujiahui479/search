package answerdb

type Key struct {
	AnswerID    int64
	AnswerToken int64
}

type AnswerMeta struct {
	AnswerID       int64
	AnswerToken    int64
	AnswerMemberID int64
	QuestionID     int64
}

func (a *AnswerMeta) GetAnswerID() int64 {
	if a == nil {
		return 0
	}
	return a.AnswerID
}
func (a *AnswerMeta) GetQuestionID() int64 {
	if a == nil {
		return 0
	}
	return a.QuestionID
}
func (a *AnswerMeta) GetAnswerMemberID() int64 {
	if a == nil {
		return 0
	}
	return a.AnswerMemberID
}
