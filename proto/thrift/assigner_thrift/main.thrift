// assigner_thrift
include "adzone.thrift"
include "sdkinfo.thrift"
include "ssp.thrift"
include "caid.thrift"
include "ad_slot_check.thrift"

namespace py assigner_thrift
namespace go assigner_thrift
namespace cpp assigner_thrift
namespace java com.zhihu.assigner_thrift

const string __VERSION__ = "0.2.72"
const string FEED_FOLLOW ="app_feed_follow"
const string FEED_RECOMMED ="app_feed_recommend"
const string Hot_List = "app_hot_list"
const string Hot_List_Search = "app_hot_list_search"

// Request start

enum NetWork {
    DEFAULT = 0,
    WIFI    = 1,
    G2      = 2,
    G3      = 3,
    G4      = 4,
    G5      = 5,
    WWAN    = 9,
}

enum Gender {
    FEMALE = 0;
    MALE   = 1;
    UNKNOW = 2;
}

enum PromotionContentType {
    ANSWER = 1,     //回答
    POST = 2,       //文章
    QUESTION = 3,   // 提问
    ZVIDEO = 4,     // 视频实体
}


// 广告来源party id
enum PartyID {
    UNKOWN  = 0,
    BRAND   = -1, // 品牌
    EFFECT  = -2,  // 效果
    ZPLUS   = -3, // 知+
    THIRD   = -4, // 三方
}

enum SearchRecallType {
    HOT = 0,
    EMBEDDING = 1,
    TERM = 2,
    FESTIVAL = 17,  // 节日大促
    NATURAL = 25, // 搜索自然召回
}

enum Source {
    TopStory = 1,   // 首页
    ANSWER = 2,     // 回答
    Ad = 3,         // 广告
    SEARCH = 4,     // 搜索
    ZREC = 5,       // 算法
    ZOCA = 6,       // 知盟
    Question = 7,   // 提问
    BRAND = 8,      // 知荐
    Billboard = 9,  // 热榜
    BillboardHot = 10,  // 热榜-上升热点.
    BillboardEveryoneSeeing = 11,  // 热榜-带逛榜.
    AdQuestion = 12,  // 问题页效果知+混竞30号位
    TopStoryPC = 13, //  pc端广告位
    TopStoryM = 14,  //  m端广告位
}

enum Zone {
    TS6 = 1,                // 首页第六位
    ANSWER2 = 2,            // ANSWER 第二位
    TS4 = 3,                // 首页第4位 8号广告位
    ANSWERBOTTOM = 4,       // 回答页底部广告位
    SEARCH = 5,             // 搜索
    RELATEDRECOMMEND = 6,   // 相关推荐
    QUESTION = 7,           // 问题页列表
    ARTICLE = 8,            // 文章页
    ZOCA = 9,               // 知盟
    BRAND = 10,             // 知荐
    Video = 11,             // 视频联播页
    BILLBOARD3 = 12,        // 热榜3号槽位
    BILLBOARD8 = 13,        // 热榜8号槽位
    BILLBOARD20 = 14,       // 热榜15号槽位
    BILLBOARD25 = 15,       // 热榜20号槽位
    SEARCHFIXED = 16,       // 搜索固定位
    BILLBOARDHOT = 17,      // 热榜-上升热点.
    BILLBOARDEVERYONESEEING = 18,  // 热榜-带逛榜.
    ADQUESTION = 19,        // 问题页效果知+混竞30号位
    TSPC = 20,              // pc端广告位
    TSM = 21,               // m端广告位
}

enum Platform {
    Unknown     = 0,
    iPhone      = 1,
    AndroidPhone= 2,
    DesktopMac  = 3,
    DesktopWin  = 4,
    iPad        = 5,
    AndroidPad  = 6,
    DesktopWeb  = 7,
    TabletWeb   = 8,
    MobileWeb   = 9,
    WechatApp   = 10,
    BaiduApp    = 11,
    HarmonyApp  = 12,
}

enum MediaType {
    ImageText   = 0,
    Video       = 1,
}

