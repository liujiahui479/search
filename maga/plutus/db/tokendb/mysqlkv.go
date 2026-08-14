package tokendb

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cast"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type MysqlKV struct {
	DB *sql.DB `inject:"db"`

	token                   map[PlutusTokenKey]*PlutusToken
	contentCreativeID       map[string]*ContentTarget
	view5311                map[int64]*UserDeliverConf
	quickPredictor          map[int64][]*QuickPredictor
	dreamPredictor          map[int64][]*QuickPredictor
	quickPredictorPosition  map[int64][]*QuickPredictor
	quickAutoPriceExplorers map[int64]map[string]*QuickAutoPriceExplorerConf
	notPlayClick            map[int64]struct{}
	ecpmLimit               *[]int64
	hourClick               map[int64]int64
	appList                 map[int64]int64
	viewAsClick             map[int64]*ViewAsClick
	sspDeliver              map[int64]int
	channelTest             map[int64]*ChannelTestConfig
	userSupport             map[int64]*Support
	no5311Freq              map[int64]*No5311Freq
	mobileRTA               *[]int64
	notConvFilter           *[]int64
	notBidFloor             *[]int64
	posPrice                map[int64]float64
	crowdRules              map[int64]*CrowdRule
	notPCTCVR               map[int64]struct{}
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	var err error
	m.token, err = m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new token DB error: %w", err)
	}
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, k PlutusTokenKey) (*PlutusToken, error) {
	v, ok := m.token[k]
	if !ok {
		return nil, fmt.Errorf("token not exist")
	}
	return v, nil
}

func (m *MysqlKV) CrowdRule(adID int64) *CrowdRule {
	return m.crowdRules[adID]
}

func (m *MysqlKV) GetContentCreativeID() map[string]*ContentTarget {
	return m.contentCreativeID
}

func (m *MysqlKV) GetView5311() map[int64]*UserDeliverConf {
	return m.view5311
}

func (m *MysqlKV) CanPlayClick(id int64) bool {
	_, ok := m.notPlayClick[id]
	return !ok
}

func (m *MysqlKV) EcpmLimit(id int64) bool {
	var advs []int64
	if el := m.ecpmLimit; el != nil && len(*el) > 0 {
		advs = *el
	} else {
		return false
	}

	return slices.Contains(advs, id)
}

func (m *MysqlKV) HourClick() map[int64]int64 {
	return m.hourClick
}

func (m *MysqlKV) AppList() map[int64]int64 {
	return m.appList
}

func (m *MysqlKV) QuickPredictor(userID int64) []*QuickPredictor {
	return m.quickPredictor[userID]
}

func (m *MysqlKV) DreamPredictor(userID int64) []*QuickPredictor {
	return m.dreamPredictor[userID]
}

func (m *MysqlKV) QuickPredictorWithPosition(posID string) []*QuickPredictor {
	return m.quickPredictorPosition[cast.ToInt64(posID)]
}

func (m *MysqlKV) QuickAutoPriceExplorers(posID int64, bundleID string) *QuickAutoPriceExplorerConf {
	confs, ok := m.quickAutoPriceExplorers[posID]
	if !ok {
		return nil
	}
	conf, ok := confs[bundleID]
	if !ok {
		return nil
	}
	return conf
}

func (m *MysqlKV) ViewAsClick(userID int64) *ViewAsClick {
	return m.viewAsClick[userID]
}

func (m *MysqlKV) SSPDeliver() map[int64]int {
	return m.sspDeliver
}

func (m *MysqlKV) ChannelTest() map[int64]*ChannelTestConfig {
	return m.channelTest
}

func (m *MysqlKV) UserSupport(id int64) *Support {
	return m.userSupport[id]
}

func (m *MysqlKV) No5311Freq(id int64) bool {
	return m.no5311Freq[id] != nil
}

func (m *MysqlKV) MobileRTA() []int64 {
	if m.mobileRTA == nil {
		return nil
	}
	return *m.mobileRTA
}

func (m *MysqlKV) NotConvFilter() []int64 {
	if m.notConvFilter == nil {
		return nil
	}
	return *m.notConvFilter
}

