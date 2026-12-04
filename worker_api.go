package videosys_starter

import (
	"log/slog"
	"time"

	goframeworkvideosys "github.com/kordar/goframework-videosys"
	"github.com/kordar/goresty"
)

type APIPollingWorker struct {
	feigns []*goresty.Feign
}

func NewAPIPollingWorker(feign ...*goresty.Feign) *APIPollingWorker {
	return &APIPollingWorker{feigns: feign}
}

func (A APIPollingWorker) Heartbeat(options *WorkerOption) {

	body := map[string]interface{}{
		"node_id":   options.NodeId,
		"node_host": options.NodeHost,
		"time":      time.Now().Format("2006-01-02 15:04:05"),
	}

	for _, feign := range A.feigns {
		fetchMethod := FetchMethod{}
		_, err := feign.Request().SetBody(body).SetResult(&fetchMethod).Get(options.HeartbeatUrl)
		if err != nil {
			slog.Warn("videosys heartbeat request failed", "url", options.HeartbeatUrl, "err", err)
			return
		}

		slog.Info("videosys heartbeat response", "response", fetchMethod)

		if fetchMethod.Name == "stop-job" {
			goframeworkvideosys.Stop(fetchMethod.JobId)
		}

		if fetchMethod.Name == "start-job" {
			_ = goframeworkvideosys.Start(fetchMethod.JobId)
		}
	}

}

func (A APIPollingWorker) JobInfo(options *WorkerOption) {
	list := goframeworkvideosys.ConfigList()
	for _, feign := range A.feigns {
		_, err := feign.Request().SetBody(list).Post(options.JobInfoUrl)
		if err != nil {
			slog.Warn("videosys job info request failed", "url", options.JobInfoUrl, "err", err)
			return
		}
	}
}
