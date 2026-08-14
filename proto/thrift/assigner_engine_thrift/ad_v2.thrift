namespace go assigner_engine_thrift.ad_v2
namespace py assigner_engine_thrift.ad_v2
namespace java com.zhihu.assigner_engine_thrift.ad_v2

const string __VERSION__ = "0.1.44"

// AdV2 start

enum Voting {
    DEFAULT = 0,  # 未点赞
    AGREE   = 1   # 赞同
    AGAINST = -1  # 反对
}

enum SearchRecallType {
    HOT = 0,
    EMBEDDING = 1,
    TERM = 2,
    FESTIVAL = 17,  // 节日大促
    NATURAL = 25, // 搜索自然召回
}

enum MediaType {
    ImageText   = 0,
    Video       = 1,
}

enum InteractType {
    InteractTypeDefault    = 0  // 默认
    InteractTypeH5         = 1, // H5
    InteractTypeDownload   = 2, // 下载
    InteractTypeQuick      = 3, // 快应用
    InteractTypeArticle    = 4, // 机构号
    InteractTypeNative     = 5, // 原生内容 live 私家课 answer
    InteractTypeDPA        = 6, // 动态产品广告
    InteractTypeDeepLink   = 7, // DP
}

enum ADTag {
    ADTagDefault    = 0, // 无标签
    ADTagNext       = 1, // 次留
    ADTagNewInstall = 2, // 新安装
}

struct Prefetch {
    1: required i64 start_time,            // 广告有效期的开始时间
    2: required i64 end_time,              // 广告有效期的结束时间
    3: required i64 max_impression_times,  // 每天最大展示量
    4: required i64 view_interval,         // 开屏广告展示间隔
    5: required i64 expire_time,           // 预加载记录有效期 废弃
}

struct ContentHotList {
    1: required i64    content_id,   // 内容ID
    2: required string content_type, // 内容类型
    3: required string title,        // 标题
    4: optional string desc,         // 描述
    5: optional string image,        // 描述
    6: optional i64    follow_num,   // 关注数
    7: optional i64    answer_num,   // 回答数
    8: optional i64    voteup_num,   // 赞同数
    9: optional i64    comment_num,  // 评论数
    10: required string    url,      // 落地页
}

struct TopicInfo {
    1: required i64 topic_id,        // 超级话题ID
    2: required string title,        // 标题
    3: required string desc,         // 描述
    4: required string image,        // 图片
    5: optional double score,        // 知乎评分
    6: optional i64    follow_num,   // x 人讨论
    7: optional i64    view_num,     // 浏览数
    8: optional i64    discuss_num,  // 讨论数
    9: optional list<ContentHotList> content_hot_list, // 正在热议
    10: required string url,         // 落地页
    11: optional i64 vote_status,    // 是否推荐， 0: 默认未选择，1: 推荐，-1:不推荐
}

struct ProtoInfo {
    1:  required string content_type, // 文章类型
    2:  optional i64    view_num,     // 浏览数
    3:  optional i64    follow_num,   // 关注数
    4:  optional i64    comment_num,  // 评论数
    5:  optional i64    answer_num,   // 回答数
    6:  optional i64    voteup_num,   // 赞同数
    7:  optional string related_metrics_text, // 热榜（热度值）如：234 万热度 废弃
    8:  optional i64    content_id,   // 原生内容id
    9:  optional Voting voting,       // 用户表决状态：无操作/点赞/反对
    10: optional string target,       // 评论相关内容，7号广告位使用
    11: optional i64    discuss_num,  // 讨论数
    12: optional TopicInfo topic_info,// 热搜话题 + 正在热议
    13: optional i64    updated_time; // 最后一次更新时间
    14: optional string updated_time_str; // 更新时间(updated_time的变形， 如：x 天前更新)
    15: optional i64    play_num,     // 视频播放数
    16: optional string content_token, // 原生内容标识（与落地页保持一致）
    17: optional string origin_content_type // 原生内容类型
    18: optional bool   is_collect    // 是否收藏
    19: optional i64    favorites_num // 收藏数
    20: optional string real_content_token, // 原始内容token(与contentID保持一致)
}

struct VideoItem {
    1: optional string url,      // 视频url
    2: optional i64    height,   // 高
    3: optional i64    width,    // 宽
    4: optional string format,   // 视频格式，m3u8
    5: optional string quality,  // 视频清晰度(ld, hd,sd)
    6: optional i64    fps,      // 每秒传输帧数
    7: optional i64    duration, // 视频时长
    8: optional i64    bitrate,  // 视频码率
    9: optional i64    size,     // 视频大小
}

