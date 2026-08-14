package datatransfer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

var strMsg = `
	{
    "msg_id": 1055852653864824833,
    "msg_version": 1000081,
    "msg_type": "AD_UPDATE",
    "ad_id": 3419772,
    "campaign_id": 2435593,
    "user_id": 661867,
    "agent_id": 22611,
    "ad_name": "contentMarking_zhiplus_ad_1731503657608",
    "template_name": "card_app_feed",
    "date_begin": "2024-11-13",
    "date_end": "",
    "status": 1,
    "zone_ids": "[9999,10001,10005]",
    "position_ids": "[1]",
    "targeting": "{\"os\":[],\"network\":[],\"gender\":[],\"area\":{},\"interest\":[],\"keyword\":[],\"time\":{\"1\":[8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23],\"2\":[8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23],\"3\":[8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23],\"4\":[8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23],\"5\":[8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23],\"6\":[8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23],\"7\":[8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23]},\"mobileOperator\":{},\"equipmentPrice\":[],\"appCategory\":[],\"orientationCrowd\":[],\"excludeCrowd\":[\"6570268\"],\"industry\":{},\"industry1\":\"\",\"industry2\":\"\",\"industry3\":[],\"crowdPaid\":0,\"appInclusion\":[],\"appExclusion\":[],\"locationArea\":{},\"allArea\":{},\"excludeAppCategory\":[],\"age\":[],\"intelligentTimeStatus\":0}",
    "bid_type": 5,
    "price": 0,
    "search_bid": 0,
    "campaign_daily_budget": 100000,
    "product_id": 114458,
    "product_name": "辉希_zj",
    "product_parent_id": 114367,
    "product_parent_name": "辉希",
    "product_uid": 1723449043277657,
    "product_uuid": 1723449043277657,
    "industry_id": 100010053,
    "user_industry_id": 100010055,
    "strategy": 2,
    "campaign_serving_level": "{\"2024-11-19\":0,\"2024-11-18\":0}",
    "user_serving_level": "{\"2024-11-19\":0,\"2024-11-18\":2}",
    "explore": 0,
    "probability": 100,
    "creative_list": "[{\"asset\":\"{\\\"logo\\\":{\\\"w\\\":250,\\\"h\\\":250,\\\"token\\\":\\\"v2-725659c077fa2d7244993ecf02ff94e6\\\",\\\"format\\\":\\\"png\\\",\\\"path\\\":\\\"https://pic3.zhimg.com/v2-725659c077fa2d7244993ecf02ff94e6_250x250.png\\\",\\\"url\\\":\\\"https://pic3.zhimg.com/v2-725659c077fa2d7244993ecf02ff94e6_250x250.png\\\"},\\\"sponsored\\\":{\\\"value\\\":\\\"辉希_zj\\\"},\\\"title\\\":{\\\"value\\\":\\\"延毕警告！导师放养，论文没思路，如何在7天内快速完成一篇硕士论文？\\\"},\\\"desc\\\":{\\\"value\\\":\\\"请注意这个问题就是： 如何！快速！请注意是快速！写完硕士论文！那就去找个硕士论文辅导呗！我那会儿写硕士论文就是完全不知道怎么动笔，导师也只会催催催，每天晚上问我什么时候能完成硕士论文，但是基本也...\\\"}}\",\"landing_url\":\"https://zhuanlan.zhihu.com/p/6696732760\",\"imptrackers\":\"[]\",\"clicktrackers\":\"[]\",\"validtrackers\":\"[]\",\"uid\":1048608,\"content_attach_uid\":100007,\"entity_id\":250361764,\"creative_id\":3349010,\"new_asset\":\"{\\\"id\\\":3349010,\\\"brand_name\\\":\\\"辉希_zj\\\",\\\"brand_logo\\\":\\\"https://pic3.zhimg.com/v2-725659c077fa2d7244993ecf02ff94e6_250x250.png\\\",\\\"title\\\":\\\"延毕警告！导师放养，论文没思路，如何在7天内快速完成一篇硕士论文？\\\",\\\"desc\\\":\\\"请注意这个问题就是： 如何！快速！请注意是快速！写完硕士论文！那就去找个硕士论文辅导呗！我那会儿写硕士论文就是完全不知道怎么动笔，导师也只会催催催，每天晚上问我什么时候能完成硕士论文，但是基本也...\\\",\\\"img_size\\\":0,\\\"landing_url\\\":\\\"https://zhuanlan.zhihu.com/p/6696732760\\\",\\\"zm_landing_url\\\":\\\"https://zhuanlan.zhihu.com/p/6696732760\\\",\\\"cta\\\":\\\"\\\",\\\"img_full_screen\\\":false}\",\"author_full_name\":\"小熊爱喝拿铁\",\"author_avatar_path\":\"https://pic4.zhimg.com/v2-5109dd02126b76b02a8b550d81d41dfc.jpeg\",\"content_group_id\":0,\"content_plugin_relation\":\"[\\\"2-1\\\"]\",\"activity_info\":\"\",\"zm_status\":5,\"parent_id\":0,\"creative_type\":0,\"boot_state\":0,\"content_plugin_domain_relation\":\"qq.com\",\"open_dynamic_title\":1,\"dynamic_titles\":\"[{\\\"title_id\\\":1840140393657794560,\\\"title\\\":\\\"本科生写论文写不出来，恐怕要延毕了，怎么办啊，现在每日焦虑不安？\\\",\\\"desc\\\":\\\"第一点选题硕士论文是为了回答一个问题，所以只要有了问题你就有了题目。如果你想到的问题已经有人写过怎么办情况1:知网上只有一两篇相似选题的论文这个时候!不要方!写\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393653604352,\\\"title\\\":\\\"研究生硕士论文还没写完，就铁定延毕了？大家有好办法能逆天改命吗？救一下！\\\",\\\"desc\\\":\\\"辅导老师不仅帮我确定了研究主题和方向，还从头到尾帮我整理了论文的结构框架，明确了研究方法，甚至连我论文需要的数据和参考文献都帮我找好了，实在是太全面了！分享一个\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393628430336,\\\"title\\\":\\\"都3月份中旬了，硕士论文还没搞完，我会延毕吗？我该如何高效写完论文自救？！！\\\",\\\"desc\\\":\\\"辅导老师很快就明白了我的情况，在了解了我的专业和研究方向之后，立刻为我匹配了一位985博士背景的辅导老师。正是在这位老师的细心指导下，我才顺利通过了盲审，拿到了\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393603289088,\\\"title\\\":\\\"硕士论文陷入瓶颈，导师说我很有可能延毕，我该如何自救？有什么写论文的捷径推荐？\\\",\\\"desc\\\":\\\"然而，朋友跟我提过，这个论文辅导已经做了十几年了，师资非常强大，口碑也特别好，他也是通过别人推荐才找到这家的，并且在这里的帮助下顺利毕业，这才建议我试试。那时候\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393578110979,\\\"title\\\":\\\"救命！不想延毕啊！硕士论文没思路、写不出来怎么办？\\\",\\\"desc\\\":\\\"交给导师一看，他不但没找出任何问题，反而对我写的论文大加赞赏，还说要拿去给其他同学做示范呢~说实话，起初我也对论文辅导持怀疑态度，毕竟连学校的老师都让人不太满意\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393565523968,\\\"title\\\":\\\"心态炸了！硕士论文卡壳憋不出来，我不想延毕，我该如何自救？！\\\",\\\"desc\\\":\\\"我读研期间，导师手下的学生一大堆，他更偏爱那些成绩突出或者讨他喜欢的学生，对我这种普普通通的就三言两语打发了。没办法，只好求助于学长，通过他推荐，我找到了一个外\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393552953344,\\\"title\\\":\\\"不能拖了，再拖就延毕了！硕士论文到底怎么写才能高效得飞起！？江湖救急！\\\",\\\"desc\\\":\\\"如果你现在也在论文的困境中挣扎，不清楚该怎么下手，那真的别错过这位老师。他会让你对论文有全新的看法，帮你高效且优质地完成硕士论文~下面是当初那位论文辅导老师的联\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393523580928,\\\"title\\\":\\\"凌晨四点写硕士论文，一个字也写不出来，我是不是要延毕了？\\\",\\\"desc\\\":\\\"而且我从来不觉得快速就一定意味着质量差，就看你找没找对人，看你自己水平怎么样，但是最好是稳扎稳打，预留充足的时间去准备！说到底，写硕士论文并不是什么难事，关键是\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393498435585,\\\"title\\\":\\\"硕士论文没思路，再拖就要延毕了，找论文辅导靠谱吗？\\\",\\\"desc\\\":\\\"如果觉得辅导就不对，不认同，那为啥要点进来？来找优越感吗？来劝返交稿日期一天天临近，我就果断听朋友的建议，找了家硕士论文辅导。结果啊，只用了7天，整篇硕士论文就\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393456484353,\\\"title\\\":\\\"延毕警告！导师放养，论文没思路，如何在7天内快速完成一篇硕士论文？\\\",\\\"desc\\\":\\\"请注意这个问题就是：如何！快速！请注意是快速！写完硕士论文！那就去找个硕士论文辅导呗！我那会儿写硕士论文就是完全不知道怎么动笔，导师也只会催催催，每天晚上问我什\\\",\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":250361764,\\\"title\\\":\\\"延毕警告！导师放养，论文没思路，如何在7天内快速完成一篇硕士论文？\\\",\\\"desc\\\":\\\"请注意这个问题就是： 如何！快速！请注意是快速！写完硕士论文！那就去找个硕士论文辅导呗！我那会儿写硕士论文就是完全不知道怎么动笔，导师也只会催催催，每天晚上问我什么时候能完成硕士论文，但是基本也是放养！ 如果觉得辅导就不对，不认同，那为啥要点进来？来找优越感吗？来劝返 交稿日期一天天临近，我就果断听朋友的建议，找了家硕士论文辅导。 结果啊，只用了7天，整篇硕士论文就被搞定了！ [图片] 而且我从来不觉得快速就一…\\\",\\\"is_dynamic\\\":0,\\\"title_source\\\":0}]\",\"open_search_dynamic_title\":1,\"search_dynamic_titles\":\"[{\\\"title_id\\\":1840140393657794560,\\\"title\\\":\\\"本科生写论文写不出来，恐怕要延毕了，怎么办啊，现在每日焦虑不安？\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393653604352,\\\"title\\\":\\\"研究生硕士论文还没写完，就铁定延毕了？大家有好办法能逆天改命吗？救一下！\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393628430336,\\\"title\\\":\\\"都3月份中旬了，硕士论文还没搞完，我会延毕吗？我该如何高效写完论文自救？！！\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393603289088,\\\"title\\\":\\\"硕士论文陷入瓶颈，导师说我很有可能延毕，我该如何自救？有什么写论文的捷径推荐？\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393578110979,\\\"title\\\":\\\"救命！不想延毕啊！硕士论文没思路、写不出来怎么办？\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393565523968,\\\"title\\\":\\\"心态炸了！硕士论文卡壳憋不出来，我不想延毕，我该如何自救？！\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393552953344,\\\"title\\\":\\\"不能拖了，再拖就延毕了！硕士论文到底怎么写才能高效得飞起！？江湖救急！\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393523580928,\\\"title\\\":\\\"凌晨四点写硕士论文，一个字也写不出来，我是不是要延毕了？\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393498435585,\\\"title\\\":\\\"硕士论文没思路，再拖就要延毕了，找论文辅导靠谱吗？\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":1840140393456484353,\\\"title\\\":\\\"延毕警告！导师放养，论文没思路，如何在7天内快速完成一篇硕士论文？\\\",\\\"content_id\\\":0,\\\"content_type\\\":0,\\\"is_dynamic\\\":1,\\\"title_source\\\":1},{\\\"title_id\\\":250361764,\\\"title\\\":\\\"延毕警告！导师放养，论文没思路，如何在7天内快速完成一篇硕士论文？\\\",\\\"content_id\\\":250361764,\\\"content_type\\\":2,\\\"is_dynamic\\\":0,\\\"title_source\\\":0}]\",\"is_video_answer\":false,\"placement\":1,\"plugin_has_callback\":1,\"search_keywords\":\"[]\",\"search_mask_keywords\":\"[]\",\"is_goods\":0,\"virtual_business_type\":0,\"boot_info\":\"{\\\"boot_state\\\":1,\\\"boot_id\\\":123456,\\\"boot_budget\\\":0,\\\"boot_time\\\":0,\\\"boot_start_time\\\":0}\",\"check_budget\":0}]",
    "target_type": "content",
    "template_id": 6,
    "parent_id": 0,
    "msg_time": 1731901357961,
    "silence_download": 0,
    "office_only": 0,
    "apk_name": "",
    "bundle_id": "",
    "ocpc_status": 1,
    "conversion_price": 16779,
    "new_template_id": 11,
    "new_template_name": "big_image_plutus",
    "ocpx_goal": 15,
    "ocpx_second_start": 1731504064,
    "deep_conversion_goal": 0,
    "deep_conversion_type": 0,
    "deep_conversion_status": 0,
    "deep_conversion_price": 0,
    "ad_update_time": 1731504064,
    "put_speed": 0,
    "uniform_serving_level": 0,
    "user_daily_budget": 140000,
    "user_support_stage": -1,
    "user_support_start_date": 0,
    "search_word": "[]",
    "bid_coefficient": "",
    "is_smart_targeting": 0,
    "experiment_count": 0,
    "zone_bid_factor": "[{\"valid\":1,\"zoneId\":9999,\"factor\":100},{\"valid\":1,\"zoneId\":10001,\"factor\":100},{\"valid\":0,\"zoneId\":10005,\"factor\":100}]",
    "intelligent_conv_level": -1,
    "biz_type": 1,
    "content_target": 0,
    "zm_serving_level": "{\"2024-11-19\":76,\"2024-11-18\":76}",
    "dpa_info": "",
    "traffic_source": 1,
    "media_type": "",
    "search_bid_type": 5,
    "search_ocpx_goal": 15,
    "search_ocpc_status": 1,
    "search_conversion_price": 16779,
    "search_ocpx_second_start": 1731503657,
    "ecpc_status": 2,
    "search_universal_advertising": 0,
    "cust_name": "当阳市辉希信息技术咨询服务部（个体工商户）",
    "cancel_pause_time": "2024-11-15",
    "ecommerce_task_type": "",
    "account_control_total_budget": 0,
    "account_control_check_cost": 0,
    "account_conversion_goal_count": 0,
    "account_control_status": 0,
	"index_status":1
}
`

