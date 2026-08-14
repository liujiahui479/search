package main

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/tzone"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
)

func android1650() string {
	data := `{
  "ad_zone_id": "ADZONE_APP_FOLLOW_FEED",
  "user_id": 97177592,
  "user_ip": "111.203.244.5",
  "user_agent": "osee2unifiedRelease/7807096 osee2unifiedReleaseVersion/11.6.0-diff Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148",
  "version": "11.6.0",
  "suger": "VURJRD14MkxWWGV5ZWJSeEtCUkd0c1VBUXp3bzd6NmZ3Q2xHcE9kdz07RElTSz0yNTUwNzg3MjM1ODQ7TUVNTz0xMjMwMjQxNzkyMDtNT0RFTD1EMjNBUDtTQlRTPTE3ODY1MDY0MzE7U1VUUz0xNzg2NDkwMDI5LjU4OTYzNDtETj04NjdFNTdCRDA2MkM3MTY5OTk1REMwM0NDMDU0MUMxOTtPUD0tLTtDT1VOVFJZPVVTO0xBTkc9emgtSGFucy1VUztUWj0yODgwMDtNQUNISU5FPWlQaG9uZTE4LDQ7QUxJU0JUUz0xNzg2NTA2NDMxLjcxODA0ODtBTElTVVRTPTE3ODY1MDY0MzYuNjUxNTg0NTgzO0lOSVRUSU1FPTE3NjgyNzY3NTcuMDAwMDAwMDAwO09TVj0yNi42O0NBSUQ9ODU4YzBhYzYwNTUxM2I0MTYwOWE1Mjc5MjQ0ZjM3Y2NfMjAyNjA1MDZ8OWQ0NDFlMzdjYWI5YmM4ZTczYjA2ZjE4N2I0MDFmYjhfMjAyNTAzMjU7WC1BRC1JUFY0PTI0MDk6OGEwMDoyNDk1OjY0OTA6ZDE5Mzo1MTBlOjViM2M6NDhmNw==",
  "app_za": "OS=iOS&Release=26.6&Model=iPhone18,4&VersionName=11.6.0-diff&VersionCode=7807096&Width=1260&Height=2736&DeviceType=Phone&Brand=Apple&OperatorType=6553565535",
  "info": {
    "ALISBTS": "1786506431.718048",
    "ALISUTS": "1786506436.651584583",
    "Accept": "*/*",
    "Accept-Encoding": "gzip, deflate, br",
    "Accept-Language": "zh-Hans-US;q=1, en-US;q=0.9",
    "Authorization": "Bearer *****",
    "BRAND": "Apple",
    "CAID": "858c0ac605513b41609a5279244f37cc",
    "CAID1": "858c0ac605513b41609a5279244f37cc",
    "CAID2": "9d441e37cab9bc8e73b06f187b401fb8",
    "CAID_VERSION": "20260506",
    "CAID_VERSION1": "20260506",
    "CAID_VERSION2": "20250325",
    "COUNTRY": "US",
    "Cookie": "_xsrf=s32sxSFYka2LUrjRYzMAhjzkjd5tLvvC; z_c0=2|1:0|10:1786506510|4:z_c0|92:Mi4xLU1fS0JRQUFBQURIWXRWZDdKNXRIQXNBQUFCZ0FsVk5EbnFqYWdDb21QTUs1TW01R0lqMGVyR1dUWVgybzlYU3J3|668694e96bbbb722fbcabfd26470eae6cc971c9fc5e8bac7885995cef2ef0c6c; d_c0=MWCVkCoZvRyPTrxyaVte-55LvOO-jlaWCr4=|1786506509; _zap=585fef3e-2e27-4d6e-a0cb-6e439c846d35; q_c0=2|1:0|10:1786506510|4:q_c0|92:Mi4xLU1fS0JRQUFBQURIWXRWZDdKNXRIQXNBQUFCZ0FsVk5EbnFqYWdDb21QTUs1TW01R0lqMGVyR1dUWVgybzlYU3J3|1faa3f98b8db8e2050ebfbb216a7afdc1a44bc94b17abdcd2d01bb2d5f45c6a8; zst_82=2.0ifAXMi0ZvRwLAAAASgUAADIuMBDte2oAAAAAvTr7cTQjgC-bO8IefJEE3X9OhVo=; BEC=250f3fd2c866cedcb773216262922671",
    "DEVICETYPE": "Phone",
    "DISK": "255078723584",
    "DN": "867E57BD062C7169995DC03CC0541C19",
    "HEIGHT": "2736",
    "INITTIME": "1768276757.000000000",
    "IP_CITY_CODE": "110000",
    "Ispreload": "true",
    "LANG": "zh-Hans-US",
    "LBS_CITY_CODE": "",
    "MACHINE": "iPhone18,4",
    "MEMO": "12302417920",
    "MODEL": "iPhone18,4",
    "Need-Debug": "1",
    "OP": "--",
    "OPERATORTYPE": "6553565535",
    "OS": "iOS",
    "OSV": "26.6",
    "Priority": "u=3, i",
    "RELEASE": "26.6",
    "SBTS": "1786506431",
    "SUTS": "1786490029.589634",
    "TZ": "28800",
    "Traceparent": "00-282b88d0143341aba9656b6aec1147d6-88cc6ff12b685035-01",
    "UDID": "x2LVXeyebRxKBRGtsUAQzwo7z6fwClGpOdw=",
    "User-Agent": "osee2unifiedRelease/7807096 osee2unifiedReleaseVersion/11.6.0-diff Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148",
    "VERSIONCODE": "7807096",
    "VERSIONNAME": "11.6.0-diff",
    "WIDTH": "1260",
    "X-AD-IPV4": "2409:8a00:2495:6490:d193:510e:5b3c:48f7",
    "X-Account-Auth": "{\"status\":{\"msg\":\"success\",\"code\":\"0\"},\"user_ticket\":\"{\\\"account_type\\\":0,\\\"client_id\\\":11,\\\"expires_at\\\":1789098510,\\\"hash_id\\\":\\\"1303559bd318072404fe9b5c4a194937\\\",\\\"login_ticket\\\":\\\"*****\\\",\\\"member_id\\\":97177592,\\\"uid\\\":884496511097012224}\"}",
    "X-Account-Unlock": "AIAC_eNcRgwLAAAAYAJVTRb0e2ot71Zrlp45jqjqrk8KHCcDO4aD9g==",
    "X-Ad": "canvas_version:v=5.1;setting:cad=0",
    "X-Ad-Cache": "{\"out_frame\":\"\"}",
    "X-Ad-Styles": "pmi_105_d=9;text_plugin_normal=5;pmi_30_d=13;card_plugin_normal=7;creative_text=1;canvas_button=3;canvas_form=18;pw_1620_d=6;psi_8_r=52;sc_si_sg=3;sc_v_sg=3;canvas_sliders=1;pl_8_r_y=9;bv_1620_o=7;pbi_8_r_c=1;pv_105=9;bv_r_z=29;bsi_105=3;aggregation_follow_content_card=3;pmi_30=19;sc_v=15;bmi_r=40;canvas_scene=2;bsi_r_z=32;pmi_1620=7;pbi_8_r_d=54;bv_105_i=7;canvas_phone_input=1;canvas_video=1;canvas_multilevel_choice=1;pv_8_r=62;sc_w=11;canvas_text=2;pbi_30_d=17;sc_si_mg=4;psi_1620_d=6;bsi_h=42;pii_30_d=12;bsi_1620=3;bmi_30=9;pv_8_mg=3;pv_1620_d=9;canvas_text_choice=2;psi_105=9;bv_105_o=7;canvas_text_option=2;psi_30_mg=4;sc_mi=15;pw_30_d=14;bv_30_i=12;pbi_30=19;pbi_1620=8;km_feed_01=3;bl_8_r_n=22;psi_8_r_d=54;pw_8_r_d=44;pii_1620=6;pv_1620=6;creative_page=2;bv_30_o=16;bw_30=8;pv_105_sg=3;pbi_105_d=11;pbi_1620_d=7;canvas_page=3;canvas_imagetext=1;bbi_30=15;pv_30=22;pmi_8_r=33;pv_105_d=12;bv_r=50;db_today_topic=10;sub_30_p_f=1;ecard_plugin_panel=1;bbi_a=4;canvas_follow_button=2;bsi_r=58;bmi_105=4;download_plugin_normal=11;bmi_r_z=17;sc_v_mg=4;pii_8_r_d=40;bc_8_r=10;bl_8_r_y=25;bbi_r_sp=19;pw_30_z=3;psi_105_d=8;canvas_viewpager=1;creative_form=7;pv_30_sg=3;pbi_1650_d=2;sc_bi=13;pii_30=13;bmi_1620=4;psi_105_mg=4;pmi_105=9;psi_105_sg=3;bw_1620=4;bsi_r_pu=28;pmi_8_r_d=32;canvas_input=6;bv_8_r_o=34;pw_105=9;bw_r_z=26;psi_1620=6;ecard_plugin_normal=7;pbi_8_r=55;pii_8_r=41;bbi_r=47;p_circular_ads=1;pbi_1650=2;pv_30_mg=4;canvas_image=2;bbi_105=7;text_plugin_exp=1;pw_8_r=46;ofv_8_r=9;pw_1620=6;pl_8_r_n=6;pii_1620_d=6;aggregation_user_content_card=17;pmi_1620_d=7;pv_105_mg=4;canvas_choice=4;bv_1620_i=7;bw_105=4;pii_105_d=6;pw_30=17;bbi_1620=7;canvas_image_choice=2;psi_30_sg=3;pv_30_d=22;pv_8_r_c=3;pw_105_d=9;sliding_8_r=1;creative_input=2;psi_8_mg=3;bv_r_sp=22;pv_8_r_d=58;aggregation_topic_card=12;pbi_105=11;canvas_image_option=2;pii_105=6;bw_8_r=35;bsi_30=2;card_plugin_panel=1;",
    "X-Api-Version": "3.0.94",
    "X-App-Build": "adhoc",
    "X-App-Build-Version": "7807096",
    "X-App-Bundleid": "com.zhihu.ios-dev",
    "X-App-Key": "XoO7so",
    "X-App-Mp-Sign": "Ct0rOKeB68q1Shj7StSR4VCgdwg=",
    "X-App-Mp-Sign-Mark": "1786506511124",
    "X-App-Version": "11.6.0",
    "X-App-Za": "OS=iOS&Release=26.6&Model=iPhone18,4&VersionName=11.6.0-diff&VersionCode=7807096&Width=1260&Height=2736&DeviceType=Phone&Brand=Apple&OperatorType=6553565535",
    "X-B3-Sampled": "1",
    "X-B3-Spanid": "88cc6ff12b685035",
    "X-B3-Traceid": "282b88d0143341aba9656b6aec1147d6",
    "X-Client-Ri": "40416313344",
    "X-Close-Recommend": "0",
    "X-Forwarded-For": "111.203.244.5, 111.203.244.5, 10.98.7.223",
    "X-Forwarded-Host": "api.zhihu.com",
    "X-Forwarded-Proto": "https",
    "X-Is-Verified": "true",
    "X-Member-Hash-Id": "1303559bd318072404fe9b5c4a194937",
    "X-Mesh-Branch": "office",
    "X-Moments-Ab-Param": "follow_tab=1",
    "X-Ms-Id": "D22OhyXGht4t9owb39l1BGXqD0PJVBFT3WZOmSL0/UTnI2dc",
    "X-Network-Type": "WiFi",
    "X-Origin-Requesturi": "/moments_v3?feed_type=recommend",
    "X-Package-Ytpe": "mergerequest",
    "X-Page-Id": "43",
    "X-Real-Ip": "111.203.244.5",
    "X-Real-Port": "0",
    "X-Request-Id": "ba4f69bc-5076-4c31-aa9f-992d09fcd9c1",
    "X-Sdid": "2070839070540969360",
    "X-Suger": "VURJRD14MkxWWGV5ZWJSeEtCUkd0c1VBUXp3bzd6NmZ3Q2xHcE9kdz07RElTSz0yNTUwNzg3MjM1ODQ7TUVNTz0xMjMwMjQxNzkyMDtNT0RFTD1EMjNBUDtTQlRTPTE3ODY1MDY0MzE7U1VUUz0xNzg2NDkwMDI5LjU4OTYzNDtETj04NjdFNTdCRDA2MkM3MTY5OTk1REMwM0NDMDU0MUMxOTtPUD0tLTtDT1VOVFJZPVVTO0xBTkc9emgtSGFucy1VUztUWj0yODgwMDtNQUNISU5FPWlQaG9uZTE4LDQ7QUxJU0JUUz0xNzg2NTA2NDMxLjcxODA0ODtBTElTVVRTPTE3ODY1MDY0MzYuNjUxNTg0NTgzO0lOSVRUSU1FPTE3NjgyNzY3NTcuMDAwMDAwMDAwO09TVj0yNi42O0NBSUQ9ODU4YzBhYzYwNTUxM2I0MTYwOWE1Mjc5MjQ0ZjM3Y2NfMjAyNjA1MDZ8OWQ0NDFlMzdjYWI5YmM4ZTczYjA2ZjE4N2I0MDFmYjhfMjAyNTAzMjU7WC1BRC1JUFY0PTI0MDk6OGEwMDoyNDk1OjY0OTA6ZDE5Mzo1MTBlOjViM2M6NDhmNw==",
    "X-Traffic-Region": "pek02-office",
    "X-Traffic-Source": "office",
    "X-Udid": "x2LVXeyebRxKBRGtsUAQzwo7z6fwClGpOdw=",
    "X-Zse-93": "101_2_1.0",
    "X-Zse-96": "1.0_dpRjxiBRrfKvQZaC3KiqcEHcoAbyStnpQgODBG/ZJ5xJNHptkqTiDvKbGgC7WzAT",
    "X-Zst-82": "2.0ifAXMi0ZvRwLAAAASgUAADIuMBDte2oAAAAAvTr7cTQjgC-bO8IefJEE3X9OhVo=",
    "X-Zst-R": "2070839085564948617",
    "app_type": "0",
    "udid": "x2LVXeyebRxKBRGtsUAQzwo7z6fwClGpOdw=",
    "x-ad.canvas_version.v": "5.1",
    "x-ad.setting.cad": "0"
  },
  "member_hash_id": "1303559bd318072404fe9b5c4a194937",
  "ad_slot_positions": [
    7,
    13,
    19
  ],
  "start_index": 0
}`
	return data

}
func main() {
	request := &assigner_thrift.Request{}
	data := android1650()
	err := json.Unmarshal([]byte(data), request)
	if err != nil {
		fmt.Println(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	tZoneClient := tzone.NewClient("AssignerService",
		tzone.Timeout(time.Second),
		tzone.HostPort("127.0.0.1", "55580"))

	if tZoneClient == nil {
		return
	}

	client := assigner_thrift.NewAssignerServiceClient(tZoneClient)

	resp, err := client.GetAds(ctx, request)
	if err != nil {
		return
	}
	fmt.Println(structureToJSONString(resp))
}

func structureToJSONString(structure interface{}) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(structure); err != nil {
		return err.Error()
	}
	return buffer.String()
}