struct LoadedQueueInfo {
    1: required i64 content_id,
    2: required PromotionContentType content_type,
    3: optional double search_score,        // 搜索精排分
    4: optional string dynamic_title_id,    // 动态标题 ID
    5: optional i64 dynamic_id              // 首页动态 ID
}

struct Request {
    1: required adzone.AdZoneID ad_zone_id,   // 广告位ID
    2: optional i64          user_id,        // 用户ID
    3: optional string       user_track_id,  // 用户track_id（ad-activites，cookie:q_c1）
    4: required string       user_ip,        // 客户端ip地址
    5: optional NetWork      network,        // 网络类型
    6: required string       user_agent,     // 浏览器UA
    7: optional string       referer,        // referer url
    8: optional string       resolution,     // 客户端屏幕尺寸
    9: optional string       size,           // 全屏宽高
    10: optional string      scroll,         // 刷新动作("up","down")
    11: optional string      version,        // 客户端版本
    12: optional i64         question_id,    // 话题id
    13: optional i64         answer_id,      // 答案id
    14: optional string      question_token, // 问题URL，banner，用于获取topic id
    15: optional string      topic_token,    // 话题URL，banner，用于获取topic id
    16: optional string      roundtable_token, // 圆桌URL，banner，URL提取相应字段
    17: optional string      suger,            // 客户端标识符
    18: optional string      app_za,           // 客户端设备相关信息
    19: optional string      location,         // 广告位位置
    20: optional bool        prefetch=false,   // 是否预加载(用于开屏、下拉刷新)
    21: optional string      start_type,       // 冷启动、热启动（下拉刷新）
    22: optional list<i64>   ad_ids,           // 广告id
    23: optional bool        log_request,      // 是否记录请求日志(开屏预加载不记录请求日志)
    24: optional bool        is_debug=false,   // 是否输出debug日志
    25: optional string      ad_preview,       // 预览
    26: optional map<string,string> info,      // 其他非定向信息(保留字段)
    27: optional list<string> search_words,    // 搜索词列表
    28: optional string       extension,       // 扩展字段json结构如 {"ab_strategy”:"A/B1/B2" }
    29: optional bool         is_new_user,         // false:非新用户 true:新用户
    30: optional i64          article_id,      // 文章id
    31: optional string       query,           // 搜索query
    32: optional bool         is_async,        // 是否为异步请求
    33: optional i64          topic_id,        // 话题id

    34: optional i64          launch_cost_type, // 开屏广告请求类型
    35: optional i64          launch_schedule_id, // 开屏订单id
    36: optional string       session_id,       // 客户端请求id

    37: optional i64          content_len      //内容长度
    38: optional i64          video_num        //视频数目
    39: optional string       subject_id,      // 专题id
    40: optional string       member_hash_id,  // 用户hash_ID
    41: optional string       non_full_size,   // 非全屏宽高
    42: optional list<i64>    ad_slot_positions,   // 广告槽位位置
    43: optional i64          turn_id,             // 轮播序号，建议随机一个i64任意数
    44: optional string       flow_type,           // 流量标识（特殊流量、外部流量）
    45: optional i64          brush_num,           // 刷数值，客户端记录
    46: optional i64          sku_id,              // 短剧ID
    47: optional i64          zvideo_id,           // 视频ID

    48: optional list<double> query_bert_d64,   // query bert d64 (搜索)
    49: optional list<double> query_bert_d128,  // query bert d128 (搜索)
    50: optional i64          channel_id,       // 流量渠道 id（知盟、第三方下载流量）
    51: optional string       zm_session_id,    // 知盟 session_id
    52: optional string       is_recommend,     // 开屏进入是否停留在推荐页，'1' 表示结束开屏后停留在推荐页
    53: optional list<i64>    media_type,       // 知盟媒体类型
    54: optional i64          zhihu_deal_id,    // 供应商用
    55: optional Gender       gender,           // 性别
    56: optional i64          age,              // 年龄，与商业 dmp 保持一致
    57: optional i64          city_code,        // 城市编码

    58: optional list<i64> question_topic_ids, // 问题topic ids
    59: optional string next_content_title,  // next 短容器当前内容的 title（文章 title 或问题 title）

