package biz

// Connector IDs align with Coze Studio defaults (see coze types/consts).
const (
	ConnectorIDWebSDK = int64(999)
	ConnectorIDAPI    = int64(1024)
	// ConnectorIDCoze is the Coze platform channel (publish whitelist in Coze OSS).
	ConnectorIDCoze = int64(10000010)
)

// PublishConnectorCatalogEntry describes a publish channel exposed to the API.
type PublishConnectorCatalogEntry struct {
	ID            int64
	Type          string // api, sdk, ...
	Name          string
	Icon          string
	Description   string
}

// PublishConnectorCatalog is the allowed connector whitelist (Coze OSS parity).
// WeChat / Feishu channels are not in Coze publish whitelist; no connector Ent table in MindCore yet.
var PublishConnectorCatalog = []PublishConnectorCatalogEntry{
	{ID: ConnectorIDWebSDK, Type: "sdk", Name: "Chat SDK", Icon: "", Description: "Deploy via Web/Chat SDK"},
	{ID: ConnectorIDAPI, Type: "api", Name: "API", Icon: "", Description: "Publish via Open API"},
	{ID: ConnectorIDCoze, Type: "coze", Name: "Coze", Icon: "", Description: "Coze platform connector"},
}

// PublishConnectorIDWhitelist maps connector IDs allowed for publish.
var PublishConnectorIDWhitelist = map[int64]bool{
	ConnectorIDWebSDK: true,
	ConnectorIDAPI:    true,
	ConnectorIDCoze:   true,
}

// AgentPublishInfo tracks per-connector publish timestamps (Coze PublishInfo).
type AgentPublishInfo struct {
	AgentID                 int64            `json:"agent_id"`
	LastPublishTimeMS       int64            `json:"last_publish_time_ms"`
	ConnectorID2PublishTime map[int64]int64  `json:"connector_id_2_publish_time"`
	ConnectorType2Version   map[string]string `json:"connector_type_2_version,omitempty"`
}

const agentPublishInfoNamespace = "agent_publish_info"

// AgentPublishInfoNamespace is the kv_entries namespace for agent publish metadata.
func AgentPublishInfoNamespace() string {
	return agentPublishInfoNamespace
}