struct PlayList {
    1: optional VideoItem hd, // 高清
    2: optional VideoItem ld, // 标清
    3: optional VideoItem sd, // 快速
}

struct CoverInfo {
    1:  required i64 height, // 长
    2:  required i64 width, // 宽
    3:  required string thumbnail, // 封面图
}

struct VideoInfo {
    1: optional i64      duration,            // 时长
    2: optional i64      height,              // 高
    3: optional i64      width,               // 宽
    4: optional string   type,                // video
    5: optional string   url,                 // 视频缩略图
    6: optional string   video_id,            // 知乎内部视频id
    7: optional PlayList playlist,            // 播放列表
    8: optional string   video_extra_info,    // 附加信息 废弃（不可写入，影响客户端）
    9: optional bool     show_maker_entrance, // 是否展示创作工具
    10: optional CoverInfo   cover_info,      // 封面图 (兼容客户端首页处理逻辑和5:url保持一致，从广告创意中覆盖)
    11: optional bool   is_third,             // 是否程序化广告且用外部视频播放
}

struct VideoSpec {
    1: optional i64  play_duration, // 播放时长（秒）
    2: optional bool full_screen,   // 是否全屏
    3: optional bool soft_decoding, // 是否使用软解播放视频，只有取值 true 时使用软解
    4: optional i64  play_start_time,// 起播时间（秒）
}

struct Sponsor {
    1: required string logo,      // logo
    2: required string brand,     // 赞助商名称
    3: required string des,       // 赞助文案
    4: required string url_token, // 机构号
    5: optional bool   tag,       // 官方标签
    6: optional string button,    // 按钮文案
    7: optional string url,       // 落地页
}

struct Window {
    1: optional string name,            // 商品名称
    2: optional string url,             // 商品图片地址
    3: optional string sell_pri,        // 商品价格
    4: optional string ori_pri,         // 商品原价
    5: optional string seller_name,     // 商家名称
    6: optional string seller_site,     // 网站地址
    7: optional string seller_deeplink, // 网站deeplink地址
    8: optional list<string> seller_site_tracks, // 网站埋点
}

struct AppInfo {
    1: optional string desc,                    // app描述信息
    2: optional string down_num,                // app下载量
    3: optional double score,                   // app分数
    4: optional string voteup_num,              // app关注数
    5: optional double apk_size,                // app 包大小
    6: optional string track_name,              // 软件名称
    7: optional string artwork_url60,           // 软件名称
    8: optional string genres,                  // 类别
    9: optional list<string> screenshot_urls,   // 图片url列表
}

struct DownloadInfo {
    1: optional string app_privacy_url,             // 隐私政策 url
    2: optional string app_permissions_url,         // 应用权限 url
    3: optional string app_version,                 // app 版本
    4: optional string developer,                   // app 开发者
    5: optional string app_name,                    // app 名称
    6: optional string app_desc,                    // app 描述
}

struct Interactive {
    1: optional i64    browse,               // 浏览
    2: optional i64    participate,          // 参与
    3: optional i64    comment,              // 评论
    4: optional string deliver_time,         // 下发时间 (临时写死 25 分钟前)
    5: optional string browse_string,        // 浏览数,(临时兼容单位)
    6: optional string participate_string,   // 参与,(临时兼容单位)
    7: optional string comment_string,       // 评论,(临时兼容单位)
    8: optional i64    slide_time_one,       // 全屏视频第一阶段自动滑动时间
    9: optional i64    slide_time_two,       // 全屏视频第二阶段自动滑动时间
    10: optional bool  slide_end,            // 全屏视频结束阶段是否上滑到最后阶段
    11: optional i64   deep_link_jump_time,  // deep_link 跳转 app 倒数时间（秒）
}

struct Expand {
    1: optional bool display_advertising_tag,      // 是否展示广告标签
    2: optional bool land_prefetch=true,           // 是否落地页预加载(默认开启)
    3: optional bool download_silent,              // 静默下载开关
    4: optional bool is_new_webview,               // 是否使用新的webview
    5: optional bool is_cdn_speeding,              // 是否开启cdn加速
    6: optional map<string,string> cdn_map,        // cdn资源map
    7: optional map<string,string> extra,          // 扩展字段
    8: optional bool is_apk_market_direct,         // 是否应用商店直投
    9: optional string market_name,                // 应用商店包名
    10: optional string market_prefix,             // 商店前缀
    11: optional Interactive interactive,          // 互动数据(效果弱化广告标)
    12: optional i64 x_ar,                         // H5到达率(0~100)
    13: optional i64 launch_timeout,               // 开屏超时增加时间(毫秒)
    14: optional DownloadInfo download_info,       // 下载广告四要素等扩展字段
    15: optional i64 launch_click_zone,            // 开屏热区类型; 0或空:热区可点击; 1全屏可点击:
    16: optional string launch_hot_zone_text,      // 开屏热区描述
    17: optional i64 ad_logo_type,                 // 广告标类型 (0 或没有为默认; 1 代表 ad story 广告标)
    18: optional string caid,                      // 广协 caid
    19: optional i32 ad_sign,                      // 广告标类型，1: 广告标, 2: 无标 3: 合作标
    20: optional string apk_market_direct_link,    // 直投链接（目前只有小米有值），客户端只判断是否有值，有值优先跳转
    21: optional string market_deep_link,          // 应用市场跳转deeplink，格式：scheme://details?id=包名
}

