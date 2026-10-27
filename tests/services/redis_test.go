package services

import (
	"testing"

	"envidev/internal/services"
	"envidev/internal/services/redis"
)

func TestRedisServiceInterfaceCompiles(t *testing.T) {
	var _ services.Service = (*redis.Service)(nil)
}

func TestRedisStartRequiresBinary(t *testing.T) {
	svc := redis.New(redis.Config{DataDir: t.TempDir()})
	if err := svc.Start(); err == nil {
		t.Fatal("expected error")
	}
}