func (m *MysqlKV) NotBidFloor() []int64 {
	if m.notBidFloor == nil {
		return nil
	}
	return *m.notBidFloor
}

func (m *MysqlKV) PosPrice() map[int64]float64 {
	return m.posPrice
}

func (m *MysqlKV) NotPCTCVR(id int64) bool {
	_, ok := m.notPCTCVR[id]
	return ok
}

func (m *MysqlKV) Set(_ context.Context, _ PlutusTokenKey, _ *PlutusToken) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ PlutusTokenKey) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		token, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load token error: %v", err)
			continue
		}
		m.token = token
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[PlutusTokenKey]*PlutusToken, error) {
	rows, err := m.DB.QueryContext(ctx, `SELECT type, target_id, target_value, token, expand FROM plutus_token WHERE status = 1`)
	if err != nil {
		return nil, fmt.Errorf("execute token sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query token error: %w", err)
	}
	tks := make(map[PlutusTokenKey]*PlutusToken)
	contentCreativeID := make(map[string]*ContentTarget)
	view5311 := make(map[int64]*UserDeliverConf, defaultMapSize)
	notPalyClick := make(map[int64]struct{}, defaultMapSize)
	ecpmLimit := make([]int64, 0, defaultMapSize)
	hourClick := make(map[int64]int64, defaultMapSize)
	appList := make(map[int64]int64, defaultMapSize)
	quickPredictor := make(map[int64][]*QuickPredictor, defaultMapSize)
	dreamPredictor := make(map[int64][]*QuickPredictor, defaultMapSize)
	quickPredictorPosition := make(map[int64][]*QuickPredictor, defaultMapSize)
	quickAutoPriceExplorers := make(map[int64]map[string]*QuickAutoPriceExplorerConf, defaultMapSize)
	viewAsClick := make(map[int64]*ViewAsClick, defaultMapSize)
	sspDeliver := make(map[int64]int, defaultMapSize)
	channelTest := make(map[int64]*ChannelTestConfig, defaultMapSize)
	userSupport := make(map[int64]*Support, defaultMapSize)
	no5311Freq := make(map[int64]*No5311Freq, defaultMapSize)
	mobileRTA := make([]int64, 0, defaultMapSize)
	notConvFilter := make([]int64, 0, defaultMapSize)
	notBidFloor := make([]int64, 0, defaultMapSize)
	posPrice := make(map[int64]float64, defaultMapSize)
	crowdRules := make(map[int64]*CrowdRule, defaultMapSize)
	notPCTCVR := make(map[int64]struct{}, len(m.notPCTCVR)+1)

	dataTime := time.Now()
	for rows.Next() {
		tk := &PlutusToken{}
		if err = rows.Scan(&tk.TokenType, &tk.TargetID, &tk.TargetValue, &tk.Token, &tk.Expand); err != nil {
			return nil, fmt.Errorf("scan token error: %w", err)
		}

		if tk.TargetValue == "nil" {
			tk.TargetValue = ""
		}

		isValid := false
		key := PlutusTokenKey{TokenType: tk.TokenType, TargetID: tk.TargetID, TargetValue: tk.TargetValue, Token: tk.Token}

		switch key.Token {
		case TokenSupportECPM:
			switch key.TokenType {
			case TokenTypeUserID, TokenTypeAdIDType, TokenTypeIndustryID:
				isValid = m.parseSupport(ctx, dataTime, tk)
			}
		case TokenContentTargetedEffectAd:
			if key.TokenType == TokenTypeContent {
				isValid = m.parseTarget(ctx, dataTime, tk)
				if isValid {
					contentCreativeID[tk.TargetValue] = tk.ContentTarget
				}
				continue
			}
		case TokenVideoComponent:
			switch key.TokenType {
			case TokenTypeCreative, TokenTypeAll:
				isValid = m.parseVideoComponent(ctx, tk)
			}
		case Token777BlackContent:
			if key.TokenType == TokenTypeUserID {
				isValid = m.parseFloatCornerBlackContentToken(ctx, tk)
			}
		case Token777Topic:
			if key.TokenType == TokenTypeUserID {
				isValid = m.parseFloatCornerTopic(ctx, tk)
			}
		case TokenView5311:
			if key.TokenType == TokenTypeUserID {
				if conf := m.parseUserDeliver2(ctx, tk); conf != nil {
					view5311[tk.TargetID] = conf
				} else {
					statsd.Increment(fmt.Sprintf(view5311ConfError, zae.Service(), TokenView5311, tk.TargetID))
				}
			} else {
				statsd.Increment(fmt.Sprintf(view5311ConfError, zae.Service(), TokenView5311, tk.TargetID))
			}
		case TokenNotPlayClick:
			if key.TokenType == TokenTypeUserID {
				notPalyClick[key.TargetID] = struct{}{}
			}
		case TokenECPMLimit:
			if key.TokenType == TokenTypeUserID {
				ecpmLimit = append(ecpmLimit, key.TargetID)
			}
		case TokenHourClick:
			if key.TokenType == TokenTypeUserID {
				hourClick[key.TargetID] = cast.ToInt64(tk.Expand)
			}
		case TokenAppList:
			if key.TokenType == TokenTypeUserID {
				appList[key.TargetID] = cast.ToInt64(tk.Expand)
			}
		case TokenQuickPredictor:
			if key.TokenType == TokenTypeUserID {
				if conf := m.parseUserQuickPredictor(ctx, tk); conf != nil {
					quickPredictor[key.TargetID] = conf
				}
			}
		case TokenDreamPredictor:
			if key.TokenType == TokenTypeUserID {
				if conf := m.parseUserQuickPredictor(ctx, tk); conf != nil {
					dreamPredictor[key.TargetID] = conf
				}
			}
		case TokenQuickPredictorPosition:
			if key.TokenType == TokenTypeThirdZoneID {
				if conf := m.parseUserQuickPredictor(ctx, tk); conf != nil {
					quickPredictorPosition[key.TargetID] = conf
				}
			}
		case TokenQuickAutoPriceExplorers:
			if key.TokenType == TokenTypeThirdZoneID {
				if conf := m.parseUserQuickAutoPriceExplorers(ctx, tk); conf != nil {
					quickAutoPriceExplorers[key.TargetID] = conf
				}
			}
		case TokenViewAsClick:
			if key.TokenType == TokenTypeUserID {
				if vac := m.parseViewAsClick(ctx, tk); vac != nil {
					viewAsClick[key.TargetID] = vac
				}
			}
		case TokenSSPDeliver:
			if key.TokenType == TokenTypeUserID {
				sspDeliver[key.TargetID] = cast.ToInt(tk.Expand)
			}
		case TokenChannelTesting:
			if key.TokenType == TokenTypeUserID {
				if ct := m.parseChannelTest(ctx, tk); ct != nil {
					channelTest[key.TargetID] = ct
				}
			}
		case TokenSupport:
			if key.TokenType == TokenTypeUserID {
				if st := m.parseSupport2(ctx, dataTime, tk); st != nil {
					userSupport[key.TargetID] = st
				}
			}
		case TokenNo5311Freq:
			if key.TokenType == TokenTypeUserID {
				if nf := m.parseNo5311Freq(ctx, dataTime, tk); nf != nil {
					no5311Freq[key.TargetID] = nf
				}
			}
		case TokenMobileRTA:
			if key.TokenType == TokenTypeUserID {
				mobileRTA = append(mobileRTA, key.TargetID)
			}
		case TokenNotConvFilter:
			if key.TokenType == TokenTypeUserID {
				notConvFilter = append(notConvFilter, key.TargetID)
			}
		case TokenNotBidFloor:
			if key.TokenType == TokenTypeUserID {
				notBidFloor = append(notBidFloor, key.TargetID)
			}
		case TokenPosEcpm:
			if key.TokenType == TokenTypeThirdZoneID {
				posPrice[key.TargetID] = cast.ToFloat64(tk.Expand)
			}
		case TokenEffectDMPCrowd:
			if key.TokenType == TokenTypeAdIDType && key.TargetID > 0 {
				rule, parseErr := parseCrowdRule(tk.Expand)
				if parseErr != nil {
					log.Errorf(ctx, "token db: parse ad %d crowd config error: %v", key.TargetID, parseErr)
				} else {
					crowdRules[key.TargetID] = rule
				}
			}
			continue
		case TokenNotPCTCVR:
			if key.TokenType == TokenTypeUserID {
				notPCTCVR[key.TargetID] = struct{}{}
			}
			continue
		default:

			isValid = true
		}

		if isValid {
			tks[key] = tk
		}
	}
	m.contentCreativeID = contentCreativeID
	m.view5311 = view5311
	m.notPlayClick = notPalyClick
	m.ecpmLimit = &ecpmLimit
	m.hourClick = hourClick
	m.appList = appList
	m.quickPredictor = quickPredictor
	m.dreamPredictor = dreamPredictor
	m.quickPredictorPosition = quickPredictorPosition
	m.quickAutoPriceExplorers = quickAutoPriceExplorers
	m.viewAsClick = viewAsClick
	m.sspDeliver = sspDeliver
	m.channelTest = channelTest
	m.userSupport = userSupport
	m.no5311Freq = no5311Freq
	m.mobileRTA = &mobileRTA
	m.notConvFilter = &notConvFilter
	m.notBidFloor = &notBidFloor
	m.posPrice = posPrice
	m.crowdRules = crowdRules
	m.notPCTCVR = notPCTCVR
	return tks, nil
}

