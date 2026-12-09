package deliveryclient

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

const earthRadiusMeters = 6371000.0

// HaversineDistanceMeters computes the great-circle distance in meters between two GCJ-02/WGS-84 points.
func HaversineDistanceMeters(lat1, lng1, lat2, lng2 float64) int {
	if !ValidCoord(lat1, lng1) || !ValidCoord(lat2, lng2) {
		return 0
	}
	rad := math.Pi / 180.0
	dLat := (lat2 - lat1) * rad
	dLng := (lng2 - lng1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return int(math.Round(earthRadiusMeters * c))
}

func ValidCoord(lat, lng float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) {
		return false
	}
	if lat == 0 && lng == 0 {
		return false
	}
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

type cachedDistance struct {
	meters  int
	source  string
	expires time.Time
}

type cachedGeo struct {
	lat     float64
	lng     float64
	expires time.Time
}

// TencentLBSClient integrates with Tencent Location Service WebService API (GCJ-02)
// with automatic fallback to Haversine distance when unconfigured or unreachable.
type TencentLBSClient struct {
	apiBase    string
	key        string
	sk         string
	httpClient *http.Client

	mu       sync.RWMutex
	distCache map[string]cachedDistance
	geoCache  map[string]cachedGeo
}

func NewTencentLBSClient(apiBase, key, sk string, httpClient *http.Client) *TencentLBSClient {
	if strings.TrimSpace(apiBase) == "" {
		apiBase = "https://apis.map.qq.com"
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 6 * time.Second}
	}
	return &TencentLBSClient{
		apiBase:    strings.TrimRight(strings.TrimSpace(apiBase), "/"),
		key:        strings.TrimSpace(key),
		sk:         strings.TrimSpace(sk),
		httpClient: httpClient,
		distCache:  make(map[string]cachedDistance),
		geoCache:   make(map[string]cachedGeo),
	}
}

func (c *TencentLBSClient) Configured() bool {
	return c != nil && c.key != ""
}

// DistanceMeters calculates bicycling route distance via Tencent LBS Distance Matrix API,
// falling back cleanly to Haversine straight-line distance when unconfigured or on transient errors.
func (c *TencentLBSClient) DistanceMeters(ctx context.Context, fromLat, fromLng, toLat, toLng float64) (int, string) {
	if !ValidCoord(fromLat, fromLng) || !ValidCoord(toLat, toLng) {
		return 0, ""
	}
	fallback := HaversineDistanceMeters(fromLat, fromLng, toLat, toLng)
	if !c.Configured() {
		return fallback, "haversine"
	}

	cacheKey := fmt.Sprintf("%.5f,%.5f->%.5f,%.5f", fromLat, fromLng, toLat, toLng)
	now := time.Now()
	c.mu.RLock()
	if item, ok := c.distCache[cacheKey]; ok && now.Before(item.expires) {
		c.mu.RUnlock()
		return item.meters, item.source
	}
	c.mu.RUnlock()

	meters, err := c.fetchMatrixDistance(ctx, fromLat, fromLng, toLat, toLng)
	if err != nil || meters <= 0 {
		meters, err = c.fetchDirectionDistance(ctx, "/ws/direction/v1/ebicycling", fromLat, fromLng, toLat, toLng)
	}
	if err != nil || meters <= 0 {
		meters, err = c.fetchDirectionDistance(ctx, "/ws/direction/v1/bicycling", fromLat, fromLng, toLat, toLng)
	}
	if err != nil || meters <= 0 {
		return fallback, "haversine"
	}

	c.mu.Lock()
	c.distCache[cacheKey] = cachedDistance{meters: meters, source: "tencent_lbs", expires: now.Add(15 * time.Minute)}
	c.mu.Unlock()
	return meters, "tencent_lbs"
}

