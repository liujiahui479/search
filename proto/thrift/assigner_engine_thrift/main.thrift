// assigner_engine_thrift
include "ad_v2.thrift"

namespace go assigner_engine_thrift
namespace py assigner_engine_thrift
namespace java com.zhihu.assigner_engine_thrift

const string __VERSION__ = "0.3.102"

// Request start

enum PlatformType {
    DEFAULT = 0,
    IOS     = 1,
    ANDROID = 2,
    MACOSX  = 3,
    WINDOWS = 4,
    HARMONY = 5
}

enum NetWork {
    DEFAULT = 0,
    WIFI    = 1,
    G2      = 2,
    G3      = 3,
    G4      = 4
    G5      = 5
}

enum BusinessUnit {
    Brand = 1,
    Effect = 2,
    Third = 3,
    Content = 4,
}

enum Gender {
    FEMALE  = 0,
    MALE    = 1,
    DEFAULT = 2
}

enum ContentType {
   ARTICLE  = 1,
   ZVIDEO   = 2,
   ANSWER  = 3,
   QUESTION = 4
}

// 用户浏览配置信息
enum PrivacyModel {
    UNSET = 0          // 未设置
    BROWSE_MODEL = 1   // 仅浏览模式
    BASIC_MODEL = 2    // 基础模式
    FULL_MODEL = 3     // 完整模式
}

enum VipType {
    UnKnown    = 0  // 未获取到
    Normal     = 1  // 普通用户
    VIP        = 2  // 盐选会员
    SVIP       = 3  // 超级盐选会员
}

// 用户隐私设置
struct UserPrivacySettings {
    // 隐私模式
    1: optional PrivacyModel privacy_model;
    // 是否已授权个性化推荐
    2: optional bool is_recommendation_authorized;
}

struct Request {
    1: optional i64          ad_zone_id,     // 广告位ID
    2: optional string       user_id,        // 用户ID
    3: optional string       user_track_id,  // 用户track_id
    4: required string       user_ip,        // 客户端ip地址
    5: optional NetWork      network,        // 网络类型，WIFI,2G,3G,4G
    6: required string       user_agent,     // user agent
    7: optional string       referer,        // referer url
    8: optional PlatformType platform_type,  // 客户端平台
    9: optional string       resolution,     // 屏幕尺寸
    10: optional string      size,           // 可用区域大小
    11: optional string      scroll,         // 刷新动作
    12: optional string      version,        // 客户端版本
    13: optional i64         question_id,    // 话题id
    14: optional i64         answer_id,      // 答案id
    15: optional string      question_token, // 问题
    16: optional string      topic_token,    // 话题
    17: optional string      roundtable_token, // 圆桌
    18: optional string      suger,            // 客户端标识符
    19: optional string      app_za,           // 客户端设备相关信息
    20: optional string      location,         // 广告位置，banner规则保持不变，信息流feed，开屏launch，开屏实时launch_real
    21: optional bool        prefetch=false,   // 是否预加载(用于开屏、下拉刷新)
    22: optional string      start_type,       // 冷启动、热启动（下拉刷新）
    23: optional list<i64>   ad_ids,           // 广告id
    24: optional bool        log_request,      // 是否记录请求日志
    25: optional bool        is_debug=false,   // 是否输出debug日志
    26: optional string      ad_preview,       // 预览
    27: optional string      pv_id,            // assigner分配的请求ID
    28: optional map<string,string> info,      // 其他非定向信息(保留字段)
    29: optional i64         brush_num,        // 用户当前是第几刷
    30: optional list<string> search_words,    // 搜索词列表
    31: optional string       extension,       // 扩展字段json结构 {"ab_strategy”:"A/B1/B2" }
    32: optional bool         is_new_user,     // false:非新用户 true:新用户
    33: optional string       query,           // 搜索词
    34: optional i64          topic_id,        // 话题id
    35: optional i64          content_len      //内容长度
    36: optional i64          video_num        //视频数目
    37: optional i64          launch_cost_type, // 开屏广告请求类型
    38: optional i64          launch_schedule_id, // 开屏订单id
    39: optional string       subject_id,       // 专题id
    40: optional i64          article_id,       // 文章id
    41: optional string       member_hash_id,   // 用户hash_ID
    42: optional string       non_full_size,   // 非全屏屏幕尺寸
    43: optional list<i64>    ad_slot_positions, // 广告槽位位置
    44: optional list<string> pv_ids,            // pvids
    45: optional i64          turn_id,          // 轮播序号，建议随机一个i64任意数
    46: optional string       flow_type,        // 流量标识（特殊流量、外部流量）
    47: optional i64          sku_id,           // 短剧ID
    48: optional i64          zvideo_id,        // 视频ID
    49: optional list<double> query_bert_d64,   // query bert d64 (搜索)
    50: optional list<double> query_bert_d128,  // query bert d128 (搜索)
    51: optional UserPrivacySettings user_privacy_settings, // 用户隐私设置信息
    52: optional i64          channel_id,       // 流量渠道 id（知盟、第三方下载流量）
    53: optional string       zm_session_id,    // 知盟 session_id
    54: optional string       is_recommend,     // 开屏进入是否停留在推荐页，'1' 表示结束开屏后停留在推荐页
    55: optional list<i64>    media_type,       // 知盟媒体类型
    56: optional VipType      vip_type,         // 盐选会员标识
    57: optional Gender       gender,           // 性别
    58: optional i64          age,              // 年龄，与商业 dmp 保持一致
    59: optional i64          city_code;        // 城市编码
    60: optional list<i64>    question_topic_ids, // 问题topic ids
    61: optional string next_content_title,      // next 短容器当前内容的 title（文章 title 或问题 title）
    62: optional string query_profile,           // 搜索 query profile
    63: optional binary feed_user_info,          // 用户信息（来源featureInfo 特征平台）
    64: optional list<string> app_list,          // 用户已安装应用列表
    65: optional string bundle_id,                   // 包名
    66: optional string media_source_type,           // 媒体流量类型
    67: optional string bundle_version,              // 包版本
    68: optional binary last_expose_records,         // 历史刷次列表
    69: optional list<string> app_list_new,          // 用户新安装应用列表
}

