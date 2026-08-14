package addfeature

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"strconv"
	"strings"
	"time"

	baseredis "git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/one-rpc-go/grpc-user_behavior/user_behavior"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/cross"
	userpb "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	actionTypeExpose  = "expose"
	actionTypeView    = "view"
	actionTypePlugin  = "plugin"
	actionTypeNatural = "natural"
)

type addFeatureBase struct {
	UserFeatureKV db.KV[int64, *feature.UserInfo]       `inject:"userFeatureKV"`
	UserTagKV     db.KV[int64, *tag_core.ObjectProfile] `inject:"userTagKV"`
	UserDataRedis baseredis.Client                      `inject:"userDataRedis"`
}

func (a *addFeatureBase) ensureFeatureSet(bizUser *zplusUser.User) {
	if bizUser.Features == nil {
		bizUser.Features = &zplusUser.FeatureSet{}
	}
	if bizUser.Features.UserInfo == nil {
		bizUser.Features.UserInfo = &feature.UserInfo{}
	}
	if bizUser.Features.UserInfo.ZplusUser == nil {
		bizUser.Features.UserInfo.ZplusUser = &userpb.ZplusUser{}
	}
	if bizUser.Features.UserInfo.ZplusUser.BehaviorsZplus == nil {
		bizUser.Features.UserInfo.ZplusUser.BehaviorsZplus = &userpb.BehaviorsZplus{}
	}
	if bizUser.Features.UserInfo.ZplusUser.Bert4Rec == nil {
		bizUser.Features.UserInfo.ZplusUser.Bert4Rec = &cross.Bert4Rec{}
	}
}

func (a *addFeatureBase) fillUserFeature(ctx context.Context, user *model.FrameUser, bizUser *zplusUser.User) {
	if a.UserFeatureKV == nil {
		return
	}
	featureInfo, err := a.UserFeatureKV.Get(ctx, user.MemberId())
	if err == nil && featureInfo != nil {
		bizUser.Features.UserInfo = featureInfo
		if bizUser.Features.UserInfo.ZplusUser == nil {
			bizUser.Features.UserInfo.ZplusUser = &userpb.ZplusUser{}
		}
	}
}

func (a *addFeatureBase) fillUserTag(ctx context.Context, user *model.FrameUser, bizUser *zplusUser.User) {
	if a.UserTagKV == nil {
		return
	}
	profile, err := a.UserTagKV.Get(ctx, user.MemberId())
	if err == nil && profile != nil {
		bizUser.Features.UserTagProfile = profile
	}
}

func (a *addFeatureBase) fillSeqFeature(fs *feature.UserInfo, actionType string) {
	now := time.Now()
	limit := 50
	behaviors2 := make([]*userpb.BehaviorZplus2, 0, limit)
	userBehaviors := a.pickBehaviorsForSeq(fs, actionType)
	zplusMap := make(map[string]struct{}, 1000)
	for _, b := range fs.GetLastBehaviors().GetLastViewZplus().GetBehaviors() {
		id := b.GetContentInfo().GetAi().GetDocIdentity().GetId()
		dt := b.GetContentInfo().GetAi().GetDocIdentity().GetDocType()
		if id == 0 || dt == content.DocType_Unknown {
			continue
		}
		zplusMap[fmt.Sprintf("%d:%s", id, dt)] = struct{}{}
	}

	for _, b := range userBehaviors {
		id := b.GetContentInfo().GetAi().GetDocIdentity().GetId()
		dt := b.GetContentInfo().GetAi().GetDocIdentity().GetDocType()
		if id == 0 || dt == content.DocType_Unknown {
			continue
		}
		contentUnit := fmt.Sprintf("%d:%s", id, dt)
		if actionType == actionTypeNatural {
			if _, ok := zplusMap[contentUnit]; !ok && dt == content.DocType_Answer {
				contentUnit = fmt.Sprintf("%d:%s", b.GetContentInfo().GetMeta().GetQuestionProperty().GetQuestionId(), content.DocType_Question)
			}
		}
		serverTime := b.GetBehaviorItem().GetTime().GetZaServerTime()
		if serverTime == 0 {
			continue
		}
		deltaTime := (now.UnixMilli()-serverTime)/1000/60 + 1
		stay := b.GetBehaviorItem().GetBehavior().GetBehaviorParam().GetStayDuration() / 1000
		behaviors2 = append(behaviors2, &userpb.BehaviorZplus2{
			ContentUnit:  contentUnit,
			DeltaTime:    a.logDense(deltaTime, 1.15),
			DurationTime: a.logDense(stay, 1.15),
			Mask:         1,
		})
		if len(behaviors2) >= limit {
			break
		}
	}
	for len(behaviors2) < limit {
		behaviors2 = append(behaviors2, &userpb.BehaviorZplus2{Mask: 0})
	}

	switch actionType {
	case actionTypeExpose:
		fs.ZplusUser.BehaviorsZplus.Behaviors2 = behaviors2
	case actionTypeView:
		fs.ZplusUser.BehaviorsZplus.Behaviors2Click = behaviors2
	case actionTypePlugin:
		fs.ZplusUser.BehaviorsZplus.Behaviors2Plugin = behaviors2
	case actionTypeNatural:
		fs.ZplusUser.BehaviorsZplus.Behaviors2Natural = behaviors2
	}
}

