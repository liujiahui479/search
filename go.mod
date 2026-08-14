module git.in.zhihu.com/ad-engine/tower

go 1.24.0

require (
	git.in.zhihu.com/data/zlab-go v0.2.1-rc
	git.in.zhihu.com/go/base v1.4.4
	git.in.zhihu.com/go/base/telemetry/integrations/gorm v1.1.1
	git.in.zhihu.com/go/cafe v1.0.5
	git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift v0.3.102-0.20260716102348-51596360130e
	git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift v0.2.72
	git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift v0.1.19-0.20260527082328-f120e7944c6a
	git.in.zhihu.com/thrift-go/assigner_thrift v0.2.28
	git.in.zhihu.com/zrec/zag-driver v1.2.9
	git.in.zhihu.com/zrec/zrec-framework v1.4.27
	github.com/BurntSushi/toml v1.4.0
	github.com/gin-gonic/gin v1.10.0
	github.com/go-redis/redis/v8 v8.11.5
	github.com/goccy/go-json v0.10.2
	github.com/google/uuid v1.6.0
	github.com/gorilla/securecookie v1.1.2
	github.com/gorilla/websocket v1.4.2
	github.com/pkg/errors v0.9.1
	github.com/rs/zerolog v1.31.0
	github.com/sirupsen/logrus v1.9.3
	github.com/spf13/cobra v1.8.0
	github.com/spf13/viper v1.18.2
	github.com/xanzy/go-gitlab v0.113.0
	golang.org/x/mod v0.24.0
	google.golang.org/grpc v1.64.0
	google.golang.org/protobuf v1.34.1
	gopkg.in/yaml.v2 v2.4.0
	gorm.io/gorm v1.25.8
)

