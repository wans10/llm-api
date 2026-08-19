package system_setting

var ServerAddress = "http://localhost:3000"
var ApiServerAddress = ""
var WorkerUrl = ""
var WorkerValidKey = ""
var WorkerAllowHttpImageRequestEnabled = false

func EnableWorker() bool {
	return WorkerUrl != ""
}

// GetApiServerAddress returns ApiServerAddress if set, otherwise falls back to ServerAddress.
func GetApiServerAddress() string {
	if ApiServerAddress != "" {
		return ApiServerAddress
	}
	return ServerAddress
}