// Request end

// Response start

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
    1: required i64 id,               // 品牌id
    2: required string name,          // 品牌名称
    3: required string logo,          // 品牌logo图片URL
    4: optional ClickInfo click_info, // 多元素点击跳转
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
    1: optional i64 view_num, // 浏览数
    2: optional i64 follow_num, // 关注数
    3: optional i64 voteup_num, // 赞同数
    4: optional i64 comment_num, // 评论数
    5: optional i64 answer_num, // 回答数
}

struct AppInfo {
    1: optional  string desc,    //app描述
    2: optional  string down_num, //下载数
    3: optional  double score,    // 商店评分
    4: optional  string voter_num, //app 评论数
}

struct Window{
    1: required string url, // 图片链接
    2: optional string name,//商品名称
    3: optional string sell_pri, //商品价格
    4: optional string ori_pri, //商品原价
    5: optional string seller_name, //商家名称
    6: optional string seller_site,
    7: optional list<string> seller_site_track, //商家名称点击监控
    8: optional string seller_deeplink,
}

struct VideoInfo {
    1: optional i64 play_duration,  // 播放时长
    2: optional bool fullscreen,    // 是否全屏
}

struct Creative {
    1: required string landing_url,       // 素材落地页
    2: optional string image,             // 素材图片url，动态开屏为gif
    3: optional string image_2x,          // 高清图片url（web feed）
    4: optional i64    video_id,          // 视频id
    5: optional string title,
    6: optional string description,
    7: optional Element footer,           // 品牌信息，左下角
    8: optional Element cta,              // 品牌信息，右下角
    9: optional Brand   brand,            // 广告品牌内容
    10: optional string button,           // 点击图标的文字定义（web card)
    11: optional Prefetch prefetch,       // 预加载数据
    12: optional Resource resource,       // 下拉资源
    13: optional bool     action_button,  // 是否有call_to_action按钮
    14: optional string   content_type,   // 原生内容类型
    15: optional i64      target_id,      // 原生内容id
    16: optional string   target_token,   // 原生内容token
    17: optional list<ImageAsset> gallery,   // 多图素材
    18: optional string   app_promotion_url, // app推广URL
    19: optional string   image_bottom,      // 开屏广告打底图
    20: optional string   native_url,       // native落地页
    21: optional string   deep_url,        // deep_url
    22: optional Recommend recommend,     // 品牌专区推荐内容
    23: optional Sponsor  sponsor,        // 赞助商信息
    24: optional Activity activity,       // 活动信息
    25: optional ShowNum  show_num,       // 统计数
    26: optional ImageRatio image_ratio_extra, // 素材图片url的比例
    27: optional i64     creative_id, // 素材id
    28: optional AppInfo app_info,
    29: optional i64  video_watch_num,
    30: optional Window window,
    31: optional map<string,string> canvas,          // 网页样式
    32: optional VideoInfo videoInfo,                // 视频信息
    33: optional string package_name,                // 安卓包名
    34: optional string icon,                        // 广告icon样式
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
    16: optional string         template,           // 业务系统模板
    17: optional list<string>   effect_tracks,      // 下拉广告打点
    18: optional list<string>   debug_tracks,       // 轮播开屏监控打点
    19: optional bool           display_advertising_tag=true, // 是否展示广告标签
    20: optional bool           land_prefetch=false, // 是否落地页预加载
    21: optional string         style,              //N 样式名称
    22: optional string         experiment_info,    //N 实验信息
    23: optional string         deliver_id,         //橱窗广告的下发id
    24: optional bool           download_silent,     //静默下载开关
    25: optional i64            bid_price,           //广告出价
    26: optional list<string>   conversion_track_js, //转化追踪js
    27: optional bool           is_speeding,         //是否开启cdn加速
    28: optional map<string,string>  cdn_map,        //cdn资源map
    29: optional i64            elevate_priority,    // 优先级 0 正常 -1 打底; 仅效果与品牌适用
    30: optional bool           is_new_webview=true, // 是否使用新的webview
    31: optional i64            auction_type,        //竞价方式 0: 不混合竞价, 1: 混合竞价
    32: optional i64            query_type,          // 1:搜客
    33: optional i64            agent_id,            // 代理ID
}

