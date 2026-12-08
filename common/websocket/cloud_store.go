package websocket

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 云端调控：control.json 放在 GitHub 仓库，客户端按镜像顺序拉取。
// 改文件即改授权码 / 公告 / 更新通知，所有设备在刷新周期内自动生效。
// 客户端不提供任何管理入口。

const (
	cloudCachePath        = "data/cloud_manifest_cache.json"
	manifestFetchTimeout  = 4 * time.Second
	manifestDefaultTTL    = 60
	manifestMaxBodyLength = 1 << 20
	manifestRepoOwner     = "moxiaoxi132-sys"
	manifestRepoName      = "aip-updates"
	manifestBranch        = "gh-pages"
)

// 默认拉取顺序：GitHub Pages（提交后立即可读）→ ghproxy 镜像 → raw 直连
var defaultManifestURLs = []string{
	"https://" + manifestRepoOwner + ".github.io/" + manifestRepoName + "/control.json",
	"https://gh-proxy.com/https://raw.githubusercontent.com/" + manifestRepoOwner + "/" + manifestRepoName + "/" + manifestBranch + "/control.json",
	"https://cdn.jsdelivr.net/gh/" + manifestRepoOwner + "/" + manifestRepoName + "@" + manifestBranch + "/control.json",
	"https://ghproxy.net/https://raw.githubusercontent.com/" + manifestRepoOwner + "/" + manifestRepoName + "/" + manifestBranch + "/control.json",
	"https://raw.githubusercontent.com/" + manifestRepoOwner + "/" + manifestRepoName + "/" + manifestBranch + "/control.json",
}

// manifestGate 用指针区分「云端没写」与「云端显式设 false」
type manifestGate struct {
	Enabled     *bool    `json:"enabled"`
	Rev         *int     `json:"rev"`
	Codes       []string `json:"codes"`
	MaxAttempts *int     `json:"max_attempts"`
	LockMinutes *int     `json:"lock_minutes"`
}

type manifestPayload struct {
	Gate         *manifestGate       `json:"gate"`
	Announcement *announcementConfig `json:"announcement"`
	UpdateNotice *updateNoticeConfig `json:"update_notice"`
	UpdatedAt    string              `json:"updated_at"`
}

type manifestCacheFile struct {
	URL       string          `json:"url"`
	FetchedAt int64           `json:"fetched_at"`
	Raw       json.RawMessage `json:"raw"`
}

var (
	refreshOnce     sync.Once
	refreshing      bool
	lastAttempt     time.Time
	manifestMu      sync.Mutex
	manifestMem     *manifestPayload
	manifestMemURL  string
	manifestFetched time.Time
	manifestLastErr string
	manifestLastOK  string
	manifestGoodURL string
)

func loadLocalControl() cloudControl {
	cfg := defaultCloudControl()
	raw, err := os.ReadFile(cloudControlPath)
	if err != nil {
		cfg.ManifestURLs = append([]string{}, defaultManifestURLs...)
		return cfg
	}
	var stored cloudControl
	if err := json.Unmarshal(raw, &stored); err != nil {
		cfg.ManifestURLs = append([]string{}, defaultManifestURLs...)
		return cfg
	}
	if len(stored.ManifestURLs) == 0 {
		if strings.TrimSpace(stored.ManifestURL) != "" {
			stored.ManifestURLs = []string{strings.TrimSpace(stored.ManifestURL)}
		} else {
			stored.ManifestURLs = append([]string{}, defaultManifestURLs...)
		}
	}
	if stored.RefreshSeconds <= 0 {
		stored.RefreshSeconds = manifestDefaultTTL
	}
	if stored.Gate.MaxAttempts <= 0 {
		stored.Gate.MaxAttempts = 3
	}
	if stored.Gate.LockMinutes <= 0 {
		stored.Gate.LockMinutes = 30
	}
	if stored.Gate.Secret == "" {
		stored.Gate.Secret = "moxu-aip-gate-v2-1125"
	}
	if len(stored.Gate.Codes) == 0 {
		stored.Gate.Codes = []string{defaultGateCode}
	}
	if stored.Announcement.Level == "" {
		stored.Announcement.Level = "info"
	}
	return stored
}

