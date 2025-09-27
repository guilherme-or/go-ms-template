package healthcheck

import (
	"go-ms-template/internal/config"
	"time"
)

var start = time.Now()

type HealthCheckStatus struct {
	Status     string `json:"status"`
	AppName    string `json:"app_name"`
	AppVersion string `json:"app_version"`
	StartedAt  string `json:"started_at"`
	Uptime     string `json:"uptime"`
}

func Status() HealthCheckStatus {
	return HealthCheckStatus{
		Status:     "OK",
		AppName:    config.G.App.Name,
		AppVersion: config.G.App.Version,
		StartedAt:  start.Format(time.RFC3339),
		Uptime:     time.Since(start).String(),
	}
}
