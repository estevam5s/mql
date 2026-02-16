package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Security SecurityConfig `json:"security"`
	Cluster  ClusterConfig  `json:"cluster"`
	Storage  StorageConfig  `json:"storage"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	Mode string `json:"mode"`
}

type DatabaseConfig struct {
	DefaultName string `json:"default_name"`
	DataDir    string `json:"data_dir"`
}

type SecurityConfig struct {
	EnableAuth   bool   `json:"enable_auth"`
	JWTSecret   string `json:"jwt_secret"`
	TLSEnabled  bool   `json:"tls_enabled"`
	TLSCertFile string `json:"tls_cert_file"`
	TLSKeyFile  string `json:"tls_key_file"`
}

type ClusterConfig struct {
	Enabled        bool     `json:"enabled"`
	NodeID         string   `json:"node_id"`
	JoinAddresses  []string `json:"join_addresses"`
	HeartbeatMs   int      `json:"heartbeat_ms"`
	ElectionMs    int      `json:"election_ms"`
}

type StorageConfig struct {
	MaxMemTableSize int64  `json:"max_memtable_size"`
	SSTableDir     string `json:"sstable_dir"`
	WALDir         string `json:"wal_dir"`
	CompactionMs  int    `json:"compaction_ms"`
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host: "localhost",
			Port: 7070,
			Mode: "standalone",
		},
		Database: DatabaseConfig{
			DefaultName: "mql",
			DataDir:     "./data",
		},
		Security: SecurityConfig{
			EnableAuth: false,
			JWTSecret:  "default-secret-change-in-production",
		},
		Cluster: ClusterConfig{
			Enabled:       false,
			HeartbeatMs:  50,
			ElectionMs:   150,
		},
		Storage: StorageConfig{
			MaxMemTableSize: 64 * 1024 * 1024,
			SSTableDir:      "sst",
			WALDir:          "wal",
			CompactionMs:   60000,
		},
	}
}

func LoadConfig(path string) (*Config, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %v", err)
	}

	return &cfg, nil
}

func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %v", err)
	}

	return os.WriteFile(path, data, 0644)
}