func (a *addFeatureBase) pickBehaviorsForSeq(fs *feature.UserInfo, actionType string) []*userpb.Behavior {
	switch actionType {
	case actionTypeExpose:
		return fs.GetLastBehaviors().GetLastExposeZplus().GetBehaviors()
	case actionTypeView:
		return fs.GetLastBehaviors().GetLastViewZplus().GetBehaviors()
	case actionTypeNatural:
		return fs.GetLastBehaviors().GetLastView().GetBehaviors()
	case actionTypePlugin:
		result := make([]*userpb.Behavior, 0, 64)
		for _, b := range fs.GetLastBehaviors().GetLastActionZplus().GetBehaviors() {
			if b.GetBehaviorItem().GetBehavior().GetBehaviorType() == user_behavior.BehaviorItem_Behavior_ZPlusPluginClick {
				result = append(result, b)
			}
		}
		return result
	default:
		return nil
	}
}

func (a *addFeatureBase) fillSeqFeatureV2(fs *feature.UserInfo, actionType string) {
	now := time.Now()
	content1d := make(map[int64]struct{}, 20)
	content7d := make(map[int64]struct{}, 20)
	content14d := make(map[int64]struct{}, 20)
	behaviors := a.pickBehaviorsForAction(fs, actionType)
	for _, b := range behaviors {
		id := b.GetContentInfo().GetAi().GetDocIdentity().GetId()
		dt := b.GetContentInfo().GetAi().GetDocIdentity().GetDocType()
		if id == 0 || dt == content.DocType_Unknown {
			continue
		}
		key := a.hashString(fmt.Sprintf("%d:%s", id, dt))
		event := time.Unix(b.GetBehaviorItem().GetTime().GetZaServerTime()/1000, 0)
		d := now.Sub(event)
		if d < 24*time.Hour {
			content1d[key] = struct{}{}
		}
		if d < 7*24*time.Hour {
			content7d[key] = struct{}{}
		}
		if d < 14*24*time.Hour {
			content14d[key] = struct{}{}
		}
	}
	zplusAction := &userpb.ZplusAction{
		Zplus_1DContent:  a.mapToList(content1d, 60),
		Zplus_7DContent:  a.mapToList(content7d, 60),
		Zplus_14DContent: a.mapToList(content14d, 60),
	}
	switch actionType {
	case "expose":
		fs.ZplusUser.ZplusActionExpose = zplusAction
	case "click":
		fs.ZplusUser.ZplusActionClick = zplusAction
	case "card_click":
		fs.ZplusUser.ZplusActionCardClick = zplusAction
	case "upvote":
		fs.ZplusUser.ZplusActionUpvote = zplusAction
	case "follow":
		fs.ZplusUser.ZplusActionFollow = zplusAction
	case "share":
		fs.ZplusUser.ZplusActionShare = zplusAction
	case "collect":
		fs.ZplusUser.ZplusActionCollect = zplusAction
	case "like":
		fs.ZplusUser.ZplusActionLike = zplusAction
	case "comment":
		fs.ZplusUser.ZplusActionComment = zplusAction
	case "downvote":
		fs.ZplusUser.ZplusActionDownvote = zplusAction
	}
}

