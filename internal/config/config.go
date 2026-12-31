// Package config reads and validates the updater configuration from the
// environment.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultCheckURL is the IP check service used when CHECK_URL is unset.
	DefaultCheckURL      = "https://whatismyip.akamai.com/"
	defaultCheckInterval = 5 * time.Minute
	// minTTL is the lowest TTL the updater sends; smaller values are raised,
	// as the original shell script did.
	minTTL = 600
)

// Config is the validated configuration read from the environment.
type Config struct {
	PAT           string
	Domain        string
	Name          string
	Type          string
	TTL           int
	CheckURL      string
	CheckInterval time.Duration
	SuccessExec   string
	FailedExec    string
}

// Load reads the configuration through getenv. It returns warnings for
// non-fatal problems, to be logged once.
func Load(getenv func(string) string) (Config, []string, error) {
	var cfg Config
	var warnings []string
	get := func(name string) string { return strings.TrimSpace(getenv(name)) }

	cfg.PAT = get("GODADDY_PAT")
	legacy := get("GODADDY_KEY") != "" || get("GODADDY_SECRET") != ""
	if cfg.PAT == "" {
		if legacy {
			return cfg, nil, errors.New("GODADDY_KEY and GODADDY_SECRET are no longer supported; set GODADDY_PAT to a personal access token")
		}
		return cfg, nil, errors.New("set GODADDY_PAT to a GoDaddy personal access token")
	}
	if legacy {
		warnings = append(warnings, "GODADDY_KEY and GODADDY_SECRET are ignored; remove them")
	}

	cfg.Domain = get("DOMAIN")
	if cfg.Domain == "" {
		return cfg, nil, errors.New("DOMAIN is required")
	}
	cfg.Name = valueOr(get("NAME"), "@")
	cfg.Type = strings.ToUpper(valueOr(get("TYPE"), "A"))
	if cfg.Type != "A" {
		return cfg, nil, fmt.Errorf("TYPE %q is not supported: only A records (IPv4) are", cfg.Type)
	}

	cfg.TTL = minTTL
	if v := get("TTL"); v != "" {
		ttl, err := strconv.Atoi(v)
		if err != nil {
			return cfg, nil, fmt.Errorf("TTL must be a number of seconds, got %q", v)
		}
		if ttl > 86400 {
			return cfg, nil, errors.New("TTL cannot exceed 86400 seconds")
		}
		if ttl < minTTL {
			warnings = append(warnings, fmt.Sprintf("TTL %d is below %d seconds; using %d", ttl, minTTL, minTTL))
			ttl = minTTL
		}
		cfg.TTL = ttl
	}

	cfg.CheckURL = valueOr(get("CHECK_URL"), DefaultCheckURL)
	if !strings.Contains(cfg.CheckURL, "://") {
		// curl, which the original script used, treats a bare host as http.
		cfg.CheckURL = "http://" + cfg.CheckURL
	}
	u, err := url.Parse(cfg.CheckURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return cfg, nil, fmt.Errorf("CHECK_URL must be an http or https URL, got %q", cfg.CheckURL)
	}
	if u.Scheme == "http" {
		warnings = append(warnings, "CHECK_URL uses plain HTTP, so the reported public IP can be tampered with in transit; prefer an https URL")
	}

	interval := get("CHECK_INTERVAL")
	if get("CRON_TIME") != "" {
		if interval == "" {
			return cfg, nil, errors.New("CRON_TIME is no longer supported; set CHECK_INTERVAL instead (for example 5m)")
		}
		warnings = append(warnings, "CHECK_INTERVAL is set, so CRON_TIME is ignored")
	}
	cfg.CheckInterval = defaultCheckInterval
	if interval != "" {
		d, err := time.ParseDuration(interval)
		if err != nil || d <= 0 {
			return cfg, nil, fmt.Errorf("CHECK_INTERVAL must be a positive duration such as 5m, got %q", interval)
		}
		cfg.CheckInterval = d
	}

	// Hooks are shell commands: keep them verbatim.
	cfg.SuccessExec = getenv("SUCCESS_EXEC")
	cfg.FailedExec = getenv("FAILED_EXEC")
	return cfg, warnings, nil
}

func valueOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