func parseManifest(raw []byte) (*manifestPayload, error) {
	var m manifestPayload
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func readManifestCache(url string) *manifestPayload {
	raw, err := os.ReadFile(cloudCachePath)
	if err != nil {
		return nil
	}
	var cache manifestCacheFile
	if err := json.Unmarshal(raw, &cache); err != nil || len(cache.Raw) == 0 {
		return nil
	}
	// 缓存必须与请求地址一致，避免换地址后仍用旧清单
	if cache.URL != url {
		return nil
	}
	m, err := parseManifest(cache.Raw)
	if err != nil {
		return nil
	}
	return m
}

func writeManifestCache(url string, raw []byte) {
	payload, _ := json.MarshalIndent(manifestCacheFile{
		URL:       url,
		FetchedAt: time.Now().Unix(),
		Raw:       raw,
	}, "", "  ")
	_ = os.MkdirAll("data", 0o755)
	_ = os.WriteFile(cloudCachePath, payload, 0o644)
}

// fetchOne 拉单个地址；成功写入内存与磁盘缓存
func fetchOne(url string, ttl time.Duration) (*manifestPayload, error) {
	manifestMu.Lock()
	if manifestMem != nil && manifestMemURL == url && time.Since(manifestFetched) < ttl {
		m := manifestMem
		manifestMu.Unlock()
		return m, nil
	}
	manifestMu.Unlock()

	client := &http.Client{Timeout: manifestFetchTimeout}
	// 加时间戳绕开 raw/ghproxy 的 5 分钟 CDN 缓存；缓存键仍用去掉参数的地址
	reqURL := url
	if strings.Contains(reqURL, "?") {
		reqURL += "&t=" + strconv.FormatInt(time.Now().UnixNano(), 10)
	} else {
		reqURL += "?t=" + strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, manifestMaxBodyLength))
	if err != nil {
		return nil, err
	}
	m, err := parseManifest(body)
	if err != nil {
		return nil, err
	}

	manifestMu.Lock()
	manifestMem = m
	manifestMemURL = url
	manifestFetched = time.Now()
	manifestGoodURL = url
	manifestLastOK = time.Now().Format(time.RFC3339)
	manifestLastErr = ""
	manifestMu.Unlock()
	writeManifestCache(url, body)
	return m, nil
}

// fetchManifest 按镜像顺序尝试；全失败时回退到同地址缓存
func fetchManifest(urls []string, ttl time.Duration) *manifestPayload {
	var errs []string
	for _, u := range urls {
		if strings.TrimSpace(u) == "" {
			continue
		}
		m, err := fetchOne(strings.TrimSpace(u), ttl)
		if err == nil {
			return m
		}
		errs = append(errs, fmt.Sprintf("%s -> %v", u, err))
	}
	manifestMu.Lock()
	manifestLastErr = strings.Join(errs, " | ")
	manifestMu.Unlock()

	for _, u := range urls {
		if m := readManifestCache(strings.TrimSpace(u)); m != nil {
			return m
		}
	}
	manifestMu.Lock()
	defer manifestMu.Unlock()
	return manifestMem
}

