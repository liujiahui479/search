package ucrta

const UCRtaToken = "240051c9e5c82020"

const apolloKeyUCRtaConfig = "uc_rta_config"

const ucResponseCodeOK = 0

type UCRtaConfig struct {
	Channel string `json:"channel"`
	Secret  string `json:"secret"`

	AdvertiserTaskIDs map[string][]string `json:"advertiser_task_ids"`
}

const (
	TaskBroadReach = "ty_zhihu_pl_1479"

	TaskTargetedReactivation = "ty_zhihu_dx_1480"
)

var knownTasks = map[string]struct{}{
	TaskBroadReach:           {},
	TaskTargetedReactivation: {},
}

type UCRtaResponse struct {
	Code      int      `json:"code"`
	Msg       string   `json:"msg"`
	RequestID string   `json:"requestId"`
	Tasks     []string `json:"tasks"`
}
