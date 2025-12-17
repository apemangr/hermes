package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"hermes/internal/config"
	"hermes/internal/device/smrx3"
)

// AzureSynchronizer is a lightweight stand-in that logs payloads instead of hitting Azure IoT Hub.
type AzureSynchronizer struct {
	queue  *ObjectMessageQueue[smrx3.PacketData]
	cfg    *config.Manager
	logger *slog.Logger
	stats  *PacketStatistics
	client *http.Client
	host   string
	device string
	key    string
	sasToken string
	sasExpiry time.Time
}

func NewAzureSynchronizer(queue *ObjectMessageQueue[smrx3.PacketData], cfg *config.Manager, logger *slog.Logger) *AzureSynchronizer {
	return &AzureSynchronizer{
		queue:  queue,
		cfg:    cfg,
		logger: logger,
		stats:  NewPacketStatistics(120),
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

func (a *AzureSynchronizer) Run(ctx context.Context) {
	key := "IotHub"
	ch := a.queue.Subscribe(key)
	a.logger.Info("azure synchronizer started")
	if err := a.initCredentials(); err != nil {
		a.logger.Warn("azure disabled: cannot parse connection string", "err", err)
	}
	for {
		select {
		case <-ctx.Done():
			a.logger.Info("azure synchronizer stopped")
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			channels, err := a.cfg.GetCommChannels()
			if err != nil || !channels.IotHub.Enabled {
				continue
			}
			if a.host == "" || a.device == "" || a.key == "" {
				if err := a.initCredentials(); err != nil {
					a.logger.Warn("azure disabled: cannot parse connection string", "err", err)
					continue
				}
			}
			if err := a.ensureToken(); err != nil {
				a.logger.Warn("azure token error", "err", err)
				continue
			}
			if err := a.send(ctx, msg); err != nil {
				a.logger.Warn("azure send failed", "err", err)
				a.stats.AddUnknownError()
				continue
			}
			a.stats.AddSuccessful()
		}
	}
}

func (a *AzureSynchronizer) Period(totalMinutes int) PacketStatistic {
	return a.stats.ByPeriod(totalMinutes)
}

func (a *AzureSynchronizer) Series(totalMinutes int) map[time.Time]PacketStatistic {
	return a.stats.ByMinute(totalMinutes)
}

func (a *AzureSynchronizer) initCredentials() error {
	channels, err := a.cfg.GetCommChannels()
	if err != nil {
		return err
	}
	cs := channels.IotHub.ConnectionString
	host, device, key, err := parseIotConnString(cs)
	if err != nil {
		return err
	}
	a.host, a.device, a.key = host, device, key
	a.sasToken = ""
	return nil
}

func parseIotConnString(cs string) (host, device, key string, err error) {
	parts := strings.Split(cs, ";")
	for _, p := range parts {
		if strings.HasPrefix(p, "HostName=") {
			host = strings.TrimPrefix(p, "HostName=")
		} else if strings.HasPrefix(p, "DeviceId=") {
			device = strings.TrimPrefix(p, "DeviceId=")
		} else if strings.HasPrefix(p, "SharedAccessKey=") {
			key = strings.TrimPrefix(p, "SharedAccessKey=")
		}
	}
	if host == "" || device == "" || key == "" {
		err = fmt.Errorf("invalid connection string")
	}
	return
}

func (a *AzureSynchronizer) ensureToken() error {
	if a.sasToken != "" && time.Now().Before(a.sasExpiry.Add(-5*time.Minute)) {
		return nil
	}
	resourceURI := fmt.Sprintf("%s/devices/%s", a.host, a.device)
	expiry := time.Now().Add(1 * time.Hour).Unix()
	stringToSign := fmt.Sprintf("%s\n%d", url.QueryEscape(strings.ToLower(resourceURI)), expiry)
	keyBytes, err := base64.StdEncoding.DecodeString(a.key)
	if err != nil {
		return err
	}
	h := hmac.New(sha256.New, keyBytes)
	h.Write([]byte(stringToSign))
	sig := url.QueryEscape(base64.StdEncoding.EncodeToString(h.Sum(nil)))
	a.sasToken = fmt.Sprintf("SharedAccessSignature sr=%s&sig=%s&se=%d", url.QueryEscape(strings.ToLower(resourceURI)), sig, expiry)
	a.sasExpiry = time.Unix(expiry, 0)
	return nil
}

func (a *AzureSynchronizer) send(ctx context.Context, msg smrx3.PacketData) error {
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	uri := fmt.Sprintf("https://%s/devices/%s/messages/events?api-version=2020-09-30", a.host, url.PathEscape(a.device))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uri, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", a.sasToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("status %d body %s", resp.StatusCode, string(body))
}