// effectiveControl 本地兜底 + 云端清单合并后的最终配置
func effectiveControl() cloudControl {
	cfg := loadLocalControl()
	ttl := time.Duration(cfg.RefreshSeconds) * time.Second
	if ttl <= 0 {
		ttl = manifestDefaultTTL * time.Second
	}
	m := manifestSnapshot(cfg.ManifestURLs, ttl)
	if m == nil {
		return suppressNotices(cfg)
	}
	if m.Gate != nil {
		if m.Gate.Enabled != nil {
			cfg.Gate.Enabled = *m.Gate.Enabled
		}
		if m.Gate.Rev != nil && *m.Gate.Rev > 0 {
			cfg.Gate.Rev = *m.Gate.Rev
		}
		if len(m.Gate.Codes) > 0 {
			cfg.Gate.Codes = m.Gate.Codes
		}
		if m.Gate.MaxAttempts != nil && *m.Gate.MaxAttempts > 0 {
			cfg.Gate.MaxAttempts = *m.Gate.MaxAttempts
		}
		if m.Gate.LockMinutes != nil && *m.Gate.LockMinutes > 0 {
			cfg.Gate.LockMinutes = *m.Gate.LockMinutes
		}
	}
	if m.Announcement != nil {
		cfg.Announcement = *m.Announcement
	}
	if m.UpdateNotice != nil {
		cfg.UpdateNotice = *m.UpdateNotice
	}
	return suppressNotices(cfg)
}

// suppressNotices 本地开关优先：关闭时不展示公告与更新通知
func suppressNotices(cfg cloudControl) cloudControl {
	if cfg.DisableNotices {
		cfg.Announcement.Enabled = false
		cfg.UpdateNotice.Enabled = false
	}
	return cfg
}

func cloudDiagnostics() map[string]interface{} {
	cfg := loadLocalControl()
	// 触发一次后台刷新（不阻塞响应）
	triggerRefresh(cfg.ManifestURLs, 0)

	manifestMu.Lock()
	errText := manifestLastErr
	goodAt := manifestLastOK
	goodURL := manifestGoodURL
	manifestMu.Unlock()

	return map[string]interface{}{
		"manifest_urls":    cfg.ManifestURLs,
		"refresh_seconds":  cfg.RefreshSeconds,
		"last_error":       errText,
		"last_success":     goodAt,
		"active_url":       goodURL,
		"cache_file":       cloudCachePath,
		"remote_available": errText == "",
	}
}

// manifestSnapshot 只读内存/磁盘缓存；需要刷新时在后台跑，绝不阻塞调用方
func manifestSnapshot(urls []string, ttl time.Duration) *manifestPayload {
	manifestMu.Lock()
	mem := manifestMem
	fetched := manifestFetched
	manifestMu.Unlock()

	if mem != nil && time.Since(fetched) < ttl {
		return mem
	}
	triggerRefresh(urls, ttl)
	if mem != nil {
		return mem
	}
	for _, u := range urls {
		if m := readManifestCache(strings.TrimSpace(u)); m != nil {
			return m
		}
	}
	return nil
}

// triggerRefresh 后台刷新；同一时间只允许一个刷新任务，失败后 20 秒内不重试
func triggerRefresh(urls []string, ttl time.Duration) {
	refreshOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(time.Duration(manifestDefaultTTL) * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				refreshNow(urls, ttl)
			}
		}()
	})

	manifestMu.Lock()
	if refreshing || (!lastAttempt.IsZero() && time.Since(lastAttempt) < 20*time.Second) {
		manifestMu.Unlock()
		return
	}
	refreshing = true
	lastAttempt = time.Now()
	manifestMu.Unlock()

	go func() {
		refreshNow(urls, ttl)
		manifestMu.Lock()
		refreshing = false
		manifestMu.Unlock()
	}()
}

func refreshNow(urls []string, ttl time.Duration) {
	var errs []string
	for _, raw := range urls {
		u := strings.TrimSpace(raw)
		if u == "" {
			continue
		}
		m, err := fetchOne(u, ttl)
		if err == nil && m != nil {
			manifestMu.Lock()
			manifestLastErr = ""
			manifestMu.Unlock()
			return
		}
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s -> %v", u, err))
		}
	}
	manifestMu.Lock()
	manifestLastErr = strings.Join(errs, " | ")
	manifestMu.Unlock()
}