func (a *addFeatureBase) pickBehaviorsForAction(fs *feature.UserInfo, actionType string) []*userpb.Behavior {
	switch actionType {
	case "expose":
		return fs.GetLastBehaviors().GetLastExposeZplus().GetBehaviors()
	case "click":
		return fs.GetLastBehaviors().GetLastViewZplus().GetBehaviors()
	default:
		var behaviorType user_behavior.BehaviorItem_Behavior_BehaviorType
		switch actionType {
		case "card_click":
			behaviorType = user_behavior.BehaviorItem_Behavior_ZPlusPluginClick
		case "upvote":
			behaviorType = user_behavior.BehaviorItem_Behavior_Upvote
		case "follow":
			behaviorType = user_behavior.BehaviorItem_Behavior_Follow
		case "share":
			behaviorType = user_behavior.BehaviorItem_Behavior_Share
		case "collect":
			behaviorType = user_behavior.BehaviorItem_Behavior_Collect
		case "like":
			behaviorType = user_behavior.BehaviorItem_Behavior_Like
		case "comment":
			behaviorType = user_behavior.BehaviorItem_Behavior_Comment
		case "downvote":
			behaviorType = user_behavior.BehaviorItem_Behavior_Downvote
		}
		result := make([]*userpb.Behavior, 0, 100)
		for _, b := range fs.GetLastBehaviors().GetLastActionZplus().GetBehaviors() {
			if b.GetBehaviorItem().GetBehavior().GetBehaviorType() == behaviorType {
				result = append(result, b)
			}
		}
		return result
	}
}

func (a *addFeatureBase) fillGoodView(fs *feature.UserInfo) {
	gv := &userpb.GoodView{}
	for _, b := range fs.GetLastBehaviors().GetLastViewZplus().GetBehaviors() {
		stay := b.GetBehaviorItem().GetBehavior().GetBehaviorParam().GetStayDuration() / 1000
		key := fmt.Sprintf("%d#%s", b.GetContentInfo().GetAi().GetDocIdentity().GetId(), b.GetContentInfo().GetAi().GetDocIdentity().GetDocType())
		if stay >= 10 && stay < 30 {
			gv.GoodViewZplus_10S = append(gv.GoodViewZplus_10S, key)
		} else if stay >= 30 && stay < 60 {
			gv.GoodViewZplus_30S = append(gv.GoodViewZplus_30S, key)
		} else if stay >= 60 && stay < 3600 {
			gv.GoodViewZplus_60S = append(gv.GoodViewZplus_60S, key)
		}
	}
	fs.ZplusUser.GoodView = gv
}

func (a *addFeatureBase) fillNaturalSession(fs *feature.UserInfo) {
	now := time.Now()
	limit := 20
	contentSet := make(map[string]struct{}, limit)
	for _, b := range fs.GetLastBehaviors().GetLastView().GetBehaviors() {
		if now.Sub(time.Unix(b.GetBehaviorItem().GetTime().GetZaServerTime()/1000, 0)) > 5*time.Minute {
			continue
		}
		key := fmt.Sprintf("%d_%d", b.GetContentInfo().GetAi().GetDocIdentity().GetId(), b.GetContentInfo().GetAi().GetDocIdentity().GetDocType())
		if len(contentSet) < limit {
			contentSet[key] = struct{}{}
		}
	}
	ns := &userpb.NaturalSession{LastViewNaturalContentUnit_5Min: make([]string, 0, len(contentSet))}
	for k := range contentSet {
		ns.LastViewNaturalContentUnit_5Min = append(ns.LastViewNaturalContentUnit_5Min, k)
	}
	fs.ZplusUser.NaturalSession = ns
}

