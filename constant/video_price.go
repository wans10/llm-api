package constant

import "sync"

// VideoPriceRow 视频定价矩阵中的一行（一个输出分辨率档）。
// 倍率均相对基准档（480P/720P，不含视频输入）价格，即 实际单价/基准单价。
// 前端以 模型输入基准价 × 倍率 计算展示价格，从而自动继承全局货币/单位/充值折扣设置。
type VideoPriceRow struct {
	Resolution         string  `json:"resolution"`           // "480P/720P" | "1080P" | "4K"
	NoVideoMultiplier  float64 `json:"no_video_multiplier"`  // 不含视频输入
	HasVideoMultiplier float64 `json:"has_video_multiplier"` // 含视频输入
}

// VideoPriceTable 单个模型的完整视频定价矩阵。
type VideoPriceTable struct {
	Rows []VideoPriceRow `json:"rows"`
}

var (
	videoPriceRegistry     = map[string]VideoPriceTable{}
	videoPriceRegistryLock sync.RWMutex
)

// RegisterVideoPriceTable 由各视频渠道适配器在 init() 中调用，注册其分辨率定价矩阵。
func RegisterVideoPriceTable(modelName string, table VideoPriceTable) {
	videoPriceRegistryLock.Lock()
	defer videoPriceRegistryLock.Unlock()
	videoPriceRegistry[modelName] = table
}

// GetVideoPriceTable 供定价展示读取指定模型的分辨率定价矩阵。
func GetVideoPriceTable(modelName string) (VideoPriceTable, bool) {
	videoPriceRegistryLock.RLock()
	defer videoPriceRegistryLock.RUnlock()
	t, ok := videoPriceRegistry[modelName]
	return t, ok
}