struct Style {
    1: required string default_value  // 默认值 bsi_f
    2: optional string recommend  // 推荐页 bsi_r
    3: optional string follow     // 关注页 bsi_f
    4: optional string question   // 提问页
    5: optional string answer     // 回答页
    6: optional string article    // 文章页
}

struct Third {
    1: required i64 platform_id,                                        // 第三方平台id
    2: required i64 template_id,                                        // 第三方平台模板id
    3: required i64 ad_id,                                              // 品牌引擎中的广告id
    4: required i64 campaign_id,                                        // 品牌引擎中的广告计划id
    5: required i64 category,                                           // 品牌引擎广告类型
    6: optional i64 ad_user_id,                                         // 广告主id
    7: optional i64 start_time,                                         // 广告有效期开始时间
    8: optional i64 end_time,                                           // 投放结束日期
    9: optional double traffic_return_ratio,                            //约定的返量比例
    10: optional string deal_id,                                        // 第三方的 deal id
    11: optional string template_name,                                  // 约定deal对应的模板
    12: optional string style,                                          // 约定deal对应的样式
    13: optional i64 zhihu_deal_id,                                     // 知乎的 deal id
    14: optional Style new_style,                                       // 新样式(JSON)
    15: optional bool intel_splice,                                     // 智能拼接标识
    16: optional string mask_switch,                                    // 蒙层 all:关闭所有蒙层，none:不关闭（有蒙层）
    17: optional string launch_hot_zone_text,                           // 开屏热区描述文案
    18: optional string launch_hot_zone_animation,                      // 开屏热区动画样式,为动画 json 的 key
    19: optional ad_v2.Shake   shake,                            // 摇一摇信息
    20: optional i32        swipe_distance,                             // 安卓端开屏滑动距离
    21: optional list<string> click_button_styles,                      // 点击热区样式
    22: optional i64 launch_hot_zone_skip_position,                     // 开屏跳过按钮位置
    23: optional string swipe_animation,                                // 开屏上滑动画样式
    24: optional list<ad_v2.ButtonInfo>   buttons,               // 按钮信息
    25: optional ad_v2.UISkipButton    ui_skip_button,           // 跳过按钮样式
    26: optional ad_v2.UIAdTag         ui_ad_tag,                // 广告标签
    27: optional ad_v2.UIClickButton   ui_click_button,          // 点击按钮
    28: optional ad_v2.DropMaterial    drop_material,            // 掉落彩蛋信息
    29: optional i32                   dynamic_effect,           // 0:关闭，1:摇一摇，2:开屏上滑 3:翻转
    30: optional bool                  realtime_landing,         // 品牌程序化广告支持三方实时返回落地页、监测
    31: optional ad_v2.AnimateStyleConfig animate_style_config,  // 品牌信息流互动高级样式
    32: optional i64 weight, // 品牌广告权重
    33: optional bool close_logo // 是否展示广告主名称和logo true：不展示 false：展示
    34: optional i64  cost_type;               // 计费类型 1：cpm, 2: cpt, 3: cpd, 4: 时段包断cpt
    35: optional i64 brand_id // 品牌ID
    36: optional i32 double_jump, // 双跳控制 0: 关闭双跳 1: 打开双跳
    37: optional i32 intercept_call, // 落地页拦截自动唤端 0: 不拦截 1: 拦截
    38: optional i32 launch_hot_zone_style,      // 开屏点击热区样式，1: 半圆样式
    39: optional ad_v2.GroundControl ground_control,   // 落地控制（品牌-落地页面控制跳转策略，无需传递给客户端）
    40: optional i32 flow_strategy, // 0: 不避让，1:品牌第一窗口期避让，2: 品牌其他窗口期避让 10: 效果F1、F2人群 11: 效果F3人群
    41: optional i32 dark_zone_id,      // 暗投广告位
    42: optional bool quick_back_jump,  // 快速返回跳h5策略
}