    60: optional i64                      start_index,       // 用户第 n 刷（搜索位标识的是起始位）
    61: optional string                   query_term,        // 搜索term召回json字符串
    62: optional string                   main_query_term,   // 搜索term主召回，修复召回池子
    63: optional string                   query_profile,     // 搜索：query profile，用于 term 召回请求 se-recall   里面有领域信息.
    64: optional map<string,string>       slot_position,     // 槽位信息
    65: optional string                   search_hash_id,    // 搜索侧ID
    66: optional i64                      answer_token,      // 回答token

    67: optional Source source,                      // 来源，首页使用
    68: optional Zone zone,                          // 区域
    69: optional list<LoadedQueueInfo> loaded_queue, // 首页已加载队列
    70: optional binary user_profile,                // 用户画像
    71: optional binary feed_user_info               // feed.userInfo
    72: optional binary feed_context_info            // feed.ContextInfo
    73: optional binary black_list                   // 黑名单 feed.blackList
    74: optional string rfdcm_frequency,             // 用户活跃等级
    75: optional binary last_expose_records,         // 历史刷次列表
    76: optional Platform platform,                  // 平台
    77: optional string sdk_scene_code,              // sdk场景ID
    78: optional list<string> app_list,              // 用户已安装应用列表
    79: optional string bundle_id,                   // 包名
    80: optional string media_source_type,           // 媒体流量类型
    81: optional string bundle_version,              // 包版本
    82: optional list<string> app_list_new,          // 用户新安装应用列表
}


struct CampaignSequence {
    1: required i64 start_time,   // 起时间戳
    2: required i64 end_time,     // 结束时间戳
    3: required list<list<string>> sequences, //请求序列
}

struct SetCampaignSequenceParam{
    1: required adzone.AdZoneID ad_zone_id,   // 广告位ID
    2: required list<CampaignSequence> campaign_sequence, //动态时间段请求序列
}
// Request end

// Response start

struct VideoItem {
    1: optional string url,    // 视频url
    2: optional i64 height,    // 高
    3: optional i64 width,     // 宽
}

struct PlayList {
    1: VideoItem hd,    // 高清
    2: VideoItem ld,    // 标清
    3: VideoItem sd,    // 快速
}

struct ThirdVideoInfo {
    1: optional i64 duration,       // 时长
    2: optional i64 height,         // 高
    3: optional i64 width,          // 宽
    4: optional string type,        // video
    5: optional string url,         // 视频缩略图
    6: optional string video_id,    // 视频id
    7: optional PlayList playlist,
}

struct VideoInfo {
    1: optional i64 play_duration,  // 播放时长
    2: optional bool fullscreen,    // 是否全屏
}

struct Resource {
    1: optional string pull_refresh_loading_image,     // 加载时的图片地址
    2: optional list<string> pull_refresh_fall_image,  // 下落时的图片地址
    3: optional string pull_refresh_float_image,       // 悬浮时的图片地址
    4: optional string pull_refresh_text,              // 未使用
    5: optional string pull_refresh_harder_text,       // 未使用
}

struct Prefetch {
    1: required i64 start_time,             // 广告有效期的开始时间
    2: required i64 end_time,               // 广告有效期的结束时间
    3: required i64 max_impression_times,   // 每天最大展示量
    4: required i64 view_interval,          // 开屏广告展示间隔
    5: optional i64 expire_time,            // 预加载记录有效期
}

struct ClickInfo {
    1: required i64 type,            // 点击跳转类型
    2: optional i64 id,              // 跳转id
    3: optional string land,         // 跳转落地页, 名字不合适,废弃
    4: optional list<string> links,  // 跳转监控链接, 名字不合适,废弃
    5: optional string landing_url,  // 跳转落地页
    6: optional list<string> click_tracks // 跳转监控链接
}

struct Brand {
    1: required i64 id;                // 品牌id
    2: required string name;           // 品牌名称
    3: required string logo;           // 品牌Logo URL
    4: optional ClickInfo click_info;  // 点击跳转信息
}

struct Element {
    1: required string value,         // 内容
    2: optional ClickInfo click_info, // 多元素点击跳转
}

struct ImageAsset {
    1: required string url,          // 图片链接
    2: optional string description,  // 图片描述
}