func (a *addFeatureBase) fillUserSession(fs *feature.UserInfo) {
	st := &feature.UserRecentStatis{}
	now := time.Now()
	for _, b := range fs.GetLastBehaviors().GetLastExpose().GetBehaviors() {
		d := now.Sub(time.Unix(b.GetBehaviorItem().GetTime().GetZaServerTime()/1000, 0))
		if d < 30*time.Second {
			st.Last_30SViewNumber++
		}
		if d < 5*time.Minute {
			st.Last_5MinViewNumber++
		}
		if d < 10*time.Minute {
			st.Last_10MinViewNumber++
		}
	}
	for _, b := range fs.GetLastBehaviors().GetLastView().GetBehaviors() {
		d := now.Sub(time.Unix(b.GetBehaviorItem().GetTime().GetZaServerTime()/1000, 0))
		if d < 30*time.Second {
			st.Last_30SClickNumber++
		}
		if d < 5*time.Minute {
			st.Last_5MinClickNumber++
		}
		if d < 10*time.Minute {
			st.Last_10MinClickNumber++
		}
	}
	fs.UserRecentStatis = st
}

func (a *addFeatureBase) fillUserPluginClickStat(ctx context.Context, fs *feature.UserInfo) {
	if a.UserDataRedis == nil || fs.GetAi() == nil || fs.GetAi().GetUserIdentity() == nil {
		return
	}
	memberID := fs.GetAi().GetUserIdentity().GetId()
	keys := []string{
		fmt.Sprintf("ad_ug_7_%d", memberID),
		fmt.Sprintf("ad_ug_14_%d", memberID),
		fmt.Sprintf("ad_ug_30_%d", memberID),
		fmt.Sprintf("ad_ug_60_%d", memberID),
	}
	values, err := a.UserDataRedis.MGet(ctx, keys...).Result()
	if err != nil || len(values) != 4 {
		return
	}
	fs.ZplusUser.Last_7DPluginClickNumber = int32(a.parseInt64(values[0]))
	fs.ZplusUser.Last_14DPluginClickNumber = int32(a.parseInt64(values[1]))
	fs.ZplusUser.Last_30DPluginClickNumber = int32(a.parseInt64(values[2]))
	fs.ZplusUser.Last_60DPluginClickNumber = int32(a.parseInt64(values[3]))
}

func (a *addFeatureBase) fillUserPluginClickList(ctx context.Context, fs *feature.UserInfo) {
	if a.UserDataRedis == nil || fs.GetAi() == nil || fs.GetAi().GetUserIdentity() == nil {
		return
	}
	key := fmt.Sprintf("plugin_click_list_%d", fs.GetAi().GetUserIdentity().GetId())
	raw, err := a.UserDataRedis.Get(ctx, key).Result()
	if err != nil || raw == "" {
		return
	}
	now := time.Now()
	advSet := make(map[int64]struct{}, 16)
	pluginSet := make(map[int64]struct{}, 16)
	for _, click := range strings.Split(raw, ",") {
		parts := strings.Split(click, "#")
		if len(parts) < 3 {
			continue
		}
		ts, err1 := strconv.ParseInt(parts[0], 10, 64)
		adv, err2 := strconv.ParseInt(parts[1], 10, 64)
		pid, err3 := strconv.ParseInt(parts[2], 10, 64)
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		if now.Sub(time.Unix(ts/1000, 0)) > 7*24*time.Hour {
			continue
		}
		advSet[adv] = struct{}{}
		pluginSet[pid] = struct{}{}
	}
	advList := make([]int64, 0, len(advSet))
	pluginList := make([]int64, 0, len(pluginSet))
	for k := range advSet {
		advList = append(advList, k)
	}
	for k := range pluginSet {
		pluginList = append(pluginList, k)
	}
	fs.ZplusUser.PluginClick = &userpb.PluginClick{
		PluginClickList_7D:           pluginList,
		PluginClickAdvertiserList_7D: advList,
	}
}