struct CbRedisCommand {
    1: required string cmd, // 命令
    2: optional list<string> argus, // 参数列表
}

struct DeliverCallback {
    1: optional list<CbRedisCommand> redis_cmds, // redis命令
}

struct SearchCard {
    1: optional i64 content_id // 「搜索速荐」 content_id
    2: optional string content_type // 「搜索速荐」 content_type
}

struct AttachedInfo {
    1:  required list<string>   impression_tracks,  // 「搜索速荐」广告展示反馈url地址
    2:  required list<string>   view_tracks,        // 「搜索速荐」广告可见曝光监控
    3:  required list<string>   click_tracks,       // 「搜索速荐」广告点击监控地址
}

struct Ad2 {
    1: required list<ad_v2.AdV2> ads_v2,
    2: required string                  pv_id,
    3: optional list<string>            deliver_tracks, // http下发回调接口
    4: optional i64                     bid_price, // 竞价价格
    5: optional string                  content_type, // 内容类型
    6: optional i64                     content_id,   // 内容id
    7: optional i64                     ecpm,      // ecpm价格
    8: optional i64                     priority,  // 优先级
    9: optional i64                     type,      // 1 广告 2 非广告
    10: optional BusinessUnit           business_unit, // 1 品牌 2 效果 3 第三方
    11: optional i64                    category, // 广告类型; 1 商广,2 内广
    12: optional i64                    uid,      // 内容 uid 用于首页频控
    13: optional i64                    question_id,      // 知荐回答类内容的问题ID
    14: optional string                 parameters,       // 好物数据回传相关信息
    15: optional ad_v2.ContentInfo content_info, // content 内容信息
    16: optional list<SearchCard>       cards,     // 「搜索速荐」内容
    17: optional string                 root_word,           // 「搜索速荐」词根
    18: optional AttachedInfo           attached,       //「搜索速荐」打点信息
    19: optional list<i32> ad_positions, // 搜索原生品专多广告位置 [1,5]
    20: optional string position_index; // 搜索品专原生广告渲染位值对应adjson的映射结构 json序列化
    21: optional i64 ocpx_goal;         // ocpx 转化目标
    22: optional double fact_bid_price;    // 真实出价
    23: optional double price;              // 首页使用
    24: optional list<string> deliver_x_tracks, // 真实下发
    25: optional double  parent_sim_score                   // 父级相关性分数
    26: optional double  item_sim_score                     // 内容相关性分数
    27: optional i32 flow_strategy, // 0: 不避让，1:品牌第一窗口期避让，2: 品牌其他窗口期避让 10: 效果F1、F2人群 11: 效果F3人群
}