struct ImageRatio {
    1: required i64 width,   // 宽度比例
    2: required i64 height, // 高度比例
}

struct ProtoInfo {
    1: required string content_type,  // 原生内容类型
    2: optional i64    target_id,     // 原生内容id
    3: optional string target_token,  // 原生内容token
}

struct Recommend {
    1: required string title, // 标题
    2: required string image, // 图片
    3: required string url, // 跳转链接
}

struct Sponsor {
    1: required string logo, // logo
    2: required string brand, // 赞助商名称
    3: required string des, // 赞助文案
    4: required string url_token, // 机构号
}

struct Activity {
    1: required string logo, // 活动logo
    2: required string title, // 活动标题
}

struct ShowNum {
    1: optional i64 view_num,    // 浏览数
    2: optional i64 follow_num,  // 关注数
    3: optional i64 voteup_num,  // 赞同数
    4: optional i64 comment_num, // 评论数
    5: optional i64 answer_num,  // 回答数
}


struct AppInfo {
    1: optional string desc
    2: optional string down_num
    3: optional double score
    4: optional string voter_num
}

struct Window{
    1: required string url, // 图片链接
    2: optional string name //商品名称
    3: optional string sell_pri //商品价格
    4: optional string ori_pri //商品原价
    5: optional string seller_name //商家名称
    6: optional string seller_site
    7: optional list<string> seller_site_track //商家名称点击监控
    8: optional string seller_deeplink
}

struct Creative {
    1: required string landing_url,       // 素材落地页
    2: optional string image,             // 素材图片url，动态开屏为gif
    3: optional string image_2x,          // 高清图片url（web feed）
    4: optional i64    video_id,          // 视频id
    5: optional string title,
    6: optional string description,
    7: optional string button,           // 点击图标的文字定义（web card)
    8: optional bool    action_button,   // 是否有call_to_action按钮
    9: optional Element footer,          // 品牌信息，左下角
    10: optional Element cta,            // 品牌信息，右下角
    11: optional Brand   brand,          // 广告品牌内容
    12: optional Prefetch prefetch,      // 预加载数据
    13: optional Resource resource,      // 下拉资源
    14: optional ProtoInfo proto_info,   // 原生内容
    15: optional list<ImageAsset> gallery,   // 多图素材
    16: optional ThirdVideoInfo third_video, // 第三方视频信息
    17: optional string app_promotion_url,   // app推广URL
    18: optional string image_bottom,        // 预加载打底图
    19: optional string native_url,          // native落地页
    20: optional string deep_url,            // deeplink url
    21: optional Recommend recommend,        // 品牌专区推荐内容
    22: optional ImageRatio image_ratio_extra, // 素材图片url的比例
    23: optional Sponsor sponsor,              // 赞助商信息
    24: optional Activity activity,             // 活动信息
    25: optional ShowNum  show_num,              // 统计数
    26: optional AppInfo app_info,              //app 信息
    27: optional i64 video_watch_num            //视频播放
    28: optional Window window
    29: optional string third_sdk_info      // 第三方sdk信息
    30: optional map<string,string> canvas, // 网页样式
    31: optional VideoInfo video_info,      // 视频相关信息
    32: optional string package_name,       // 安卓包名
    33: optional string icon,               // 广告icon样式
}

