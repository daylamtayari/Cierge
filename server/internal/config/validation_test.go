package config

import (
	"context"
	"errors"
	"testing"

	"github.com/daylamtayari/cierge/reservation"
	"github.com/daylamtayari/cierge/server/cloud"
	"github.com/google/uuid"
)

// stubProvider backs two test-only providers: one that needs no configuration
// (like the local provider) and one that does (like the AWS provider).
type stubProvider struct{}

func (stubProvider) ScheduleJob(context.Context, reservation.Event) error { return nil }
func (stubProvider) UpdateJobCredentials(context.Context, uuid.UUID, string) error {
	return nil
}
func (stubProvider) CancelJob(context.Context, uuid.UUID) error          { return nil }
func (stubProvider) EncryptData(context.Context, string) (string, error) { return "", nil }
func (stubProvider) DecryptData(context.Context, string) (string, error) { return "", nil }

var errNeedsKey = errors.New("key is required")

func init() {
	_ = cloud.Register("test-noconfig",
		func(map[string]any) (cloud.Provider, error) { return stubProvider{}, nil },
		func(map[string]any, bool) error { return nil })
	_ = cloud.Register("test-needsconfig",
		func(map[string]any) (cloud.Provider, error) { return stubProvider{}, nil },
		func(cfg map[string]any, _ bool) error {
			if _, ok := cfg["key"]; !ok {
				return errNeedsKey
			}
			return nil
		})
}

func validConfig(provider string, cloudCfg map[string]any) *Config {
	return &Config{
		Environment: EnvironmentDev,
		Server:      Server{Host: "localhost", Port: 8080},
		Database:    Database{Host: "localhost", Port: 5432, User: "cierge", Database: "cierge"},
		Auth:        Auth{Method: AuthMethodLocal},
		Cloud:       Cloud{Provider: provider, Config: cloudCfg},
	}
}

func TestValidateAllowsEmptyCloudConfigWhenProviderNeedsNone(t *testing.T) {
	for name, cloudCfg := range map[string]map[string]any{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			if err := validConfig("test-noconfig", cloudCfg).Validate(); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestValidateStillRejectsMissingConfigForProviderThatNeedsIt(t *testing.T) {
	err := validConfig("test-needsconfig", nil).Validate()
	if err == nil {
		t.Fatal("expected a validation error, got nil")
	}
}