func parseCrowdRule(expand string) (*CrowdRule, error) {
	rule := &CrowdRule{}
	if err := json.Unmarshal(byteconv.StringToBytes(expand), rule); err != nil {
		return nil, err
	}
	if rule.Mode != CrowdModeInclude && rule.Mode != CrowdModeExclude {
		return nil, fmt.Errorf("invalid mode %q", rule.Mode)
	}
	if len(rule.CrowdIDs) == 0 {
		return nil, fmt.Errorf("empty crowd ids")
	}
	for _, id := range rule.CrowdIDs {
		if id <= 0 {
			return nil, fmt.Errorf("invalid crowd id %d", id)
		}
	}
	return rule, nil
}

const len3 = 3

func (m *MysqlKV) parseVideoComponent(ctx context.Context, tk *PlutusToken) bool {
	vs := strings.Split(tk.Expand, ",")
	if len(vs) != len3 {
		log.Errorf(ctx, "get video component err, value: %s", tk.Expand)
		return false
	}
	tk.Slide = &Slide{
		SlideTimeOne: cast.ToInt64(vs[0]),
		SlideTimeTwo: cast.ToInt64(vs[1]),
		SlideEnd:     cast.ToBool(vs[2]),
	}
	return true
}

func (m *MysqlKV) parseTarget(ctx context.Context, dataTime time.Time, tk *PlutusToken) bool {
	cts := &ContentTarget{}
	if e := json.Unmarshal(byteconv.StringToBytes(tk.Expand), cts); e != nil {
		log.Errorf(ctx, "ray: parse target [%s] error [%s]%s", tk.TargetValue, e.Error(), tk.Expand)
		return false
	}
	if cts.StartTime == "" || cts.EndTime == "" {
		log.Errorf(ctx, "ray: parse target [%s] empty start[%s]end[%s]", tk.TargetValue, cts.StartTime, cts.EndTime)
		return false
	}
	var e error
	if cts.Start, e = time.ParseInLocation("2006-01-02 15:04:05", cts.StartTime, time.Local); e != nil {
		log.Errorf(ctx, "ray: parse target [%s] start error [%s]%s", tk.TargetValue, e.Error(), cts.StartTime)
		return false
	}

	if cts.End, e = time.ParseInLocation("2006-01-02 15:04:05", cts.EndTime, time.Local); e != nil {
		log.Errorf(ctx, "ray: parse target [%s] end error [%s]%s", tk.TargetValue, e.Error(), cts.EndTime)
		return false
	}
	if !m.validData(cts, dataTime) {
		return false
	}

	tk.ContentTarget = cts
	return true
}