struct Resource {
    1: optional string       pull_refresh_loading_image, // 加载时的图片地址
    2: optional list<string> pull_refresh_fall_image,    // 下落时的图片地址
    3: optional string       pull_refresh_float_image,   // 悬浮时的图片地址
}

struct Activity {
    1: required string logo,  // 活动logo
    2: required string title, // 活动标题
}

struct Recommend {
    1: required string title,    // 标题
    2: required string image,    // 图片
    3: required string url,      // 跳转链接
    4: optional i64    number,   // 橱窗商品编号，标识点击上报
    5: optional string deep_url, // 端外dp链接
    6: optional string desc,     // 描述
}

struct ImageRatio {
    1: required i64 width,   // 宽度比例
    2: required i64 height,  // 高度比例
}

struct Gallery {
    1: required string image,     // 图片
    2: required string desc,      // 描述信息
    3: optional string token,     // 图片 token
    4: optional i64    width,     // 图片宽度
    5: optional i64    height,    // 图片高度
    6: optional ImageRatio ratio, // 图片比例
}

struct LaunchGallery {
    1: required string image, // 图片
    2: required ImageRatio image_ratio,  // 图片宽高
    3: optional i64 video_id,  // 视频ID
}

struct FeedGallery {
    1: required string image, // 图片
    2: required ImageRatio image_ratio,  // 图片宽高
}

struct ProtogenousAsset {
    1: optional string author_name,  // 作者名称
	2: optional	string author_photo, // 作者头像
    3: optional string plugin_type,  // 原生内容左下角标识
    4: optional bool   is_fans=false,// 是否为粉丝
}

struct SearchLogo {
    1: required string icon_url,            // logo 普通模式地址
    2: optional string icon_night_url,      // logo 夜间模式地址
    3: required i64 width,                  // 宽
    4: required i64 height                  // 高
}

struct Shake {
    1: optional i32    type               // 打开摇一摇类型，0 表示未打开，1 表示支持任意类型（包含摇一摇和加速度）
    2: optional string content,           // 摇一摇文案
    3: optional double slope,             // 偏航角度
    4: optional double acceleration       // 加速度
    5: optional double slope_roll,        // 翻滚角度
    6: optional double slope_pitch,       // 俯仰角度
    7: optional i32    shake_limit,       // 单向策略命中时为1，限制翻转方向
    8: optional double slope_roll_pair,   // 翻滚角度回正
    9: optional double slope_pitch_pair, // 俯仰角度回正
    10: optional double   slope_pair,    // 偏航角度回正
}

struct CooperationSign {
    1: optional string content_name // 合作标文案
}

struct Group {
    1: required string group_name      // 创意所属分组名称
    2: required i64    group_index     // 分组顺序
    3: required i64    group_id_index  // 创意所在组内顺序
    4: optional string content_style      // 内容样式(暂时不用)
}

struct Live {
    1: required string creator_name   // 创作者名称
    2: required string creator_avatar // 创作者头像
    3: required string live_description // 直播文案
}

struct SearchFixed {
    1: optional string     word,                // 搜索固定位展现文字
    2: optional string     word_colour,         // 搜索固定位展现文字颜色
    3: optional string     back_colour,         // 搜索固定位展现文字背景颜色
    4: optional bool       title_multi,           // title大于两行换行
}

struct UISkipButton {
    1: optional string   position,      // 跳过按钮位置
    2: optional string   edges,         // 坐标 '0,0,0,0'
    3: optional string   bg_edges,      // 文字外框距离 '0,0,0,0'
    4: optional i64      corner_radius, // 圆角半径
    5: optional string   text,          // 文字
    6: optional i64      font_size,     // 字号
    7: optional string   font_color,    // 文字颜色
}

struct UIAdTag {
    1: optional string   position,        // 位置
    2: optional string   edges,           // 坐标 '0,0,0,0'
    3: optional i64      font_size,       // 字号
    4: optional string   font_color,      // 文字颜色
    5: optional i64      shadow_radius,   // 阴影半径
    6: optional string   shadow_color,    // 阴影颜色
}