func TestDataTransfer(t *testing.T) {
	ad, err := StrMsgToAdMsg(context.Background(), []byte(strMsg))
	if err != nil || ad == nil {
		t.Fatal("TestStrMsgToAdMsg err", err)
	}
	cpData, err := DataTransfer(context.Background(), ad, false)
	if err != nil {
		t.Fatal("DataTransfer err", err)
	}
	assert.Equal(t, "post:250361764", cpData.Creative().Content)
	assert.Equal(t, "post", cpData.Creative().ContentType)
	assert.Equal(t, "延毕警告！导师放养，论文没思路，如何在7天内快速完成一篇硕士论文？", cpData.Creative().Title)
	assert.Equal(t, 11, len(cpData.Creative().SearchDynamicTitles))
	assert.Equal(t, 11, len(cpData.Creative().FeedDynamicTitles))
	assert.Equal(t, 0, cpData.Creative().IsBuySearchKeyword)

	assert.Equal(t, "9999,10001,10005", cpData.Promotion().ZoneIDs)
	assert.Equal(t, "1", cpData.Promotion().PositionIDs)
	assert.Equal(t, int64(1731427200), cpData.Promotion().StartTime)
	assert.Equal(t, int64(0), cpData.Promotion().EndTime)
	assert.Equal(t, map[string]int{"2024-11-18": 2, "2024-11-19": 0}, cpData.Promotion().ServingLevels)
	assert.Equal(t, map[string]int{"2024-11-18": 76, "2024-11-19": 76}, cpData.Promotion().ZocaServingLevels)
	assert.Equal(t, 3, len(cpData.Promotion().BidFactors))
	assert.Equal(t, map[int64]struct{}{9999: {}, 10001: {}, 10005: {}}, cpData.Promotion().ZoneIDMap)
	assert.Equal(t, float64(100000), cpData.Promotion().Budget)
	assert.Equal(t, 0, len(cpData.Promotion().MediaTypeMap))
	assert.Equal(t, 0, len(cpData.Promotion().AreaTarget.Area))
	assert.Equal(t, 0, len(cpData.Promotion().AreaTarget.LiveArea))
	assert.Equal(t, 7, len(cpData.Promotion().Targeting.Time))
	assert.Equal(t, 112, len(cpData.Promotion().Targeting.TimeMap))
	assert.Equal(t, 1, len(cpData.Promotion().Targeting.ExcludeCrowd))
	assert.Equal(t, 1, len(cpData.Promotion().Targeting.ExcludeCrowdMap))
	assert.Equal(t, int64(123456), cpData.Promotion().BootID)
	assert.Equal(t, int64(1), cpData.Promotion().BootState)

}