func (m *MysqlKV) validData(cts *ContentTarget, dataTime time.Time) bool {
	if len(cts.CreativeID) == 0 {
		return false
	}
	if cts.Start.After(dataTime) {
		return false
	}
	if cts.End.Before(dataTime) {
		return false
	}
	return true
}

func (m *MysqlKV) parseSupport(ctx context.Context, nowTime time.Time, val *PlutusToken) bool {
	ss := &SupportStrategy{}
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), ss); e != nil {
		log.Errorf(ctx, "ray: parse strategy error [%s]%s", e.Error(), val.Token)
		return false
	}
	if ss.StartTime == "" || ss.EndTime == "" {
		log.Errorf(ctx, "ray: %d start[%s]end[%s]", val.TargetID, ss.StartTime, ss.EndTime)
		return false
	}
	var e error
	if ss.Start, e = time.ParseInLocation("2006-01-02 15:04:05", ss.StartTime, time.Local); e != nil {
		log.Errorf(ctx, "ray: parse start error [%s]%s", e.Error(), ss.StartTime)
		return false
	}
	if ss.End, e = time.ParseInLocation("2006-01-02 15:04:05", ss.EndTime, time.Local); e != nil {
		log.Errorf(ctx, "ray: parse end error [%s]%s", e.Error(), ss.EndTime)
		return false
	}
	if !m.validStrategy(nowTime, ss) {
		return false
	}
	val.SupportStrategy = ss
	return true
}