require (
	git.apache.org/thrift.git v0.0.0-20171203172758-327ebb6c2b6d
	git.in.zhihu.com/Security-Platform/go-protos v1.0.1
	git.in.zhihu.com/ad-engine/framework v0.0.60
	git.in.zhihu.com/ad-engine/turbo v1.2.76
	git.in.zhihu.com/ad-engine/zplus v0.0.24
	git.in.zhihu.com/data/zlab-proto v0.1.2
	git.in.zhihu.com/go/borm v0.2.45
	git.in.zhihu.com/go/box v1.7.4
	git.in.zhihu.com/go/utils v0.2.17
	git.in.zhihu.com/one-rpc-go/grpc-aisp_triton_inference v0.0.100
	git.in.zhihu.com/one-rpc-go/grpc-dmp_prod v0.3.31
	git.in.zhihu.com/one-rpc-go/grpc-dream-albert v0.0.0-20260305091317-b0d8417067fb
	git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor v0.3.6
	git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc v0.0.18
	git.in.zhihu.com/one-rpc-go/grpc-tag-core v0.0.38
	git.in.zhihu.com/one-rpc-go/grpc-task-test-service v0.0.0-20250602143632-ab1fd8ed1caf
	git.in.zhihu.com/one-rpc-go/grpc-user_behavior v0.0.118
	git.in.zhihu.com/one-rpc-go/grpc-user_core v0.0.62
	git.in.zhihu.com/one-rpc-go/grpc-zrec-feedback v0.0.14-0.20240618072153-f30f05211c9d
	git.in.zhihu.com/one-rpc-go/protobuf-zh_rta v2.0.2-0.20260602115847-9d9b9268084a+incompatible
	git.in.zhihu.com/one-rpc-go/thrift-adx_dsp v0.1.27-0.20251219060423-dc4f87c2a9a0
	git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api v0.0.5-0.20260608100836-995100759565
	git.in.zhihu.com/one-rpc-go/thrift-content-regulate-core v0.3.5
	git.in.zhihu.com/one-rpc-go/thrift-content_prod v0.0.36
	git.in.zhihu.com/one-rpc-go/thrift-deviced v0.3.19
	git.in.zhihu.com/one-rpc-go/thrift-dmp_app_thrift v0.0.1
	git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift v0.0.1
	git.in.zhihu.com/one-rpc-go/thrift-member_thrift v0.1.37-0.20251118055913-6ab3404b186f
	git.in.zhihu.com/one-rpc-go/thrift-moneta-plus v0.0.32
	git.in.zhihu.com/one-rpc-go/thrift-promotion-deliver-thrift v0.0.147
	git.in.zhihu.com/one-rpc-go/thrift-qa_go v0.1.38
	git.in.zhihu.com/one-rpc-go/thrift-topic-go v1.42.5
	git.in.zhihu.com/one-rpc-go/thrift-user_core v0.0.64
	git.in.zhihu.com/one-rpc-go/thrift-user_prod v0.1.3-0.20260408112827-3f19bdda196a
	git.in.zhihu.com/one-rpc-go/thrift-video-board v0.0.0-20260323030649-0cf9b66a1176
	git.in.zhihu.com/one-rpc-go/thrift-zhuanlan v0.5.46
	git.in.zhihu.com/pb-go/ad-proto v0.0.256-apigogov3
	git.in.zhihu.com/pb-go/feature-schema-proto v1.1.788-apigogov3
	git.in.zhihu.com/pb-go/search-proto v0.36.30-apigogov3
	git.in.zhihu.com/pb-go/zai-proto v3.2.12-apigogov3+incompatible
	git.in.zhihu.com/pb-go/zsearch-proto v0.0.85
	git.in.zhihu.com/thrift-go/ad_ctr_thrift v0.0.186
	git.in.zhihu.com/thrift-go/ad_ray_thrift v0.0.22
	git.in.zhihu.com/thrift-go/ad_smartaudit_thrift v0.0.6
	git.in.zhihu.com/thrift-go/comment_thrift v0.0.84
	git.in.zhihu.com/thrift-go/content_deliver_index_thrift v0.0.9
	git.in.zhihu.com/thrift-go/qa_go_thrift v0.1.17
	git.in.zhihu.com/thrift-go/search_feature_thrift v0.0.4
	git.in.zhihu.com/thrift-go/search_qu_thrift v0.2.65
	git.in.zhihu.com/thrift-go/search_rel_thrift v0.0.9
	git.in.zhihu.com/thrift-go/search_rescore_thrift v0.0.60
	git.in.zhihu.com/thrift-go/video_board_thrift v3.3.9+incompatible
	git.in.zhihu.com/thrift-go/za-proto v0.0.0-20200605073615-3de07783d95c
	git.in.zhihu.com/thrift-go/zai_pb_thrift v3.2.18+incompatible
	git.in.zhihu.com/thrift-go/zrecall_service_thrift v0.3.2
	git.in.zhihu.com/thrift-go/zticket_thrift v0.5.91
	git.in.zhihu.com/zrec/zfeature-client-go v0.0.6
	github.com/BobuSumisu/aho-corasick v1.0.4-0.20200716233729-2156ee403096
	github.com/Masterminds/semver v1.5.0
	github.com/RoaringBitmap/roaring v1.5.0
	github.com/alicebob/miniredis v2.5.0+incompatible
	github.com/apache/thrift v0.16.0
	github.com/bytedance/sonic v1.13.2
	github.com/chenyanchen/breaker v0.3.0
	github.com/chenyanchen/db v0.6.2
	github.com/coocood/freecache v1.2.4
	github.com/cornelk/hashmap v1.0.8
	github.com/deckarep/golang-set/v2 v2.6.0
	github.com/duke-git/lancet v1.3.0
	github.com/duke-git/lancet/v2 v2.3.5
	github.com/gogo/protobuf v1.3.2
	github.com/golang/protobuf v1.5.4
	github.com/google/go-querystring v1.1.0
	github.com/maypok86/otter v1.2.3
	github.com/maypok86/otter/v2 v2.3.0
	github.com/mitchellh/mapstructure v1.5.0
	github.com/panjf2000/ants/v2 v2.4.6
	github.com/patrickmn/go-cache v2.1.0+incompatible
	github.com/samber/lo v1.39.0
	github.com/satori/go.uuid v1.2.0
	github.com/spf13/cast v1.6.0
	github.com/stretchr/testify v1.11.1
	github.com/xeipuuv/gojsonschema v1.2.0
	go.uber.org/mock v0.3.0
	golang.org/x/crypto v0.38.0
	golang.org/x/exp v0.0.0-20240719175910-8a7402abbf56
	golang.org/x/sync v0.14.0
	golang.org/x/time v0.5.0
	golang.org/x/tools v0.33.0
	gonum.org/v1/gonum v0.11.0
	gopkg.in/yaml.v3 v3.0.1
	gorm.io/driver/mysql v1.5.6
)

