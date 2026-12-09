package deliveryclient

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"fruitmall/internal/domain"
)

type Kuaidi100TrackResult struct {
	State  string
	Status string
	Traces []domain.DeliveryEvent
	Synced time.Time
}

type cachedTrack struct {
	result  Kuaidi100TrackResult
	expires time.Time
}

// Kuaidi100Client implements Kuaidi100 real-time express query API (/poll/query.do).
type Kuaidi100Client struct {
	apiBase    string
	key        string
	customer   string
	httpClient *http.Client

	mu    sync.RWMutex
	cache map[string]cachedTrack
}

func NewKuaidi100Client(apiBase, key, customer string, httpClient *http.Client) *Kuaidi100Client {
	if strings.TrimSpace(apiBase) == "" {
		apiBase = "https://poll.kuaidi100.com"
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 8 * time.Second}
	}
	return &Kuaidi100Client{
		apiBase:    strings.TrimRight(strings.TrimSpace(apiBase), "/"),
		key:        strings.TrimSpace(key),
		customer:   strings.TrimSpace(customer),
		httpClient: httpClient,
		cache:      make(map[string]cachedTrack),
	}
}

func (c *Kuaidi100Client) Configured() bool {
	return c != nil && c.key != "" && c.customer != ""
}

// Sign computes the Kuaidi100 request signature: uppercase hex MD5(param + key + customer).
func (c *Kuaidi100Client) Sign(paramJSON string) string {
	sum := md5.Sum([]byte(paramJSON + c.key + c.customer))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// Query fetches real-time express tracking events for (carrierCode, trackingNo),
// using a 5-minute in-memory cache unless forceRefresh is true.
func (c *Kuaidi100Client) Query(ctx context.Context, carrierCode, trackingNo, phone string, forceRefresh bool) (Kuaidi100TrackResult, error) {
	if !c.Configured() {
		return Kuaidi100TrackResult{}, fmt.Errorf("kuaidi100 not configured")
	}
	com := strings.ToLower(strings.TrimSpace(carrierCode))
	num := strings.TrimSpace(trackingNo)
	if com == "" || num == "" {
		return Kuaidi100TrackResult{}, fmt.Errorf("missing carrier code or tracking number")
	}

	cacheKey := com + ":" + num
	now := time.Now()
	if !forceRefresh {
		c.mu.RLock()
		if item, ok := c.cache[cacheKey]; ok && now.Before(item.expires) {
			c.mu.RUnlock()
			return item.result, nil
		}
		c.mu.RUnlock()
	}

	paramObj := map[string]string{
		"com":      com,
		"num":      num,
		"resultv2": "4",
	}
	if p := strings.TrimSpace(phone); p != "" {
		paramObj["phone"] = p
	}
	paramBytes, err := json.Marshal(paramObj)
	if err != nil {
		return Kuaidi100TrackResult{}, err
	}
	paramStr := string(paramBytes)
	form := url.Values{}
	form.Set("customer", c.customer)
	form.Set("sign", c.Sign(paramStr))
	form.Set("param", paramStr)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiBase+"/poll/query.do", strings.NewReader(form.Encode()))
	if err != nil {
		return Kuaidi100TrackResult{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Kuaidi100TrackResult{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return Kuaidi100TrackResult{}, err
	}
	var parsed struct {
		Message    string `json:"message"`
		State      string `json:"state"`
		Status     string `json:"status"`
		ReturnCode string `json:"returnCode"`
		Result     *bool  `json:"result"`
		Data       []struct {
			Time     string `json:"time"`
			FTime    string `json:"ftime"`
			Context  string `json:"context"`
			AreaName string `json:"areaName"`
			Status   string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Kuaidi100TrackResult{}, fmt.Errorf("decode kuaidi100 response: %w", err)
	}
	if parsed.Result != nil && !*parsed.Result {
		return Kuaidi100TrackResult{}, fmt.Errorf("kuaidi100 error (%s): %s", parsed.ReturnCode, parsed.Message)
	}
	if parsed.Status != "" && parsed.Status != "200" {
		return Kuaidi100TrackResult{}, fmt.Errorf("kuaidi100 status %s: %s", parsed.Status, parsed.Message)
	}

	mappedStatus := mapKuaidi100State(parsed.State)
	traces := make([]domain.DeliveryEvent, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		tsStr := strings.TrimSpace(row.FTime)
		if tsStr == "" {
			tsStr = strings.TrimSpace(row.Time)
		}
		ts := now
		if t, parseErr := time.ParseInLocation("2006-01-02 15:04:05", tsStr, domain.CSTZone); parseErr == nil {
			ts = t
		}
		title := strings.TrimSpace(row.Status)
		if title == "" {
			title = "物流更新"
		}
		traces = append(traces, domain.DeliveryEvent{
			Time:     ts,
			Status:   mappedStatus,
			Title:    title,
			Detail:   strings.TrimSpace(row.Context),
			Location: strings.TrimSpace(row.AreaName),
		})
	}

	res := Kuaidi100TrackResult{
		State:  parsed.State,
		Status: mappedStatus,
		Traces: traces,
		Synced: now,
	}
	c.mu.Lock()
	c.cache[cacheKey] = cachedTrack{result: res, expires: now.Add(5 * time.Minute)}
	c.mu.Unlock()
	return res, nil
}

func mapKuaidi100State(state string) string {
	switch strings.TrimSpace(state) {
	case "1":
		return domain.DeliveryStatusPickedUp
	case "3":
		return domain.DeliveryStatusDelivered
	case "4", "6":
		return domain.DeliveryStatusCancelled
	case "0", "2", "5", "7":
		return domain.DeliveryStatusDelivering
	default:
		return domain.DeliveryStatusDelivering
	}
}
