package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	PolarDB  PolarDBConfig  `yaml:"polardb"`
	OSS      OSSConfig      `yaml:"oss"`
	Archiver ArchiverConfig `yaml:"archiver"`
	Feishu   FeishuConfig   `yaml:"feishu"`
}

type ServerConfig struct {
	Port         int    `yaml:"port"`
	ReadTimeout  int    `yaml:"read_timeout_ms"`
	WriteTimeout int    `yaml:"write_timeout_ms"`
	Mode         string `yaml:"mode"`
}

type PolarDBConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	Database        string `yaml:"database"`
	SSLMode         string `yaml:"sslmode"`
	DSN             string `yaml:"dsn"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime_s"`
}

func (p PolarDBConfig) BuildDSN() (string, error) {
	if p.DSN != "" {
		return p.DSN, nil
	}
	if p.Host == "" || p.User == "" || p.Database == "" {
		return "", fmt.Errorf("missing required polardb fields: host, user, database")
	}
	port := 5432
	if p.Port > 0 {
		port = p.Port
	}
	q := make(url.Values)
	if p.SSLMode != "" {
		q.Set("sslmode", p.SSLMode)
	}
	u := &url.URL{
		Scheme:   "postgresql",
		Host:     p.Host + ":" + strconv.Itoa(port),
		Path:     "/" + p.Database,
		RawQuery: q.Encode(),
	}
	if p.Password != "" {
		u.User = url.UserPassword(p.User, p.Password)
	} else {
		u.User = url.User(p.User)
	}
	return u.String(), nil
}

type OSSConfig struct {
	Endpoint  string `yaml:"endpoint"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	Bucket    string `yaml:"bucket"`
	Prefix    string `yaml:"prefix"`
}

type ArchiverConfig struct {
	CPUSampleIntervalMs    int     `yaml:"cpu_sample_interval_ms"`
	CPUSpikeThreshold      float64 `yaml:"cpu_spike_threshold"`
	CPUSpikeDurationS      int     `yaml:"cpu_spike_duration_s"`
	CPUSustainedHighNotify int     `yaml:"cpu_sustained_high_notify_s"`
	BatchSize              int     `yaml:"batch_size"`
	CooldownS              int     `yaml:"cooldown_s"`
	HotQueryURL            string  `yaml:"hot_query_url"`
}

type FeishuConfig struct {
	WebhookURL string   `yaml:"webhook_url"`
	Secret     string   `yaml:"secret"`
	Mentions   []string `yaml:"mentions"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.PolarDB.DSN == "" {
		if _, err := cfg.PolarDB.BuildDSN(); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}