struct Response {
    1: required i32    code,     // 状态标识，0：成功，other:失败
    2: optional string msg,      // 错误信息
    3: required list<Ad> ads,    // 具体的创意列表
    4: optional Third third,     // 第三方平台信息(2024-02-21：废)
    5: optional DeliverCallback deliver_cb, // 下发回调
    6: optional list<ad_v2.AdV2> ads_v2, // 具体创意新结构
    7: optional i32  ad_position,// 广告位置
    8: optional list<Ad2>  new_ads, // new ads
    9: optional list<Third> thirds, // 多个，第三方平台信息
}

// Response end

// content ad start

struct ContentRequest {
    1:  required string       pv_id;                // session id
    2:  optional bool         is_debug=false;       // debug
    3:  optional i64          user_id;              // 用户ID
    4:  optional string       user_ip;              // 客户端ip地址
    5:  optional string       device_id;            // 设备ID, idfa/imei/oaid
    6:  optional PlatformType platform;             // 客户端平台
    7:  optional NetWork      network;              // 网络类型，WIFI,2G,3G,4G
    8:  optional string       version;              // 客户端版本
    9:  optional map<string,string> headers;        // headers
    10: optional Gender       gender;               // 性别
    11: optional i64          city_code;            // 城市编码
}

struct Content {
    1:  required i64       ad_zone_id;              // 广告位id
    2:  required i64       ad_id;                   // 广告id
    3:  required i64       group_id;                // 推广组id
    4:  required i64       campaign_id;             // 计划id
    5:  required i64       user_id;                 // 广告主id
    6:  optional i64       start_time;              // 开始时间
    7:  optional i64       end_time;                // 结束时间
    8:  optional i64       brand_id;                // 品牌ID
    9: optional i64       cost_type;               // 计费类型
    10:  required i64          creative_id;        // 创意id
    11:  optional string       landing_url;        // 落地页
    12:  optional ContentType  content_type;       // 目标链接类型（当为提问时，转化为提问下相关回答数据）
    13:  optional i64          content_id;         // 原生内容的id
    14:  optional list<string> third_view_urls;    // 第三方曝光监控
    15:  optional list<string> third_click_url;    // 第三方点击监控
    16:  optional i64          question_id;        // 回答类型的知荐创意对应的问题id
}

struct ContentResponse {
    1: required i32       code;                          // 状态标识，0：成功，other:失败
    2: optional string    msg;                           // 错误信息
    3: optional list<Content>  contents;                 // 具体内容创意
}

// content ad end

exception INVALID_VALUE {
    1: i64 code;
    2: string msg;
}

// API start

service AssignerAdengineService {
    Response GetAds(1: Request request) throws (1: INVALID_VALUE err);
}


service AssignerPlutusService {
    Response GetAds(1: Request request) throws (1: INVALID_VALUE err);
}


service AssignerGloryService {
    Response GetAds(1: Request request) throws (1: INVALID_VALUE err);
    ContentResponse GetContents(1: ContentRequest request) throws (1: INVALID_VALUE err);
}

service AssignerContentService {
    Response GetAds(1: Request request) throws (1: INVALID_VALUE err);
}
// API end