func (a *addFeatureBase) fillUeFeed(fs *feature.UserInfo) {
	if fs.GetHomeFeedUserEmbedding() == nil {
		return
	}
	fs.ZplusUser.UserFeedEmbedding = fs.GetHomeFeedUserEmbedding().GetValues()
}

func (a *addFeatureBase) fillSeqItemAttributes(fs *feature.UserInfo) {
	s := &userpb.TextAttributeSession{}
	for _, b := range fs.GetLastBehaviors().GetLastView().GetBehaviors() {
		s.LastReadContentLength = append(s.LastReadContentLength, int32(b.GetContentInfo().GetMeta().GetContentLen()))
		s.LastReadTitleLength = append(s.LastReadTitleLength, b.GetContentInfo().GetMeta().GetTitleLength())
		s.LastReadContentAge = append(s.LastReadContentAge, b.GetContentInfo().GetMeta().GetContentAge())
		if len(s.LastReadContentLength) > 199 {
			break
		}
	}
	fs.ZplusUser.TextAttributeSession = s
}

func (a *addFeatureBase) fillBert4rec(fs *feature.UserInfo, actionType string) {
	behaviors := fs.GetLastBehaviors().GetLastViewZplus().GetBehaviors()
	if actionType == actionTypeNatural {
		behaviors = fs.GetLastBehaviors().GetLastView().GetBehaviors()
	}
	limit := 300
	seq := make([]*cross.Bert4RecItem, 0, limit)
	seq = append(seq, &cross.Bert4RecItem{ContentUnit: "[CLS]", Pos: 1, Mask: 1})
	pos := int32(2)
	for _, b := range behaviors {
		id := b.GetContentInfo().GetAi().GetDocIdentity().GetId()
		dt := b.GetContentInfo().GetAi().GetDocIdentity().GetDocType()
		if id == 0 || dt == content.DocType_Unknown {
			continue
		}
		seq = append(seq, &cross.Bert4RecItem{ContentUnit: fmt.Sprintf("%d:%d", id, dt), Pos: pos, Mask: 1})
		pos++
		if len(seq) >= limit {
			break
		}
	}
	for len(seq) < limit {
		seq = append(seq, &cross.Bert4RecItem{ContentUnit: "[PAD]", Pos: pos, Mask: 0})
		pos++
	}
	if actionType == actionTypeNatural {
		fs.ZplusUser.Bert4Rec.Seq2 = seq
	} else {
		fs.ZplusUser.Bert4Rec.Seq1 = seq
	}
}

func (a *addFeatureBase) initUserFm(fs *feature.UserInfo) {
	fs.ZplusUser.UserFm1 = &userpb.UserFmFeture{}
	fs.ZplusUser.UserFm2 = &userpb.UserFmFeture{}
	fs.ZplusUser.UserFm3 = &userpb.UserFmFeture{}
	fs.ZplusUser.UserFm4 = &userpb.UserFmFeture{}
	fs.ZplusUser.UserFm5 = &userpb.UserFmFeture{}
	fs.ZplusUser.UserFm6 = &userpb.UserFmFeture{}
	fs.ZplusUser.UserFm7 = &userpb.UserFmFeture{}
	fs.ZplusUser.UserFm8 = &userpb.UserFmFeture{}
	fs.ZplusUser.UserFm9 = &userpb.UserFmFeture{}
}

func (a *addFeatureBase) fillContentImageFeatureSet(items []*model.FrameItem) {
	for _, item := range items {
		contentInfo := zplusItem.ZplusItem3(item).GetContent().GetFeatureInfo().GetContentInfo()
		if contentInfo == nil || contentInfo.ZplusInfo == nil || contentInfo.ZplusInfo.ImagesInfo == nil {
			continue
		}
		contentInfo.ZplusInfo.ImagesInfo.ImageAvgEmbedding = contentInfo.ZplusInfo.ImagesInfo.DynamicImageAvgEmbedding
	}
}

