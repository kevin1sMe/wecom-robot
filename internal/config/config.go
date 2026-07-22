package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Token          string
	EncodingAESKey string
	ReceiveID      string
	Port           string
	// LLM settings (OpenAI-compatible)
	LLMBaseURL string
	LLMAPIKey  string
	LLMModel   string
	// Optional: if nil, do not send temperature param (lets provider default)
	LLMTemperature *float64

	// MCP HTTP server (streamable-http) for fetching
	MCPHTTPURL  string // e.g., http://localhost:8080/mcp
	MCPToolName string // e.g., "http"
	// Optional bearer auth for MCP server
	MCPAuthToken string // env: MCP_AUTH_TOKEN (Authorization: Bearer <token>)

	// Readwise Reader
	ReadwiseToken string

	// Optional local cache for fetched HTML (testing convenience)
	ReaderCacheDir string // env: READER_CACHE_DIR (default .reader-cache)

	// Optional trace logs per URL processing (testing convenience)
	ReaderLogDir string // env: READER_LOG_DIR (default .reader-logs)

	// Optional Redis cache for fetched HTML/metadata
	RedisAddr       string // env: REDIS_ADDR (e.g., 127.0.0.1:6379 or redis://user:pass@host:6379/0)
	RedisPrefix     string // env: REDIS_PREFIX (default: wecom-robot)
	RedisTTLSeconds int    // env: REDIS_TTL_SECONDS (default: 86400)

	// WeCom active messaging (optional; enables post-save notification)
	WeComCorpSecret string // env: WECOM_CORP_SECRET
	WeComAgentID    int    // env: WECOM_AGENT_ID (default: 1000002)

	// Readwise save location: new|later|archive|feed (default: new)
	ReadwiseSaveLocation string // env: READWISE_SAVE_LOCATION

	// Optional API token for authenticating POST /url requests (Bearer token)
	APIToken string // env: API_TOKEN (if empty, no auth is enforced)
}

func FromEnv() (*Config, error) {
	cfg := &Config{
		Token:          os.Getenv("WECOM_TOKEN"),
		EncodingAESKey: os.Getenv("WECOM_ENCODING_AES_KEY"),
		ReceiveID:      os.Getenv("WECOM_RECEIVE_ID"),
		Port:           os.Getenv("PORT"),
		// Prefer LLM_*, but fall back to EXAMPLE_* for compatibility
		LLMBaseURL:           firstNonEmpty(os.Getenv("LLM_BASE_URL"), os.Getenv("EXAMPLE_BASE_URL")),
		LLMAPIKey:            firstNonEmpty(os.Getenv("LLM_API_KEY"), os.Getenv("EXAMPLE_API_KEY")),
		LLMModel:             firstNonEmpty(os.Getenv("LLM_MODEL"), os.Getenv("EXAMPLE_MODEL_NAME")),
		MCPHTTPURL:           os.Getenv("MCP_HTTP_URL"),
		MCPToolName:          os.Getenv("MCP_TOOL_NAME"),
		MCPAuthToken:         os.Getenv("MCP_AUTH_TOKEN"),
		ReadwiseToken:        os.Getenv("READWISE_API_TOKEN"),
		ReaderCacheDir:       os.Getenv("READER_CACHE_DIR"),
		ReaderLogDir:         os.Getenv("READER_LOG_DIR"),
		RedisAddr:            os.Getenv("REDIS_ADDR"),
		RedisPrefix:          os.Getenv("REDIS_PREFIX"),
		WeComCorpSecret:      os.Getenv("WECOM_CORP_SECRET"),
		ReadwiseSaveLocation: os.Getenv("READWISE_SAVE_LOCATION"),
		APIToken:             os.Getenv("API_TOKEN"),
	}
	// Optional temperature; if unset or invalid, keep nil to avoid sending the param
	if v := os.Getenv("LLM_TEMPERATURE"); v != "" {
		if f64, err := strconv.ParseFloat(v, 64); err == nil {
			cfg.LLMTemperature = &f64
		}
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.MCPToolName == "" {
		cfg.MCPToolName = "extract_article_from_url"
	}
	if cfg.ReaderCacheDir == "" {
		cfg.ReaderCacheDir = ".reader-cache"
	}
	if cfg.ReaderLogDir == "" {
		cfg.ReaderLogDir = ".reader-logs"
	}
	if cfg.RedisPrefix == "" {
		cfg.RedisPrefix = "wecom-robot"
	}
	if v := os.Getenv("WECOM_AGENT_ID"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.WeComAgentID = n
		}
	}
	if cfg.WeComAgentID == 0 {
		cfg.WeComAgentID = 1000002
	}
	switch cfg.ReadwiseSaveLocation {
	case "new", "later", "archive", "feed":
		// valid
	default:
		cfg.ReadwiseSaveLocation = "new"
	}
	// TTL default: 24h if not set or invalid
	if v := os.Getenv("REDIS_TTL_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.RedisTTLSeconds = n
		}
	}
	if cfg.RedisTTLSeconds == 0 {
		cfg.RedisTTLSeconds = 86400
	}
	if cfg.Token == "" || cfg.EncodingAESKey == "" {
		return nil, errors.New("必须设置 WECOM_TOKEN 与 WECOM_ENCODING_AES_KEY")
	}
	return cfg, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