struct UIClickButton {
    1: optional i64      height,         // 高度
    2: optional i64      margin,         // 按钮距离，左右距离
    3: optional i64      border_width,   // 外边框高度
    4: optional string   edges,          // 坐标
    5: optional string   color,          // 颜色
    6: optional string   border_color,   // 外边框颜色
    7: optional i64      font_size,      // 字号
    8: optional string   font_color,     // 文字颜色
    9: optional string   icon_url,        // 箭头 icon url
}

//掉落彩蛋
struct DropMaterial {
    1: optional string      image,      // 掉落产品图
    2: optional i64         interval,   // 掉落间隔时间 ms
    3: optional i64         time,       // 掉落一屏时间 ms
    4: optional i64         type,       // 掉落产品方式   0：上到下  1：下到上
    5: optional list<i64>   angles,     // 掉落产品角度 [45,135,90,120,80]
    6: optional list<i64>   ratios,     // 掉落产品放缩比例 [x,100,100,100,100] x%
}

struct PlatformShare {
    1: optional i32     ios,       // iOS 端流量占比（0-100）
    2: optional i32     android,   // Android 端流量占比（0-100）
    3: optional i32     harmony,   // HarmonyOS 端流量占比（0-100）
}

struct AnimateStyleConfig {
    1: optional i64     switch_tag,// 是否使用动效样式 0 表示关, 1 表示开
    2: optional i64     type,      // 动效类型 0 表示自定义, 1 表示 擦一擦,2 表示 划动
    3: optional string  file,      // 动效文件
    4: optional i64     duration,  // 蒙层视频播放时间
    5: optional string  tips,      // 提示文字
    6: optional i64     distance,  // 划动距离
    7: optional i64     delay,     // 播放动效的延迟时间
    8: optional PlatformShare platform_share, // 各端流量占比，服务端分流用，不下发客户端
}

// 精选内容
struct FeatureContent {
     1: required string content_abstract, // 精选内容摘要
}

// 讨论圈
struct DiscussionForum {
    1: required i64 id,          // 讨论圈ID
    2: required string title,    // 讨论圈名称
    3: required string url,      // 讨论圈主页地址
    4: optional list<FeatureContent> feature_contents,      // 精选内容列表
    5: optional string type,      // 讨论圈名称自定义（原先默认是「好车圈」，现在扩展到「好品圈」...）
    6: optional string logo,      // 好品圈logo日间模式地址
    7: optional string logo_night,      // 好品圈logo夜间模式地址
}

struct Material {
    1: required i64 material_type,      // 素材类型， 1: 图片，2: 视频....
    2: required string img,             // 图片
}

struct ActivityBar {
     1: required string title,    // 标题
     2: required string url,      // 跳转链接
}

struct ButtonInfo {
    1: optional i64 type // 按钮类型 1：argb色值，2：图片
    2: optional string img // 按钮自定义图片
    3: optional string argb // 按钮色值透明度 ARGB
    4: optional i64 big_button_style // 0：常规按钮，1：大按钮
    5: optional i64 height // 大按钮高度 单位px
    6: optional i64 margin // 大按钮边距 单位px
}

//翻转角度
struct Angle {
     1: optional i64      level,                // 灵敏度级别
     2: optional i64      angle_beijing,        // 北京翻转角度
     3: optional i64      angle_normal,         // 常规翻转角度
     4: optional double   target_ctr,           // 目标CTR
     5: optional i64      angle_pitch_beijing,  // 北京俯仰角度
     6: optional i64      angle_pitch,          // 常规俯仰角度
}

//翻转角度
struct FlipInfo {
    1: optional Angle      ios,       // ios
    2: optional Angle      android,   // android
    3: optional Angle      harmony,   // harmony
}

//开屏动效
struct DynamicEffect {
    1: optional i32                  dynamic_effect,            // 0:关闭，1:摇一摇，2:开屏上滑, 3:翻转, 4: 翻转(小)+点击
    2: optional i32                  swipe_distance             // 安卓端开屏滑动距离
    3: optional string               swipe_animation,           // 开屏上滑动画样式
    4: optional list<ButtonInfo>     buttons,                   // 开屏按钮自定义信息
    5: optional list<string>         click_button_styles        // 点击热区样式，list是可以叠加点击波纹、小手放大、小手滑动等等
    6: optional string               launch_hot_zone_text,      // 开屏热区描述文案
    7: optional i32                  launch_hot_zone_style,      // 开屏点击热区样式，1: 半圆样式
}