func (m *MysqlKV) validStrategy(nowTime time.Time, ss *SupportStrategy) bool {
	if ss.Weight < minWeight {
		return false
	}
	if ss.Weight > maxWeight {
		return false
	}
	if ss.Cost < minCost {
		return false
	}
	if ss.Cost > maxCost {
		return false
	}
	if ss.Start.After(nowTime) {
		return false
	}
	if ss.End.Before(nowTime) {
		return false
	}
	return true
}

func (m *MysqlKV) parseFloatCornerBlackContentToken(ctx context.Context, val *PlutusToken) bool {
	var contentTokens map[string][]int64
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), &contentTokens); e != nil {
		log.Errorf(ctx, "ray: parse corner black [%s]%s", e.Error(), val.Token)
		return false
	}
	val.FloatCornerBlackContentID = contentTokens
	return true
}

func (m *MysqlKV) parseFloatCornerTopic(ctx context.Context, val *PlutusToken) bool {
	var topics []int64
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), &topics); e != nil {
		log.Errorf(ctx, "ray: parse corner topic [%s]%s", e.Error(), val.Token)
		return false
	}
	val.FloatCornerTopicIDs = topics
	return true
}

func (m *MysqlKV) parseUserQuickPredictor(ctx context.Context, val *PlutusToken) []*QuickPredictor {
	var qp []*QuickPredictor
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), &qp); e != nil {
		log.Errorf(ctx, "ray: parse quick predictor[%d][%s]%s", val.TargetID, val.Expand, e.Error())
		return nil
	}
	return qp
}

func (m *MysqlKV) parseUserDeliver2(ctx context.Context, val *PlutusToken) *UserDeliverConf {
	udc := &UserDeliverConf{}
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), udc); e != nil {
		log.Errorf(ctx, "ray: parse user deliver[%d][%s]%s", val.TargetID, val.Expand, e.Error())
		return nil
	}
	udc.ID = val.TargetID
	if udc.Permillage == 0 {
		udc.Permillage = 1
	}
	udc.ConvPrice *= 100
	udc.TargetCPM *= 100
	udc.MaxCostThreshold *= 100
	if udc.MaxCostThreshold == 0 {
		udc.MaxCostThreshold = 3000
	}
	udc.MaxPreCost *= 100
	return udc
}

func (m *MysqlKV) parseViewAsClick(ctx context.Context, val *PlutusToken) *ViewAsClick {
	vac := &ViewAsClick{}
	if strings.HasPrefix(val.Expand, "{") {
		if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), vac); e != nil {
			log.Errorf(ctx, "ray: parse view_as_click [%d][%s]%s", val.TargetID, val.Expand, e.Error())
			return nil
		}
	} else {
		vac.Percent = cast.ToInt64(val.Expand)
	}
	return vac
}