struct Ad {
    1:  required i64    id,       // 广告id
    2:  required string name,     // 广告名称
    3:  required i64    category, // 广告类型
    4:  required string ad_verb,  // 客户端模板
    5:  required list<string>   impression_tracks,  // 广告展示反馈url地址
    6:  required list<string>   click_tracks,       // 广告点击监控地址
    7:  optional string         external_click_url, // 老版本点击监控+落地页
    8:  required list<string>   conversion_tracks,  // 广告转化监控
    9:  required list<string>   view_tracks,        // 广告可见曝光监控
    10: required list<string>   close_tracks,       // 关闭监控
    11: optional string         revert_close_track, // 撤销关闭监控
    12: required string         za_ad_info,         // za回传信息
    13: optional string         za_ad_info_json,    // za回传信息（web）
    14: required list<Creative> creatives,          // 广告素材集合
    15: optional list<string>   video_tracks,       // 视频监控地址
    16: optional string         view_track,         // 单条可见曝光监控（兼容feed）
    17: optional string         close_track,        // 单条关闭监控（兼容banner）
    18: optional string         template,           // 业务系统模板
    19: optional list<string>   effect_tracks,      // 下拉广告打点
    20: optional list<string>   debug_tracks,       // 轮播开屏监控打点
    21: optional bool           display_advertising_tag=true, // 是否展示广告标签
    22: optional bool           land_prefetch=true, // 是否落地页预加载(默认开启)
    23: optional bool           is_new_webview=true,     // 是否使用新的webview
    24: optional bool           native_prefetch=false,   //native预加载
    25: optional string         style                   //  N 样式名称
    26: optional string         experiment_info         // N 实验信息
    27: optional bool           is_webp=false,     // 是否使用webp
    28: optional bool           download_silent,    //静默下载开关
    29: optional bool           is_evergreen=false, //是否为打底广告
    30: optional string         conversion_track_js, //转化追踪js
    31: optional i64            party_id,            //广告来源party id
    32: optional bool           is_speeding,         //是否开启cdn加速
    33: optional map<string,string>  cdn_map,        //cdn资源map
    34: optional map<string,list<string>> extra_conversion_tracks, //第三方转化监控地址
}


struct ContentInfo {
    1: optional i64 content_id_zhi // 知荐圆桌/专题中实际下发的 content_id
    2: optional string content_type_zhi // 知荐圆桌/专题中实际下发的 content_type
    3: optional binary zfeature_content_info // zfeatureContentInfo,来源特征平台获取(proto marshal)
    4: optional i64 author_id // 作者 ID
    5: optional i64 parent_id// 如果content_id_zhi是回答类型，父ID为提问ID
    6: optional string title // 内容标题
    7: optional string content_embedding // 暂时不赋值（预留）
}

struct DynamicTitleInfo {
    1: optional string title_id                 // 当前内容的动态标题id
    2: optional string title                    // 当前内容的动态标题描述
    3: optional string content_id               // 该动态标题所属内容的内容id
    4: optional string content_type             // 该动态标题所属内容的内容类型
    5: optional string dynamic_desc             // 当前内容的动态摘要
    6: optional i64 dynamic_id                  // 首页动态ID
    7: optional list<double> bert_embedding     // 搜索动态标题的 embedding 特征
    8: optional binary segment_result           // 搜索动态标题的分词结果
    9: optional i32 title_source                // 动态标题类型:(0:原标题，1:alg标题，2:chatgpt暗投标题，3:chatgpt明投标题，4: 用户自填写)
}

struct SearchCard {
    1: optional i64 content_id // 「搜索速荐」 content_id
    2: optional string content_type // 「搜索速荐」 content_type
}

struct Ext {
    1: optional string content_type, // 内容类型
    2: optional i64 content_id,      // 内容id
    3: optional i64 priority         // 优先级; 品牌[60,100]; 效果[30,60); 联盟[1,30)
    4: optional i64 ecpm,            // ecpm价格
    5: optional i64 type,            // 1 广告 2 非广告
    6: optional i64 uid,             // 商业内容相似度ID
    7: optional i64 question_id,     // 知荐回答类内容的问题ID
    8: optional string extra,        // 好物数据回传相关字段，json转字符串(废)
    9: optional ContentInfo content_info, // 知荐圆桌专题扩展内容信息
    10: optional list<SearchCard> cards,     // 「搜索速荐」内容
    11: optional string root_word,           // 「搜索速荐」词根
    12: optional string attached,            //「搜索速荐」打点信息json
    13: optional string deliver_x_tracks,    // 广告真实下发曝光监控 已废弃
    14: optional i64    auction_type,        // 竞价方式 0: 不混合竞价, 1: 混合竞价
    15: optional list<i32> ad_positions,     // 多广告位置 例：[1,5]
    16: optional string position_index,      // ad_positions对应adjson的映射结构 json序列化
    17: optional string new_extra,           // 知+数据回传相关字段，json转字符串
    18: optional PartyID party_id,           // 广告来源party id
    19: optional i64    creative_id,         // 广告订单ID
    20: optional string endpoint_track,      // 过滤，排名打点链接
    21: optional double commercial_ecpm,      // 商业ecpm
    22: optional bool   is_preview,           // 是否为预览

