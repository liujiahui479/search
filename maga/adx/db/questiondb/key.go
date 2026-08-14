package questiondb

type Key struct {
	QuestionID    int64
	QuestionToken int64
}

type QuestionMeta struct {
	QuestionID    int64
	QuestionToken int64
	MemberID      int64
	AnswerCount   int64
	Topics        []int64
}

func (q *QuestionMeta) GetQuestionID() int64 {
	if q == nil {
		return 0
	}
	return q.QuestionID
}

func (q *QuestionMeta) GetMemberID() int64 {
	if q == nil {
		return 0
	}
	return q.MemberID
}

func (q *QuestionMeta) GetAnswerCount() int64 {
	if q == nil {
		return 0
	}
	return q.AnswerCount
}

func (q *QuestionMeta) GetTopics() []int64 {
	if q == nil {
		return nil
	}
	return q.Topics
}