func (m *MysqlKV) parseUserQuickAutoPriceExplorers(ctx context.Context, val *PlutusToken) map[string]*QuickAutoPriceExplorerConf {
	var qps map[string]*QuickAutoPriceExplorerConf
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), &qps); e != nil {
		log.Errorf(ctx, "ray: parse quick auto price explorers[%d][%s]%s", val.TargetID, val.Expand, e.Error())
		return nil
	}
	return qps
}

func (m *MysqlKV) parseChannelTest(ctx context.Context, val *PlutusToken) *ChannelTestConfig {
	ct := &ChannelTestConfig{}
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), ct); e != nil {
		log.Errorf(ctx, "ray: parse channel test [%d][%s]%s", val.TargetID, val.Expand, e.Error())
		return nil
	}
	ct.ID = val.TargetID
	return ct
}

func (m *MysqlKV) parseSupport2(ctx context.Context, nowTime time.Time, val *PlutusToken) *Support {
	st := &Support{}
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), st); e != nil {
		log.Errorf(ctx, "ray: parse support [%d][%s]%s", val.TargetID, val.Expand, e.Error())
		return nil
	}
	if st.StartTime == "" || st.EndTime == "" {
		log.Errorf(ctx, "ray: parse support2 [%d] start=[%s] end=[%s]", val.TargetID, st.StartTime, st.EndTime)
		return nil
	}

	var e error
	if st.Start, e = time.ParseInLocation("2006-01-02 15:04:05", st.StartTime, time.Local); e != nil {
		log.Errorf(ctx, "ray: parse support start error [%s]%s", e.Error(), st.StartTime)
		return nil
	}
	if st.End, e = time.ParseInLocation("2006-01-02 15:04:05", st.EndTime, time.Local); e != nil {
		log.Errorf(ctx, "ray: parse support end error [%s]%s", e.Error(), st.EndTime)
		return nil
	}

	if st.End.Sub(st.Start) > maxSupportDuration {
		st.End = st.Start.Add(maxSupportDuration)
	}

	if !m.checkSupport(nowTime, st) {
		return nil
	}

	return st
}

func (m *MysqlKV) checkSupport(nowTime time.Time, ss *Support) bool {
	if ss.ECPM < minWeight {
		return false
	}
	if ss.ECPM > maxWeight {
		return false
	}
	if ss.Cost < minCost {
		return false
	}
	if ss.Cost > maxCost {
		return false
	}
	if ss.Start.After(nowTime) {
		return false
	}
	if ss.End.Before(nowTime) {
		return false
	}
	return true
}

func (m *MysqlKV) parseNo5311Freq(ctx context.Context, nowTime time.Time, val *PlutusToken) *No5311Freq {
	nf := &No5311Freq{}
	if e := json.Unmarshal(byteconv.StringToBytes(val.Expand), nf); e != nil {
		log.Errorf(ctx, "ray: parse no 5311 freq [%d][%s]%s", val.TargetID, val.Expand, e.Error())
		return nil
	}

	if nf.StartTime == "" || nf.EndTime == "" {
		log.Errorf(ctx, "ray: parse no 5311 freq start=[%s] end=[%s]", nf.StartTime, nf.EndTime)
		return nil
	}

	var e error
	if nf.Start, e = time.ParseInLocation("2006-01-02 15:04:05", nf.StartTime, time.Local); e != nil {
		log.Errorf(ctx, "ray: parse no 5311 freq start error [%s]%s", e.Error(), nf.StartTime)
		return nil
	}
	if nf.End, e = time.ParseInLocation("2006-01-02 15:04:05", nf.EndTime, time.Local); e != nil {
		log.Errorf(ctx, "ray: parse no 5311 freq end error [%s]%s", e.Error(), nf.EndTime)
		return nil
	}

	if nf.End.Sub(nf.Start) > maxNo5311Duration {
		nf.End = nf.Start.Add(maxNo5311Duration)
	}

	if nf.Start.After(nowTime) {
		return nil
	}
	if nf.End.Before(nowTime) {
		return nil
	}

	return nf
}