//开屏动效分端配置
struct PlatformDynamicEffect {
    1: optional DynamicEffect   ios,       // ios
    2: optional DynamicEffect   android,   // android
    3: optional DynamicEffect   harmony,   // harmony
}

struct HotAreaMargin {
    1: required double   top,       // 上边距
    2: required double   bottom,    // 下边距
    3: required double   left,      // 左边距
    4: required double   right,     // 右边距
}

struct GroundControl {
     1:  optional double ios_dj_ratio,        // ios 双跳概率
     2:  optional double android_dj_ratio,    // android 双跳概率
     3:  optional double harmony_dj_ratio,    // harmony 双跳概率
}

struct Asset {
    1:  required string     brand_name,        // 品牌名称
    2:  required string     brand_logo,        // 品牌logo
    3:  required string     title,             // 标题
    4:  optional string     desc,              // 素材描述信息
    5:  optional list<string> imgs,            // 广告图片
    6:  optional string     gif,               // 广告动图url
    7:  required string     landing_url,       // 素材落地页
    8:  optional string     native_url,        // native落地页 (品牌)
    9:  optional string     app_promotion_url, // app推广URL (品牌)
    10: optional string     deep_url,          // deep url
    11: optional i64        img_size,          // 广告图片数量
    12: optional list<Recommend> recommends,   // 品牌专区推荐内容 (品牌, 业务端存储数据结构)
    13: optional string     footer,            // 品牌信息，左下角
    14: optional string     cta,               // 品牌信息，右下角
    15: optional Resource   resource,          // 下拉对象（品牌）
    16: optional Activity   activity,          // 活动信息（品牌）
    17: optional Sponsor    sponsor,           // 赞助商信息 (品牌)
    18: optional Window     window,            // 橱窗信息 (效果)
    19: optional AppInfo    app_info,          // app相关对象 (效果)
    20: optional Recommend  recommend,         // 品牌专区推荐内容 (品牌, 返回给客户端)
    21: optional VideoSpec  video_spec,        // 视频控制 (品牌)
    22: optional ImageRatio image_ratio_extra, // 素材图片url的比例（效果）
    23: optional string     package_name,      // 安卓包名（效果）
    24: optional string     icon,              // 广告icon (品牌)
    25: optional list<Gallery> galleries,      // 内容专题页（品牌）|| 多图片信息（效果）
    26: optional i64        org_id,            // 机构号 id (品牌)
    27: optional string     img_hue,           // 头图色调 (品牌)
    28: optional list<LaunchGallery> launch_galleries, // 开屏(品效, 业务端存储数据结构)
    29: optional i64        img_position,              // 开屏非全屏图片位置（品效，0:默认居中对齐，1:顶端对齐，2：底部对齐)
    30: optional string     offline_package_id,        // 离线包ID（品牌)
    31: optional list<string> ext_imgs,                // 广告扩展图片（品牌）
    32: optional ProtogenousAsset native_asset,        // 原生内容 (效果)
    33: optional i64        img_match,                 // 0:短边适配 1:宽边适配（品效）
    34: optional string     brand_desc,                // 品牌介绍（品牌）
    35: optional bool        native_switch,            // 原生样式开关1:是，0:否（品牌）
    36: optional string     search_word,               // 实搜词（品牌）
    37: optional SearchLogo search_logo,               // logo样式（品牌）
    38: optional i64        search_weight,             // 热搜广告出现的权重（品牌）
    39: optional string     live_time,                 // 直播预告时间（品效）
    40: optional bool       img_full_screen,           // 开屏静态图片是否全屏标识（品牌）
    41: optional string     mask_switch,               // 蒙层 all:关闭所有蒙层，none:不关闭（有蒙层）（品效）
    42: optional i64        img_play_duration,         // 开屏静态图片展示时间, 默认3秒，可以设置5秒（品效）
    43: optional i64        img_deeplink,              // 开屏静态deeplink，默认0，不允许；1允许（品牌）
    44: optional bool       intel_splice,              // 智能拼接标识 （PDB+品牌）
    45: optional string     ad_source,                 // 广告来源(PDB+品牌)
    46: optional string     prefetch_group_key,        // 预加载缓存集合唯一key（品牌）
    47: optional bool       is_show_countdown,         // 是否展示开屏倒计时
    48: optional i64        countdown_show_time,       // 开屏倒计时展示时长 如 开屏展示 5s 倒计时展示 3s,那么就延迟 2s 展示倒计时
    49: optional string     launch_hot_zone_text,      // 开屏热区描述文案
    50: optional string     launch_hot_zone_animation, // 开屏热区动画样式,为动画 json 的 key
    51: optional i64        launch_hot_zone_skip_position // 开屏跳过按钮与点击热区是否重叠 0 为重叠 1 不重叠
    52: optional Shake      shake                      // 摇一摇信息
    53: optional CooperationSign cooperation_sign      // 合作标信息
    54: optional list<string> click_button_styles      // 点击热区样式
    55: optional string     ad_sign_zhi                // 知荐内容精选展示文案
    56: optional Group         group                   // 品专内容化
    57: optional Live          live                    // 直播信息
    58: optional string      pu_tag_img                // pu 挂件链接
    59: optional i32        is_widescreen              // 是否宽屏展示.0:非宽屏展示、1：宽屏展示
    60: optional i32        is_shake                   // 是否开屏摇一摇.0:否、1：是
    61: optional i32        swipe_distance             // 安卓端开屏滑动距离
    62: optional string     root_word,                 // 「搜索速荐」词根
    63: optional i32        dynamic_effect,            // 0:关闭，1:摇一摇，2:开屏上滑, 3:翻转, 4: 翻转+点击
    64: optional SearchFixed  search_fixed,            // 搜索固定位
    65: optional string  swipe_animation,              // 开屏上滑动画样式
    66: optional i32      permanent_time,              // 彩蛋显示的时长 -1: 常驻
    67: optional list<ButtonInfo>  buttons,            // 开屏按钮自定义信息
    68: optional string      preset_search_word,       // 搜索预置词
    69: optional string      real_search_word,         // 实搜词
    70: optional string     day_image,                 // 日间图 首焦图片模板
    71: optional string     night_image,               // 夜间图 首焦图片模板
    72: optional bool       support_mini_window,       // 是否支持小窗 首焦直播模板
    73: optional i32        native_show_type,          // 首焦客户端渲染类型，0图片，1视频，2直播
    74: optional i64        bonus,                     // 带货挑战赛，单位 元
    75: optional string     customize_ad_sign_text,    // 自定义广告标文本 例："种草"
    76: optional string     ad_content_tag,            // 创意内容标签  例： "经验"
    77: optional i64        ad_sign,                   // 广告标 品专种树下沉创意维度 1:开 ,2:关 ,3:合作标 ,4:自定义广告标
    78: optional UISkipButton ui_skip_button,           // 跳过按钮样式
    79: optional UIAdTag      ui_ad_tag,                // 广告标签
    80: optional UIClickButton ui_click_button,         // 点击按钮
    81: optional i64        org_position,               // 机构号渲染位置 0：广告之下 1：广告之上
    82: optional i64        creative_no,                // 创意顺序编号 0开始递增
    83: optional i64        out_frame_video_id,         // 出框视频id
    84: optional DropMaterial   drop_material,           // 掉落彩蛋
    85: optional list<FeedGallery> feed_galleries,      // 首页(品效, 业务端存储数据结构)
    86: optional FlipInfo creative_asset_reverse,        // 开屏翻转
    87: optional string    scroll_reveal_color,         // 开屏轮播提示字体&箭头颜色 例：#FFFFFF
    88: optional PlatformDynamicEffect dynamic_effect_config,      // 开屏动效分端配置
    89: optional AnimateStyleConfig animate_style_config,      // 信息流互动高级样式
    90: optional bool close_logo // 是否展示广告主名称和logo true：不展示 false：展示
    91: optional list<Material> materials,   // 轮播素材
    92: optional DiscussionForum  discussion_forum, // 讨论圈详细信息
    93: optional list<ActivityBar>  activity_bars, // 活动入口
    94: optional string zm_landing_url, // 知盟落地页
    95: optional i32 double_jump, // 双跳控制 0: 关闭双跳 1: 打开双跳
    96: optional i32 intercept_call, // 落地页拦截自动唤端 0: 不拦截 1: 拦截
    97: optional list<string> vertical_img,            // 轮播竖版广告图片
    98: optional HotAreaMargin hot_area_margin,        // 炫屏点击热区距离上下左右边距比例
    99: optional i32           launch_hot_zone_style,  // 开屏点击热区样式，1: 半圆样式
    100: optional GroundControl ground_control,        // 落地控制（品牌-落地页面控制跳转策略，无需传递给客户端）
    101: optional i32           persistent             // 常驻开关
    102: optional string m_landing_url                 // m站落地页
    103: optional string interaction_copy              // 互动数据文案
    104: optional i64     img_hue_priority,            // 头图色调优先级 (品牌)
    105: optional coupon  coupon,                      // 优惠劵卡片信息
    106: optional i64     big_button_style,            // 大按钮标识
    107: optional string author_full_name,             // 内容作者昵称
    108: optional string author_avatar_path,           // 内容作者头像路径
    109: optional string advertiser_tag,               // 内容tag
    110: optional list<string> deep_link_urls,         // 多dp跳转地址（该字段有值优先使用该数组轮训dp）
    111: optional AnimateStyleConfig animate_style_config2, // 信息流第二种动效配置，服务端分流用，不下发客户端
    112: optional bool quick_back_jump,                // 快速返回跳h5策略
    113: optional bool is_new_jump,                    // 智能换端开关
    114: optional string float_layer_image,            // 炫屏图片打底图地址
}