    23: optional string ct_id,                              // ct:id 知+ 种树内容透传字段
    24: optional double history_ctr,                        // 当前内容的 ctr
    25: optional DynamicTitleInfo dynamic_title_info,       // 动态标题信息
    26: optional bool is_video_answer,                      // 是否是视频回答 true: 是; false: 否
    27: optional double relation_score,                     // 相关性分数
    28: optional bool is_plant_tree,                        // 是否种树卡片 true: 是;  false: 不是
    29: optional string biz_encoded_params,                 // 商业透传字段.
    30: optional map<string, double> relation_task_score,   // 相关性分数 task_score.
    31: optional i64 bid_price,                             // 出价
    32: optional SearchRecallType recall_type,              // 召回方式
    33: optional bool is_consumption,                       // 是否大消费 true: 是;  false: 不是 搜索专用
    34: optional i64 ad_id,                                 // 广告ID
    35: optional bool is_continuous_item,                   // next 短容器，是否联投内容.
    36: optional i32 image_style                            // 图片样式 1:文字链 (无图) 4:单图 (小图)
    37: optional double fact_ctr                            // 真实 CTR
    38: optional double fact_cvr                            // 真实 CVR
    39: optional double fact_bid_price                      // 真实 bid
    40: optional string preset_word                         // 首刷预置词
    41: optional string content_token,                      // 内容 token, 例如：499709829.
    42: optional list<string> recall_type_name              // 召回名称
    43: optional MediaType  media_type                      // 媒体类型
    44: optional binary  content_profile                    // 内容标签
    45: optional i64 thumbnail_video_id                     // 视频回答的视频 id
    46: optional i64 author_id                              // 作者 id
    47: optional binary author_profile                      // 作者特征信息(proto)
    48: optional list<i32> topic_ids                        // 内容携带的话题信息
    49: optional string sim_cluster_id                      // 高度雷同内容 clusterId
    50: optional string parent_plain_content_id             // 父文稿 id
    51: optional i32  image_size                            // 图片数量
    52: optional double  ctr                                // 精排ctr
    53: optional double  cvr                                // 精排cvr
    54: optional double  deep_cvr                           // 精排 深度转化cvr
    55: optional double  bid_weight                         // 精排 权重
    56: optional binary  meta_content_info                  // meta 的内容特征，从特征平台获取(proto)
    57: optional list<string> deliver_tracks,               // 广告真实下发监控
    58: optional double  parent_sim_score                   // 父级相关性分数
    59: optional double  item_sim_score                     // 内容相关性分数
}

// 新广告结构体
struct Ad2 {
    1: required string json, // 广告数据json串
    2: optional Ext    ext,  // 其他属性
}

struct Response {
    1: required i32    code,         // 状态标识，0：成功，other:失败
    2: optional string msg,          // 错误信息
    3: required list<Ad> ads,        // 具体的创意列表
    4: required string  request_id,  // 请求id
    5: optional string adjson,       // 第一个广告创意
    6: optional i32 ad_position,     // 广告位置
    7: optional list<Ad2> new_ads,   // 新结构，广告创意列表
    8: optional Ext ext,             // 其他属性
}

// Response end

exception INVALID_VALUE {
    1: i64 code;
    2: string msg;
}

// API start

service AssignerService {
    Response GetAds (1: Request request) throws (1: INVALID_VALUE err);
    sdkinfo.SDKResponse SDKPrefetchInfo (1: Request request) throws (1: INVALID_VALUE err);
    ssp.SSPResponse GetSSPAds(1: ssp.SSPRequest request);
    void SetCampaignSequence(1:SetCampaignSequenceParam request) throws(1: INVALID_VALUE error);
    caid.CAIDResponse GetCAID (1: caid.CAIDRequest request) throws (1: INVALID_VALUE err);
    ad_slot_check.CheckAdSlotResponse CheckAdSlot (1: ad_slot_check.CheckAdSlotRequest request) throws (1: INVALID_VALUE err);
}

// API end
