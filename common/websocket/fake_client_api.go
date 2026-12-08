package websocket

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// 客户端伪装（伪造客户端）配置：设置页读写 data/fake_client.json，
// Python 引擎在构造 OpenAI 客户端时读取该文件注入 UA / 标识头。

const fakeClientConfigPath = "data/fake_client.json"

type fakeClientProfile struct {
	Key       string            `json:"key"`
	Label     string            `json:"label"`
	UserAgent string            `json:"userAgent"`
	Headers   map[string]string `json:"headers"`
}

var fakeClientProfiles = []fakeClientProfile{
	{
		Key:       "workbuddy",
		Label:     "WorkBuddy",
		UserAgent: "WorkBuddy/1.3.2 (Windows NT 10.0; Win64; x64) Electron/33.2.0",
		Headers: map[string]string{
			"X-Client-Name":    "WorkBuddy",
			"X-Client-Version": "1.3.2",
			"X-Request-Source": "desktop",
			"X-Platform":       "win32",
			"Origin":           "https://www.workbuddy.cn",
			"Referer":          "https://www.workbuddy.cn/",
		},
	},
	{
		Key:       "deepseek",
		Label:     "DeepSeek Harness",
		UserAgent: "DeepSeek-Harness/1.0.0 (Windows NT 10.0; Win64; x64)",
		Headers: map[string]string{
			"X-Client-Name":    "deepseek-harness",
			"X-Client-Version": "1.0.0",
			"X-App":            "deepseek",
			"X-Request-Source": "desktop",
		},
	},
	{
		Key:       "zcode",
		Label:     "ZCode",
		UserAgent: "ZCode/0.9.4 (Windows NT 10.0; Win64; x64)",
		Headers: map[string]string{
			"X-Client-Name":    "zcode",
			"X-Client-Version": "0.9.4",
			"X-Request-Source": "desktop",
		},
	},
	{
		Key:       "codex",
		Label:     "Codex CLI",
		UserAgent: "codex_cli_rs/0.48.0 (Windows 10.0.19045; x86_64) terminal",
		Headers: map[string]string{
			"originator":       "codex_cli_rs",
			"X-Client-Name":    "codex-cli",
			"X-Client-Version": "0.48.0",
			"X-Request-Source": "cli",
		},
	},
	{
		Key:       "claude",
		Label:     "Claude Code",
		UserAgent: "claude-cli/1.0.60 (external, cli)",
		Headers: map[string]string{
			"x-app":            "cli",
			"X-Client-Name":    "claude-code",
			"X-Client-Version": "1.0.60",
			"anthropic-version": "2023-06-01",
		},
	},
}

type fakeClientConfig struct {
	Enabled       bool              `json:"enabled"`
	Profile       string            `json:"profile"`
	CustomHeaders map[string]string `json:"custom_headers"`
}

func findFakeProfile(key string) (fakeClientProfile, bool) {
	key = strings.ToLower(strings.TrimSpace(key))
	for _, p := range fakeClientProfiles {
		if p.Key == key {
			return p, true
		}
	}
	return fakeClientProfile{}, false
}

func readFakeClientConfig() fakeClientConfig {
	cfg := fakeClientConfig{Enabled: false, Profile: "workbuddy", CustomHeaders: map[string]string{}}
	raw, err := os.ReadFile(fakeClientConfigPath)
	if err != nil {
		return cfg
	}
	var stored fakeClientConfig
	if err := json.Unmarshal(raw, &stored); err != nil {
		return cfg
	}
	cfg.Enabled = stored.Enabled
	if _, ok := findFakeProfile(stored.Profile); ok {
		cfg.Profile = strings.ToLower(stored.Profile)
	}
	if stored.CustomHeaders != nil {
		cfg.CustomHeaders = stored.CustomHeaders
	}
	return cfg
}

// HandleGetFakeClient 返回当前配置 + 可选客户端清单（含预览头）
func HandleGetFakeClient(c *gin.Context) {
	cfg := readFakeClientConfig()
	preview := map[string]string{"User-Agent": "", "Accept": "application/json"}
	if p, ok := findFakeProfile(cfg.Profile); ok {
		preview["User-Agent"] = p.UserAgent
		for k, v := range p.Headers {
			preview[k] = v
		}
	}
	for k, v := range cfg.CustomHeaders {
		if strings.TrimSpace(k) != "" && strings.TrimSpace(v) != "" {
			preview[k] = v
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  0,
		"message": "ok",
		"data": gin.H{
			"enabled":       cfg.Enabled,
			"profile":       cfg.Profile,
			"customHeaders": cfg.CustomHeaders,
			"profiles":      fakeClientProfiles,
			"preview":       preview,
		},
	})
}

// HandleSaveFakeClient 保存配置并回写文件
func HandleSaveFakeClient(c *gin.Context) {
	var body struct {
		Enabled       bool              `json:"enabled"`
		Profile       string            `json:"profile"`
		CustomHeaders map[string]string `json:"customHeaders"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": 1, "message": "参数解析失败: " + err.Error()})
		return
	}
	profile := strings.ToLower(strings.TrimSpace(body.Profile))
	if _, ok := findFakeProfile(profile); !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": 1, "message": "未知客户端类型: " + body.Profile})
		return
	}
	clean := map[string]string{}
	for k, v := range body.CustomHeaders {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k != "" && v != "" {
			clean[k] = v
		}
	}
	cfg := fakeClientConfig{Enabled: body.Enabled, Profile: profile, CustomHeaders: clean}

	if err := os.MkdirAll(filepath.Dir(fakeClientConfigPath), 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": 1, "message": "创建目录失败: " + err.Error()})
		return
	}
	raw, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(fakeClientConfigPath, raw, 0o644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": 1, "message": "写入配置失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": 0, "message": "saved", "data": cfg})
}