struct coupon{ // 优惠劵
    1: optional string face_value,    // 面额
    2: optional string minimum_spend, // 使用门槛
}

struct LiveInfo {
    1: optional i64    orientation, // 直播横竖屏方向
    2: optional string play_url,    // 播放 URL
    3: optional i64    status,      // 直播状态
    4: optional i64    hot_value,   // 人气值
    5: optional i64    drama_id,    // 直播id
}

struct ContentInfo {
    1: optional i64 content_id_zhi // 知荐圆桌/专题中实际下发的 content_id
    2: optional string content_type_zhi // 知荐圆桌/专题中实际下发的 content_type
    3: optional i64 zvideo_id // 视频id
    4: optional binary zfeature_content_info // zfeatureContentInfo,来源特征平台获取(proto marshal)
    5: optional i64 author_id // 作者 ID
    6: optional i64 parent_id// 如果content_id_zhi是回答类型，父ID为提问ID
    7: optional string title // 内容标题
    8: optional string content_embedding // 暂时不赋值（预留）
    9: optional string landing_url // 落地页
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
struct Creative {
    1: optional i64             id,                        // 创意ID
    2: required Asset           asset,                     // 静态材料
    3: optional VideoInfo       video_info,                // 视频相关信息
    4: optional ProtoInfo       proto_info,                // 互动统计数
    5: optional string          third_sdk_info,            // 广点通的数据字段
    6: optional i64             video_watch_num,           // 视频播放量
    7: optional LiveInfo        live_info,                 // 直播信息
    8: optional VideoInfo       vertical_video_info        // 竖版视频信息
    9: optional bool            inner_domain,              // 是否内链
    10: optional ContentInfo    content_info               // content 内容信息
    11: optional string         style,                     // 创意样式
    12: optional list<string>   impression_tracks,         // 创意曝光监测
    13: optional list<string>   view_tracks,               // 创意可见曝光监测
    14: optional list<string>   click_tracks,              // 创意点击监测
    15: optional list<string>   close_tracks,              // 创意关闭监测
    16: optional list<string>   view_x_tracks,             // 创意可见曝光(x%)
    17: optional list<string>   conversion_tracks,         // 广告转化监控
    18: optional list<string>   video_tracks,              // 视频监控地址
    19: optional VideoInfo      out_frame_video_info,      // 出框视频相关信息
    20: optional string         extra,                     // extra
    21: optional string         token,                     // content_token

