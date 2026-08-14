package item

type QuestionInfo struct {
	id            int64
	urlToken      int64
	memberID      int64
	cType         int64
	createdAt     int64
	updatedAt     int64
	isNormal      bool
	isDeleted     bool
	isAnonymous   bool
	isMuted       bool
	isSpecialMute bool
	topicIds      []int32
	followerCount int64
	answerCount   int64
	title         string
	detail        string
	isClosed      bool
	isCommercial  bool
	isQuQuestion  bool
	zticketTags   []int32
	commentCount  int64
	detailLength  int
}

func (f *QuestionInfo) Id() int64 {
	return f.id
}

func (f *QuestionInfo) UrlToken() int64 {
	return f.urlToken
}

func (f *QuestionInfo) MemberID() int64 {
	return f.memberID
}

func (f *QuestionInfo) CType() int64 {
	return f.cType
}

func (f *QuestionInfo) CreatedAt() int64 {
	return f.createdAt
}

func (f *QuestionInfo) UpdatedAt() int64 {
	return f.updatedAt
}

func (f *QuestionInfo) IsNormal() bool {
	return f.isNormal
}

func (f *QuestionInfo) IsDeleted() bool {
	return f.isDeleted
}

func (f *QuestionInfo) IsAnonymous() bool {
	return f.isAnonymous
}

func (f *QuestionInfo) IsMuted() bool {
	return f.isMuted
}

func (f *QuestionInfo) IsSpecialMute() bool {
	return f.isSpecialMute
}

func (f *QuestionInfo) TopicIds() []int32 {
	return f.topicIds
}

func (f *QuestionInfo) FollowerCount() int64 {
	return f.followerCount
}

func (f *QuestionInfo) AnswerCount() int64 {
	return f.answerCount
}

func (f *QuestionInfo) Title() string {
	return f.title
}

func (f *QuestionInfo) Detail() string {
	return f.detail
}

func (f *QuestionInfo) IsClosed() bool {
	return f.isClosed
}

func (f *QuestionInfo) IsCommercial() bool {
	return f.isCommercial
}

func (f *QuestionInfo) IsQuQuestion() bool {
	return f.isQuQuestion
}

func (f *QuestionInfo) ZticketTags() []int32 {
	return f.zticketTags
}

func (f *QuestionInfo) CommentCount() int64 {
	return f.commentCount
}

func (f *QuestionInfo) DetailLength() int {
	return f.detailLength
}

func (f *QuestionInfo) SetUrlToken(urlToken int64) {
	f.urlToken = urlToken
}

func (f *QuestionInfo) SetMemberID(memberID int64) {
	f.memberID = memberID
}

func (f *QuestionInfo) SetCType(cType int64) {
	f.cType = cType
}

func (f *QuestionInfo) SetCreatedAt(createdAt int64) {
	f.createdAt = createdAt
}

func (f *QuestionInfo) SetUpdatedAt(updatedAt int64) {
	f.updatedAt = updatedAt
}

func (f *QuestionInfo) SetIsNormal(isNormal bool) {
	f.isNormal = isNormal
}

func (f *QuestionInfo) SetIsDeleted(isDeleted bool) {
	f.isDeleted = isDeleted
}

func (f *QuestionInfo) SetIsAnonymous(isAnonymous bool) {
	f.isAnonymous = isAnonymous
}

func (f *QuestionInfo) SetIsMuted(isMuted bool) {
	f.isMuted = isMuted
}

func (f *QuestionInfo) SetIsSpecialMute(isSpecialMute bool) {
	f.isSpecialMute = isSpecialMute
}

func (f *QuestionInfo) SetTopicIds(topicIds []int32) {
	f.topicIds = topicIds
}

func (f *QuestionInfo) SetFollowerCount(followerCount int64) {
	f.followerCount = followerCount
}

func (f *QuestionInfo) SetAnswerCount(answerCount int64) {
	f.answerCount = answerCount
}

func (f *QuestionInfo) SetTitle(title string) {
	f.title = title
}

func (f *QuestionInfo) SetDetail(detail string) {
	f.detail = detail
}

func (f *QuestionInfo) SetIsClosed(isClosed bool) {
	f.isClosed = isClosed
}

func (f *QuestionInfo) SetIsCommercial(isCommercial bool) {
	f.isCommercial = isCommercial
}

func (f *QuestionInfo) SetIsQuQuestion(isQuQuestion bool) {
	f.isQuQuestion = isQuQuestion
}

func (f *QuestionInfo) SetZticketTags(zticketTags []int32) {
	f.zticketTags = zticketTags
}

func (f *QuestionInfo) SetCommentCount(commentCount int64) {
	f.commentCount = commentCount
}

func (f *QuestionInfo) SetDetailLength(detailLength int) {
	f.detailLength = detailLength
}

func (f *QuestionInfo) SetId(id int64) {
	f.id = id
}