func (a *addFeatureBase) logDense(staytime int64, low float64) int64 {
	if staytime <= 0 {
		staytime = math.MaxInt64
	}
	return int64(math.Log(math.Max(float64(staytime), 0)+1) / math.Log(low))
}

func (a *addFeatureBase) hashString(s string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return int64(h.Sum64())
}

func (a *addFeatureBase) mapToList(m map[int64]struct{}, limit int) []int64 {
	r := make([]int64, 0, len(m))
	for k := range m {
		r = append(r, k)
		if len(r) >= limit {
			break
		}
	}
	return r
}

func (a *addFeatureBase) parseInt64(v any) int64 {
	s, ok := v.(string)
	if !ok || s == "" {
		return 0
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func (a *addFeatureBase) parseEmbedding(value string) []float32 {
	parts := strings.Split(value, ",")
	result := make([]float32, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 32)
		if err != nil {
			return nil
		}
		result = append(result, float32(v))
	}
	return result
}

// @TYPE: feature_builder
type ContentImageFeatureSet struct {
	addFeatureBase
}

func (l *ContentImageFeatureSet) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	l.fillContentImageFeatureSet(items)
	return nil
}

// @TYPE: feature_builder
type SeqFeature struct {
	addFeatureBase
	ActionType string `config:"actionType"`
}

func (l *SeqFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if l.ActionType == "" {
		return nil
	}
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillSeqFeature(bizUser.Features.UserInfo, l.ActionType)
	return nil
}

// @TYPE: feature_builder
type SeqFeatureV2 struct {
	addFeatureBase
	ActionType string `config:"actionType"`
}

func (l *SeqFeatureV2) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if l.ActionType == "" {
		return nil
	}
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillSeqFeatureV2(bizUser.Features.UserInfo, l.ActionType)
	return nil
}

// @TYPE: feature_builder
type GoodViewFeature struct {
	addFeatureBase
}

func (l *GoodViewFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillGoodView(bizUser.Features.UserInfo)
	return nil
}

// @TYPE: feature_builder
type NaturalSessionFeature struct {
	addFeatureBase
}

func (l *NaturalSessionFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillNaturalSession(bizUser.Features.UserInfo)
	return nil
}

// @TYPE: feature_builder
type UserSessionFeature struct {
	addFeatureBase
}

func (l *UserSessionFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillUserSession(bizUser.Features.UserInfo)
	return nil
}

// @TYPE: feature_builder
type HomeFeedUserEmbFeature struct {
	addFeatureBase
}

func (l *HomeFeedUserEmbFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	return nil
}

// @TYPE: feature_builder
type UserPluginClickStatFeature struct {
	addFeatureBase
}

func (l *UserPluginClickStatFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillUserPluginClickStat(ctx, bizUser.Features.UserInfo)
	return nil
}

// @TYPE: feature_builder
type UserPluginClickListFeature struct {
	addFeatureBase
}

func (l *UserPluginClickListFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillUserPluginClickList(ctx, bizUser.Features.UserInfo)
	return nil
}

// @TYPE: feature_builder
type UeFeedFeature struct {
	addFeatureBase
}

func (l *UeFeedFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillUeFeed(bizUser.Features.UserInfo)
	return nil
}

// @TYPE: feature_builder
type SeqItemAttributesFeature struct {
	addFeatureBase
}

func (l *SeqItemAttributesFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillSeqItemAttributes(bizUser.Features.UserInfo)
	return nil
}

// @TYPE: feature_builder
type Bert4recFeature struct {
	addFeatureBase
	ActionType string `config:"actionType"`
}

func (l *Bert4recFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if l.ActionType == "" {
		return nil
	}
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.fillBert4rec(bizUser.Features.UserInfo, l.ActionType)
	return nil
}

// @TYPE: feature_builder
type UserFmInitFeature struct {
	addFeatureBase
}

func (l *UserFmInitFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}
	l.ensureFeatureSet(bizUser)
	l.initUserFm(bizUser.Features.UserInfo)
	return nil
}