func (c *TencentLBSClient) fetchMatrixDistance(ctx context.Context, fromLat, fromLng, toLat, toLng float64) (int, error) {
	path := "/ws/distance/v1/matrix"
	params := map[string]string{
		"mode": "bicycling",
		"from": fmt.Sprintf("%.6f,%.6f", fromLat, fromLng),
		"to":   fmt.Sprintf("%.6f,%.6f", toLat, toLng),
		"key":  c.key,
	}
	reqURL := c.signedURL(path, params)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	var parsed struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Result  struct {
			Rows []struct {
				Elements []struct {
					Distance int `json:"distance"`
				} `json:"elements"`
			} `json:"rows"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0, err
	}
	if parsed.Status != 0 || len(parsed.Result.Rows) == 0 || len(parsed.Result.Rows[0].Elements) == 0 {
		return 0, fmt.Errorf("tencent lbs matrix status=%d message=%s", parsed.Status, parsed.Message)
	}
	return parsed.Result.Rows[0].Elements[0].Distance, nil
}

func (c *TencentLBSClient) fetchDirectionDistance(ctx context.Context, path string, fromLat, fromLng, toLat, toLng float64) (int, error) {
	params := map[string]string{
		"from": fmt.Sprintf("%.6f,%.6f", fromLat, fromLng),
		"to":   fmt.Sprintf("%.6f,%.6f", toLat, toLng),
		"key":  c.key,
	}
	reqURL := c.signedURL(path, params)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	var parsed struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Result  struct {
			Routes []struct {
				Distance int `json:"distance"`
			} `json:"routes"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0, err
	}
	if parsed.Status != 0 || len(parsed.Result.Routes) == 0 {
		return 0, fmt.Errorf("tencent lbs direction %s status=%d message=%s", path, parsed.Status, parsed.Message)
	}
	return parsed.Result.Routes[0].Distance, nil
}

// Geocode resolves a Chinese street address into GCJ-02 coordinates via Tencent LBS Geocoder API.
func (c *TencentLBSClient) Geocode(ctx context.Context, fullAddress string) (float64, float64, error) {
	addr := strings.TrimSpace(fullAddress)
	if addr == "" || !c.Configured() {
		return 0, 0, fmt.Errorf("tencent lbs geocoder unavailable")
	}
	now := time.Now()
	c.mu.RLock()
	if item, ok := c.geoCache[addr]; ok && now.Before(item.expires) {
		c.mu.RUnlock()
		return item.lat, item.lng, nil
	}
	c.mu.RUnlock()

	path := "/ws/geocoder/v1/"
	params := map[string]string{
		"address": addr,
		"key":     c.key,
	}
	reqURL := c.signedURL(path, params)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return 0, 0, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, 0, err
	}
	var parsed struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Result  struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0, 0, err
	}
	if parsed.Status != 0 || !ValidCoord(parsed.Result.Location.Lat, parsed.Result.Location.Lng) {
		return 0, 0, fmt.Errorf("tencent lbs geocode status=%d message=%s", parsed.Status, parsed.Message)
	}

	c.mu.Lock()
	c.geoCache[addr] = cachedGeo{
		lat:     parsed.Result.Location.Lat,
		lng:     parsed.Result.Location.Lng,
		expires: now.Add(24 * time.Hour),
	}
	c.mu.Unlock()
	return parsed.Result.Location.Lat, parsed.Result.Location.Lng, nil
}

// signedURL builds a Tencent LBS WebService URL, adding MD5 `sig` when SK is configured.
// Per Tencent LBS docs: sig = md5(path + "?" + sortedRawQuery + sk).
func (c *TencentLBSClient) signedURL(path string, params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var rawParts []string
	q := url.Values{}
	for _, k := range keys {
		rawParts = append(rawParts, k+"="+params[k])
		q.Set(k, params[k])
	}
	if c.sk != "" {
		raw := path + "?" + strings.Join(rawParts, "&") + c.sk
		sum := md5.Sum([]byte(raw))
		q.Set("sig", hex.EncodeToString(sum[:]))
	}
	return c.apiBase + path + "?" + q.Encode()
}
