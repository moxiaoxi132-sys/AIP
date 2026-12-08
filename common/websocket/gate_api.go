package websocket

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	version "github.com/Tencent/AI-Infra-Guard/internal/options"
	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// 启动验证码（云端下发）+ 公告 + 更新通知
// 配置：云端 control.json 为真源，data/cloud_control.json 仅作兜底
// 锁定状态：data/gate_state.json（服务端按设备计数）
// ---------------------------------------------------------------------------

const (
	cloudControlPath = "data/cloud_control.json"
	gateStatePath    = "data/gate_state.json"
	gateHeaderDevice = "X-Device-Id"
	gateHeaderToken  = "X-Gate-Token"
	defaultGateCode  = "MX-8899-AIP"
	tokenTTL         = 24 * time.Hour // 授权一天一验：过期必须重新输安全码
)

type gateConfig struct {
	Enabled     bool     `json:"enabled"`
	Rev         int      `json:"rev"`
	Codes       []string `json:"codes"`
	MaxAttempts int      `json:"max_attempts"`
	LockMinutes int      `json:"lock_minutes"`
	Secret      string   `json:"secret"`
}

type announcementConfig struct {
	Enabled   bool   `json:"enabled"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Level     string `json:"level"`
	UpdatedAt string `json:"updated_at"`
}

type updateNoticeConfig struct {
	Enabled       bool   `json:"enabled"`
	LatestVersion string `json:"latest_version"`
	Notes         string `json:"notes"`
	URL           string `json:"url"`
	UpdatedAt     string `json:"updated_at"`
}

type cloudControl struct {
	ManifestURL    string   `json:"manifest_url"`
	ManifestURLs   []string `json:"manifest_urls"`
	RefreshSeconds int      `json:"refresh_seconds"`
	// DisableNotices 本地抑制开关：为 true 时不展示云端公告与更新通知（授权码不受影响）
	DisableNotices bool               `json:"disable_notices"`
	Gate           gateConfig         `json:"gate"`
	Announcement   announcementConfig `json:"announcement"`
	UpdateNotice   updateNoticeConfig `json:"update_notice"`
}

type gateDeviceState struct {
	Failures    int   `json:"failures"`
	LockedUntil int64 `json:"locked_until"`
}

type gateState struct {
	Devices map[string]gateDeviceState `json:"devices"`
}

var gateStateMu sync.Mutex

func defaultCloudControl() cloudControl {
	return cloudControl{
		ManifestURLs:   append([]string{}, defaultManifestURLs...),
		RefreshSeconds: manifestDefaultTTL,
		Gate: gateConfig{
			Enabled:     true,
			Rev:         1,
			Codes:       []string{defaultGateCode},
			MaxAttempts: 3,
			LockMinutes: 30,
			Secret:      "moxu-aip-gate-v2-1125",
		},
		Announcement: announcementConfig{Level: "info"},
	}
}

func loadGateState() gateState {
	st := gateState{Devices: map[string]gateDeviceState{}}
	raw, err := os.ReadFile(gateStatePath)
	if err == nil {
		_ = json.Unmarshal(raw, &st)
	}
	if st.Devices == nil {
		st.Devices = map[string]gateDeviceState{}
	}
	return st
}

func saveGateState(st gateState) {
	raw, _ := json.MarshalIndent(st, "", "  ")
	_ = os.MkdirAll("data", 0o755)
	_ = os.WriteFile(gateStatePath, raw, 0o644)
}

func deviceOf(c *gin.Context) string {
	d := strings.TrimSpace(c.GetHeader(gateHeaderDevice))
	if d == "" {
		// 无设备号时退化为来源地址，保证同一台机器仍共享锁定计数
		d = "ip-" + strings.ReplaceAll(c.ClientIP(), ":", "-")
	}
	if len(d) > 96 {
		d = d[:96]
	}
	return d
}

func signToken(device, secret string, exp int64, rev int) string {
	mac := hmac.New(sha256.New, []byte(secret))
	payload := fmt.Sprintf("%s|%d|%d", device, rev, exp)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(
		[]byte(fmt.Sprintf("%d|%d.%s", rev, exp, hex.EncodeToString(mac.Sum(nil)))))
}

func tokenValid(token, device, secret string, rev int) bool {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(token))
	if err != nil {
		return false
	}
	parts := strings.SplitN(string(raw), ".", 2)
	if len(parts) != 2 {
		return false
	}
	head := strings.SplitN(parts[0], "|", 2)
	if len(head) != 2 {
		return false
	}
	tokenRev, err := strconv.Atoi(head[0])
	if err != nil || tokenRev != rev {
		// 云端版本号变了 => 旧令牌一律失效，必须重新输码
		return false
	}
	exp, err := strconv.ParseInt(head[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%s|%d|%d", device, tokenRev, exp)))
	return hmac.Equal([]byte(parts[1]), []byte(hex.EncodeToString(mac.Sum(nil))))
}

func containsCode(codes []string, input string) bool {
	in := strings.TrimSpace(input)
	if in == "" {
		return false
	}
	for _, c := range codes {
		if strings.EqualFold(strings.TrimSpace(c), in) {
			return true
		}
	}
	return false
}

// HandleGateStatus 当前设备是否已解锁 / 是否锁定 / 剩余尝试
func HandleGateStatus(c *gin.Context) {
	cfg := effectiveControl()
	device := deviceOf(c)
	st := loadGateState().Devices[device]
	now := time.Now().Unix()

	locked := st.LockedUntil > now
	resp := gin.H{
		"status":             0,
		"gate_enabled":       cfg.Gate.Enabled,
		"locked":             locked,
		"locked_until":       st.LockedUntil,
		"lock_minutes":       cfg.Gate.LockMinutes,
		"gate_rev":           cfg.Gate.Rev,
		"max_attempts":       cfg.Gate.MaxAttempts,
		"remaining_attempts": maxInt(cfg.Gate.MaxAttempts-st.Failures, 0),
		"unlocked":           tokenValid(c.GetHeader(gateHeaderToken), device, cfg.Gate.Secret, cfg.Gate.Rev),
	}
	if locked {
		resp["remaining_seconds"] = st.LockedUntil - now
	}
	c.JSON(http.StatusOK, resp)
}

// HandleGateVerify 校验验证码（安全码来自云端），连续失败锁定
func HandleGateVerify(c *gin.Context) {
	var body struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": 1, "message": "参数解析失败"})
		return
	}
	cfg := effectiveControl()
	if !cfg.Gate.Enabled {
		c.JSON(http.StatusOK, gin.H{"status": 0, "unlocked": true, "token": "", "message": "gate disabled"})
		return
	}

	device := deviceOf(c)
	state := loadGateState()
	st := state.Devices[device]
	now := time.Now().Unix()

	if st.LockedUntil > now {
		c.JSON(http.StatusLocked, gin.H{
			"status":            1,
			"locked":            true,
			"locked_until":      st.LockedUntil,
			"remaining_seconds": st.LockedUntil - now,
			"message":           "验证码错误次数过多，已锁定",
		})
		return
	}

	if containsCode(cfg.Gate.Codes, body.Code) {
		st.Failures = 0
		st.LockedUntil = 0
		state.Devices[device] = st
		gateStateMu.Lock()
		saveGateState(state)
		gateStateMu.Unlock()

		exp := time.Now().Add(tokenTTL).Unix()
		c.JSON(http.StatusOK, gin.H{
			"status":     0,
			"unlocked":   true,
			"token":      signToken(device, cfg.Gate.Secret, exp, cfg.Gate.Rev),
			"expires_at": exp,
			"message":    "ok",
		})
		return
	}

	st.Failures++
	locked := false
	if st.Failures >= cfg.Gate.MaxAttempts {
		st.Failures = 0
		st.LockedUntil = time.Now().Add(time.Duration(cfg.Gate.LockMinutes) * time.Minute).Unix()
		locked = true
	}
	state.Devices[device] = st
	gateStateMu.Lock()
	saveGateState(state)
	gateStateMu.Unlock()

	if locked {
		c.JSON(http.StatusLocked, gin.H{
			"status":            1,
			"locked":            true,
			"locked_until":      st.LockedUntil,
			"remaining_seconds": st.LockedUntil - now,
			"message":           fmt.Sprintf("验证码错误 %d 次，已锁定 %d 分钟", cfg.Gate.MaxAttempts, cfg.Gate.LockMinutes),
		})
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{
		"status":             1,
		"unlocked":           false,
		"remaining_attempts": cfg.Gate.MaxAttempts - st.Failures,
		"message":            "验证码不正确",
	})
}

// HandleGetAnnouncement 公告（云端下发）
func HandleGetAnnouncement(c *gin.Context) {
	cfg := effectiveControl()
	c.JSON(http.StatusOK, gin.H{"status": 0, "data": cfg.Announcement})
}

// HandleGetUpdateNotice 更新通知（云端下发）
func HandleGetUpdateNotice(c *gin.Context) {
	cfg := effectiveControl()
	cur := version.GetVersion()
	need := false
	if cfg.UpdateNotice.Enabled && strings.TrimSpace(cfg.UpdateNotice.LatestVersion) != "" {
		need = compareVersionString(cur, cfg.UpdateNotice.LatestVersion)
	}
	c.JSON(http.StatusOK, gin.H{
		"status": 0,
		"data": gin.H{
			"enabled":         cfg.UpdateNotice.Enabled,
			"latest_version":  cfg.UpdateNotice.LatestVersion,
			"notes":           cfg.UpdateNotice.Notes,
			"url":             cfg.UpdateNotice.URL,
			"updated_at":      cfg.UpdateNotice.UpdatedAt,
			"current_version": cur,
			"update_required": need,
		},
	})
}

// HandleCloudStatus 只读诊断：云端清单是否可达（无管理能力、不提供改码）
func HandleCloudStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": 0, "data": cloudDiagnostics()})
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// compareVersionString 判断 latest 是否高于 current
func compareVersionString(current, latest string) bool {
	parse := func(v string) []int {
		v = strings.TrimPrefix(strings.TrimSpace(v), "v")
		v = strings.TrimPrefix(v, "V")
		parts := strings.Split(v, ".")
		out := make([]int, 0, len(parts))
		for _, p := range parts {
			n := 0
			for _, r := range p {
				if r < '0' || r > '9' {
					break
				}
				n = n*10 + int(r-'0')
			}
			out = append(out, n)
		}
		return out
	}
	a, b := parse(current), parse(latest)
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if y > x {
			return true
		}
		if y < x {
			return false
		}
	}
	return false
}
