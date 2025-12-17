package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	urlpkg "net/url"
	"strings"
	"time"

	"hermes/internal/config"
	"hermes/internal/device/smrx3"
)

// RestSynchronizer posts packets to an HTTP endpoint when enabled.
type RestSynchronizer struct {
	queue   *ObjectMessageQueue[smrx3.PacketData]
	cfg     *config.Manager
	client  *http.Client
	logger  *slog.Logger
	stats   *PacketStatistics
}

func NewRestSynchronizer(queue *ObjectMessageQueue[smrx3.PacketData], cfg *config.Manager, logger *slog.Logger) *RestSynchronizer {
	return &RestSynchronizer{
		queue:  queue,
		cfg:    cfg,
		client: &http.Client{Timeout: 5 * time.Second},
		logger: logger,
		stats:  NewPacketStatistics(120),
	}
}

func (r *RestSynchronizer) Run(ctx context.Context) {
	key := "Rest"
	ch := r.queue.Subscribe(key)
	r.logger.Info("rest synchronizer started")
	for {
		select {
		case <-ctx.Done():
			r.logger.Info("rest synchronizer stopped")
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			channels, err := r.cfg.GetCommChannels()
			if err != nil || !channels.Rest.Enabled {
				continue
			}
			endpointURL := ""
			if channels.Rest.BaseURL != "" {
				base := strings.TrimRight(channels.Rest.BaseURL, "/")
				endpoint := strings.TrimPrefix(channels.Rest.Endpoint, "/")
				if endpoint != "" {
					endpointURL = base + "/" + endpoint
				} else {
					endpointURL = base
				}
			} else {
				endpointURL = fmt.Sprintf("%s:%d/%s", channels.Rest.Address, channels.Rest.Port, strings.TrimPrefix(channels.Rest.Endpoint, "/"))
			}
			var req *http.Request
			if strings.Contains(strings.ToLower(channels.Rest.Endpoint), "datasensores") {
				now := time.Now()
				start := now.Add(-1 * time.Hour).Format("2006-01-02 15:04:05.000")
				end := now.Format("2006-01-02 15:04:05.000")
				form := urlpkg.Values{}
				form.Set("fecha_inicio", start)
				form.Set("fecha_termino", end)
				form.Set("Servicio", "0")
				req, _ = http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, strings.NewReader(form.Encode()))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
				req.Header.Set("X-Requested-With", "XMLHttpRequest")
			} else {
				payload, _ := json.Marshal(msg)
				req, _ = http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, bytes.NewReader(payload))
				req.Header.Set("Content-Type", "application/json")
			}

			if channels.Rest.AuthHeader != "" {
				req.Header.Set("Authorization", channels.Rest.AuthHeader)
			}
			if channels.Rest.CookieHeader != "" {
				req.Header.Set("Cookie", channels.Rest.CookieHeader)
			}
			resp, err := r.client.Do(req)
			if err != nil {
				r.logger.Warn("rest send failed", "url", endpointURL, "err", err)
				r.stats.AddUnknownError()
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				if strings.EqualFold(msg.State, "single") {
					mac := msg.Mac
					r.logger.Info("rest send ok", "url", endpointURL, "status", resp.StatusCode, "mac", mac)
				}
				r.stats.AddSuccessful()
				continue
			}
			r.logger.Warn("rest send non-2xx", "url", endpointURL, "status", resp.StatusCode, "body", string(body))
			r.stats.AddUnknownError()
		}
	}
}

func (r *RestSynchronizer) Period(totalMinutes int) PacketStatistic {
	return r.stats.ByPeriod(totalMinutes)
}

func (r *RestSynchronizer) Series(totalMinutes int) map[time.Time]PacketStatistic {
	return r.stats.ByMinute(totalMinutes)
}
