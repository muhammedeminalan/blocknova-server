package main

import (
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(name string) string { return values[name] }
	}
	cfg, err := loadConfig(env(nil))
	if err != nil || cfg.addr != ":8080" || cfg.room.Duration != 120*time.Second || cfg.ipHeader != "" {
		t.Fatalf("varsayılanlar yanlış: %+v, %v", cfg, err)
	}
	cfg, err = loadConfig(env(map[string]string{"MATCH_SECONDS": "20", "TRUST_PROXY": "true", "MAX_ROOMS": "5"}))
	if err != nil || cfg.room.Duration != 20*time.Second || cfg.ipHeader != "X-Forwarded-For" || cfg.maxRooms != 5 {
		t.Fatalf("ayarlar okunmadı: %+v, %v", cfg, err)
	}
	cfg, err = loadConfig(env(map[string]string{"TRUST_PROXY": "cloudflare"}))
	if err != nil || cfg.ipHeader != "CF-Connecting-IP" {
		t.Errorf("Cloudflare ayarı okunmadı: %+v, %v", cfg, err)
	}
	for name, value := range map[string]string{"MAX_ROOMS": "0", "MATCH_SECONDS": "iki", "TRUST_PROXY": "evet"} {
		if _, err := loadConfig(env(map[string]string{name: value})); err == nil {
			t.Errorf("%s=%s kabul edildi", name, value)
		}
	}
}