    22: optional string ct_id,                             // ct:id 知+ 种树内容透传字段
    23: optional double history_ctr,                       // 当前内容的 ctr
    24: optional DynamicTitleInfo dynamic_title_info,      // 动态标题信息
    25: optional bool is_video_answer,                     // 是否是视频回答 true: 是; false: 否
    26: optional double relation_score,                    // 相关性分数
    27: optional bool is_plant_tree,                       // 是否种树卡片 true: 是;  false: 不是
    28: optional string biz_encoded_params,                // 商业透传字段.
    29: optional map<string, double> relation_task_score,  // 相关性分数 task_score.
    30: optional i64 bid_price,                            // 出价
    31: optional SearchRecallType recall_type,             // 召回方式

    32: optional string view_num_text,    // 浏览次数(效果)
    33: optional string create_time_text, // 创建时间(效果)
    34: optional i32 image_style          // 图片样式 1:文字链 (无图) 4:单图 (小图)
    35: optional double fact_ctr           // 真实 CTR
    36: optional double fact_cvr           // 真实 CVR
    37: optional string preset_word                        // 首刷预置词

    38: optional list<string> recall_type_name              // 召回名称
    39: optional MediaType  media_type                      // 媒体类型
    40: optional binary  content_profile                    // 内容标签
    41: optional i64 thumbnail_video_id                     // 视频回答的视频 id
    42: optional i64 author_id                              // 作者 id
    43: optional binary author_profile                      // 作者特征信息(proto)
    44: optional list<i32> topic_ids                        // 内容携带的话题信息
    45: optional string sim_cluster_id                      // 高度雷同内容 clusterId
    46: optional string parent_plain_content_id             // 父文稿 id
    47: optional i32  image_size                            // 图片数量
    48: optional double  ctr                                // 精排ctr
    49: optional double  cvr                                // 精排cvr
    50: optional double  deep_cvr                           // 精排 深度转化cvr
    51: optional double  bid_weight                         // 精排 权重
    52: optional binary  meta_content_info                  // meta 的内容特征，从特征平台获取(proto)
    53: optional binary  media_detail,                      // 商业透传字段.content-prod.content.ContentInfo.MediaDetail
    54: optional binary  feed_ranking_info                  // 精排打分信息, 必须要包含 finalScore 和 ranking_score，直接透传 feed_rank_rpc 接口的结果
    55: optional i32     click_redirect                     // 0: 默认逻辑不变， 1: 转化链路策略优化(deeplink跳转失败，拦截landing中非用户触发deeplink) 废弃
    56: optional string  dark_asset_key,                    // 暗投素材key（图片/视频URL的MD5值）
    57: optional bool    is_general_dark_creative,          //是否是通用素材
}

struct AdV2 {
    1:  required i64            id,                 // 广告id
    2:  required i64            ad_zone_id,         // 广告位ID
    3:  optional string         template,           // 业务系统模板
    4:  optional string         style,              //N 样式名称
    5:  required list<string>   impression_tracks,  // 广告展示反馈url地址
    6:  required list<string>   view_tracks,        // 广告可见曝光监控
    7:  required list<string>   click_tracks,       // 广告点击监控地址
    8:  required list<string>   close_tracks,        // 关闭监控
    9:  optional list<string>   effect_tracks,       // 下拉广告打点
    10: optional list<string>   debug_tracks,        // 轮播开屏监控打点
    11: required list<string>   conversion_tracks,   // 广告转化监控
    12: optional list<string>   video_tracks,        // 视频监控地址
    13: optional map<string, list<string>> extra_conversion_tracks, // 第三方转化监控埋点
    14: optional list<string>   conversion_track_js, //转化追踪js  （效果专用）
    15: required string         za_ad_info,          // za回传信息
    16: optional string         za_ad_info_json,     // 前端暂时无法解析za_ad_info
    17: required list<Creative> creatives,           // 广告素材集合
    18: optional Prefetch       prefetch,            // 预加载对象
    19: optional Expand         expand,              // 扩展对象
    20: optional map<string,string> canvas,          // 网页样式
    21: optional string         experiment_info,     // 实验信息
    22: required list<string>   view_x_tracks,       // 广告可见曝光(x%)
    23: optional map<string, string> mobile_experiment, // 客户端 garden 实验信息
    24: optional map<string, string> web_experiment, // 前端 garden 实验信息
    25: optional string         za_attached_info,    // 超级首映广告 feed流 attached_info
    26: optional i64            play_click,          // 1: 播放开始上报点击 2:播放3秒上报点击
    27: optional string         dsp_name,            // dsp 名称
    28: optional i64            creative_delivery_type, // 创意下发方式, 0：1个，1：多个
    29: optional i64            traffic_source,      // 1: 站内 2: 站外
    30: optional i64            party_id,            // 广告来源 -1: 品牌 -2: 效果 -3: 知+
    31: optional string         endpoint_track,      // 过滤、排名打点链接
    32: optional bool           is_continuous_item,  // next 短容器，是否联投内容.
    33: optional list<string>   deliver_tracks,      //
    34: optional list<string>   deliver_x_tracks,    // 广告真实下发监控，如果使用当前字段，不能下发到客户端
    35: optional list<string>   iterate_strategy,    // 开屏策略优化 https://wiki.in.zhihu.com/pages/viewpage.action?pageId=562115820
    36: optional i64            product_uuid         // 产品 uuid
    37: optional string         carousel_type,       // 轮播广告文案 广告 or 视频广告
    38: optional i64            bid_price,           // 广告出价，客户端与SDK竞价使用
    39: optional ThirdSDKInfo   third_sdk_info,      // sdk 信息
    40: optional InteractType   interact_type,       // 互动投放类型
    41: optional bool           open_dark,           // 开启暗投（1，开启）
    42: optional string         business_extra,      // 业务透传字段，联盟记录日志
    43: optional ADTag          ad_tag,              // 广告标签
}


struct ThirdSDKInfo {
    1:  required i64            dsp_id,              // dspID
    2:  required string         position_id,         // 三方广告位ID
    3:  required list<string>   tracks,              // 客户端上报地址
    4:  required string         app_id,              // 媒体ID
    5:  required i64            bid_floor,           // 底价
    6:  required string         scene_code,          // 场景ID
    7:  optional string         brand_name,          // 名称
    8:  optional string         brand_logo,          // icon
}
// AdV2 end