require (
	git.in.zhihu.com/bit/squirrel v1.6.0 // indirect
	git.in.zhihu.com/go/logrus v1.0.2 // indirect
	git.in.zhihu.com/one-rpc-go/grpc-perception_prod v0.0.41 // indirect
	git.in.zhihu.com/one-rpc-go/thrift-zrec-framework v0.0.0-20230925094930-f63e1e402d38 // indirect
	git.in.zhihu.com/platform/tetris v0.6.1-0.20240204081630-7686e94c42da // indirect
	git.in.zhihu.com/thrift-go/search_detect_thrift v0.0.4 // indirect
	git.in.zhihu.com/thrift-go/search_ingress_thrift v0.0.4 // indirect
	git.in.zhihu.com/thrift-go/search_mixer_thrift v0.3.12 // indirect
	github.com/99designs/go-keychain v0.0.0-20191008050251-8e49817e8af4 // indirect
	github.com/99designs/keyring v1.2.2 // indirect
	github.com/AthenZ/athenz v1.10.39 // indirect
	github.com/Code-Hex/go-generics-cache v1.3.1 // indirect
	github.com/DataDog/datadog-go/v5 v5.5.0 // indirect
	github.com/DataDog/zstd v1.5.0 // indirect
	github.com/GUAIK-ORG/go-snowflake v0.0.0-20200116064823-220c4260e85f // indirect
	github.com/Masterminds/semver/v3 v3.2.0 // indirect
	github.com/Microsoft/go-winio v0.6.2 // indirect
	github.com/alicebob/gopher-json v0.0.0-20230218143504-906a9b012302 // indirect
	github.com/apache/pulsar-client-go v0.8.0 // indirect
	github.com/apache/pulsar-client-go/oauth2 v0.0.0-20220120090717-25e59572242e // indirect
	github.com/ardielle/ardielle-go v1.5.2 // indirect
	github.com/aws/aws-sdk-go v1.44.204 // indirect
	github.com/baidubce/bce-sdk-go v0.9.167 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/bits-and-blooms/bitset v1.8.0 // indirect
	github.com/blang/semver v3.6.1+incompatible // indirect
	github.com/bmhatfield/go-runtime-metrics v0.0.0-20160512180836-3af15b63454c // indirect
	github.com/bytedance/sonic/loader v0.2.4 // indirect
	github.com/cep21/circuit/v3 v3.2.0 // indirect
	github.com/certifi/gocertifi v0.0.0-20210507211836-431795d63e8d // indirect
	github.com/cespare/xxhash/v2 v2.2.0 // indirect
	github.com/chenyanchen/sync v0.5.1 // indirect
	github.com/cloudwego/base64x v0.1.5 // indirect
	github.com/danieljoos/wincred v1.2.1 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/deckarep/golang-set v1.8.0 // indirect
	github.com/dgrijalva/jwt-go v3.2.0+incompatible // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/dolthub/maphash v0.1.0 // indirect
	github.com/dvsekhvalnov/jose2go v1.6.0 // indirect
	github.com/eapache/go-resiliency v1.2.0 // indirect
	github.com/eapache/go-xerial-snappy v0.0.0-20180814174437-776d5712da21 // indirect
	github.com/eapache/queue v1.1.0 // indirect
	github.com/envoyproxy/protoc-gen-validate v1.0.4 // indirect
	github.com/faceair/sarama v1.27.3-0.20201026102015-6f053e317d37 // indirect
	github.com/fsnotify/fsnotify v1.7.0 // indirect
	github.com/gabriel-vasile/mimetype v1.4.3 // indirect
	github.com/gammazero/deque v0.2.1 // indirect
	github.com/getsentry/raven-go v0.2.0 // indirect
	github.com/gin-contrib/sse v0.1.0 // indirect
	github.com/go-chi/chi v4.1.2+incompatible // indirect
	github.com/go-chi/cors v1.2.0 // indirect
	github.com/go-chi/render v1.0.1 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/go-playground/validator/v10 v10.20.0 // indirect
	github.com/go-sql-driver/mysql v1.7.1 // indirect
	github.com/godbus/dbus v0.0.0-20190726142602-4481cbc300e2 // indirect
	github.com/gogf/gf v1.16.9 // indirect
	github.com/golang-jwt/jwt v3.2.2+incompatible // indirect
	github.com/golang/glog v1.2.0 // indirect
	github.com/golang/snappy v0.0.4 // indirect
	github.com/gomodule/redigo v2.0.0+incompatible // indirect
	github.com/gsterjov/go-libsecret v0.0.0-20161001094733-a6f4afe4910c // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.7 // indirect
	github.com/hashicorp/go-uuid v1.0.3 // indirect
	github.com/hashicorp/hcl v1.0.0 // indirect
	github.com/imroc/req v0.3.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/ipipdotnet/ipdb-go v1.3.3 // indirect
	github.com/jcmturner/gofork v1.0.0 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/juju/ratelimit v1.0.2 // indirect
	github.com/klauspost/compress v1.17.0 // indirect
	github.com/klauspost/cpuid/v2 v2.2.7 // indirect
	github.com/ks3sdklib/aws-sdk-go v1.2.9 // indirect
	github.com/lann/builder v0.0.0-20180802200727-47ae307949d0 // indirect
	github.com/lann/ps v0.0.0-20150810152359-62de8c46ede0 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	github.com/linkedin/goavro/v2 v2.9.8 // indirect
	github.com/magiconair/properties v1.8.7 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-sqlite3 v1.14.15 // indirect
	github.com/matttproud/golang_protobuf_extensions v1.0.1 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/mschoch/smat v0.2.0 // indirect
	github.com/mtibben/percent v0.2.1 // indirect
	github.com/natefinch/lumberjack v2.0.0+incompatible // indirect
	github.com/opentracing/opentracing-go v1.2.0 // indirect
	github.com/pelletier/go-toml/v2 v2.2.2 // indirect
	github.com/philchia/agollo/v4 v4.1.6-rc.1 // indirect
	github.com/pierrec/lz4 v2.5.2+incompatible // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/prometheus/client_golang v1.12.1 // indirect
	github.com/prometheus/client_model v0.4.0 // indirect
	github.com/prometheus/common v0.32.1 // indirect
	github.com/prometheus/procfs v0.7.3 // indirect
	github.com/rcrowley/go-metrics v0.0.0-20200313005456-10cdbea86bc0 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/rogpeppe/go-internal v1.12.0 // indirect
	github.com/sagikazarmark/locafero v0.4.0 // indirect
	github.com/sagikazarmark/slog-shim v0.1.0 // indirect
	github.com/sourcegraph/conc v0.3.0 // indirect
	github.com/spaolacci/murmur3 v1.1.0 // indirect
	github.com/spf13/afero v1.11.0 // indirect
	github.com/spf13/pflag v1.0.5 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/uber/jaeger-client-go v2.30.0+incompatible // indirect
	github.com/uber/jaeger-lib v2.4.1+incompatible // indirect
	github.com/ugorji/go/codec v1.2.12 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasttemplate v1.2.2 // indirect
	github.com/xeipuuv/gojsonpointer v0.0.0-20180127040702-4e3ac2762d5f // indirect
	github.com/xeipuuv/gojsonreference v0.0.0-20180127040603-bd5ef7bd5415 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.opentelemetry.io/otel v1.27.0 // indirect
	go.uber.org/atomic v1.11.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.24.0 // indirect
	golang.org/x/arch v0.8.0 // indirect
	golang.org/x/net v0.40.0 // indirect
	golang.org/x/oauth2 v0.18.0 // indirect
	golang.org/x/sys v0.33.0 // indirect
	golang.org/x/term v0.32.0 // indirect
	golang.org/x/text v0.25.0 // indirect
	google.golang.org/appengine v1.6.8 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240521202816-d264139d666e // indirect
	gopkg.in/alexcesaro/statsd.v2 v2.0.0 // indirect
	gopkg.in/ini.v1 v1.67.0 // indirect
	gopkg.in/jcmturner/aescts.v1 v1.0.1 // indirect
	gopkg.in/jcmturner/dnsutils.v1 v1.0.1 // indirect
	gopkg.in/jcmturner/gokrb5.v7 v7.5.0 // indirect
	gopkg.in/jcmturner/rpc.v1 v1.1.0 // indirect
	gopkg.in/natefinch/lumberjack.v2 v2.0.0 // indirect
	gorm.io/plugin/dbresolver v1.3.0 // indirect
)

replace (
	git.in.zhihu.com/go/box => git.in.zhihu.com/go/box v1.7.4
	git.in.zhihu.com/one-rpc-go/grpc-perception_prod => git.in.zhihu.com/pb-go/grpc-perception_prod v0.0.41-apigogov3 // indirect
	git.in.zhihu.com/one-rpc-go/grpc-tag-core => git.in.zhihu.com/pb-go/grpc-tag-core v0.1.13-apigogov3.0.20220713080100-076d458e0e71 // indirect
	git.in.zhihu.com/one-rpc-go/grpc-user_behavior => git.in.zhihu.com/pb-go/grpc-user_behavior v0.0.117-apigogov3 // indirect
	git.in.zhihu.com/one-rpc-go/grpc-user_core => git.in.zhihu.com/pb-go/grpc-user_core v0.0.41-0.20220426024744-6356670ce130
	github.com/apache/thrift => github.com/apache/thrift v0.12.0 // indirect
	github.com/gogo/protobuf => git.in.zhihu.com/zrec/gogofast_protobuf v0.0.2
)
