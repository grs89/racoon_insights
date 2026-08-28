package config

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"racoon/backend/internal/db"
)

type AppConfig struct {
	SetupCompleted bool               `json:"setup_completed"`
	PollInterval   int                `json:"poll_interval_seconds"` // default 60
	RetentionDays  int                `json:"retention_days"`        // default 30
	Providers      map[string]ProvCfg `json:"providers"`
}

type ProvCfg struct {
	Enabled      bool     `json:"enabled"`
	PollInterval int      `json:"poll_interval_seconds,omitempty"`
	Regions      []string `json:"regions,omitempty"`
	Services     []string `json:"services,omitempty"`
}

var (
	currentConfig AppConfig
	configMutex   sync.RWMutex
)

func DefaultConfig() AppConfig {
	return AppConfig{
		SetupCompleted: false,
		PollInterval:   60,
		RetentionDays:  30,
		Providers: map[string]ProvCfg{
			"aws": {
				Enabled:  true,
				Regions:  []string{"us-east-1", "us-east-2", "us-west-1", "us-west-2", "eu-west-1", "eu-central-1", "ap-southeast-1", "ap-northeast-1", "sa-east-1"},
				Services: []string{"ec2", "s3", "rds", "lambda", "cloudfront", "dynamodb", "ecs", "eks", "sqs", "sns"},
			},
			"azure": {
				Enabled: true,
				Regions: []string{"eastus", "eastus2", "westus", "westeurope", "northeurope", "southeastasia", "brazilsouth"},
			},
			"github": {
				Enabled: true,
			},
			"gitlab": {
				Enabled: true,
			},
			"cloudflare": {
				Enabled: true,
			},
			"google": {
				Enabled: true,
				Regions: []string{"us-central1", "us-east1", "europe-west1", "asia-east1", "asia-southeast1"},
			},
		},
	}
}

func Load(ctx context.Context) (AppConfig, error) {
	configMutex.Lock()
	defer configMutex.Unlock()

	cfg := DefaultConfig()

	if db.Pool == nil {
		currentConfig = cfg
		return cfg, nil
	}

	var raw []byte
	err := db.Pool.QueryRow(ctx, "SELECT value FROM app_config WHERE key = 'main'").Scan(&raw)
	if err != nil {
		// Key doesn't exist yet, save default
		currentConfig = cfg
		return cfg, nil
	}

	if err := json.Unmarshal(raw, &cfg); err != nil {
		currentConfig = cfg
		return cfg, nil
	}

	currentConfig = cfg
	return cfg, nil
}

func Get() AppConfig {
	configMutex.RLock()
	defer configMutex.RUnlock()
	return currentConfig
}

func Save(ctx context.Context, cfg AppConfig) error {
	configMutex.Lock()
	defer configMutex.Unlock()

	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	_, err = db.Pool.Exec(ctx, `
		INSERT INTO app_config (key, value, updated_at) 
		VALUES ('main', $1, $2)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = EXCLUDED.updated_at
	`, data, time.Now())
	if err != nil {
		return err
	}

	currentConfig = cfg
	return nil
}

func IsSetupRequired() bool {
	configMutex.RLock()
	defer configMutex.RUnlock()
	return !currentConfig.SetupCompleted
}
