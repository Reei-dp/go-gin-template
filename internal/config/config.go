// Package config loads application settings from config.ini and environment variables
// (mirroring the fastapi-template layout: POSTGRES_*, REDIS_*, etc.).
package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/ini.v1"
)

// HTTP holds Gin server options.
type HTTP struct {
	Host string
	Port int
	Mode string
}

// Postgres holds database connection and pool options.
type Postgres struct {
	Host     string
	Port     int
	Database string
	Username string
	Password string
	PoolMax  int32
	PoolMin  int32
}

// DSN is an alias for DatabaseURL (pgx, migrate, etc.).
func (p Postgres) DSN() string {
	return p.DatabaseURL()
}

// DatabaseURL returns a postgres URL with query-escaped credentials (safe for @, : in passwords; same idea as SQLAlchemy URL in Alembic).
func (p Postgres) DatabaseURL() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(p.Username, p.Password),
		Host:   fmt.Sprintf("%s:%d", p.Host, p.Port),
		Path:   "/" + p.Database,
	}
	q := url.Values{}
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()
	return u.String()
}

// Redis config.
type Redis struct {
	Host     string
	Port     int
	DB       int
	Password string
}

// Docs holds HTTP Basic credentials for the Swagger UI route.
type Docs struct {
	Username string
	Password string
}

// Config is the top-level app configuration.
type Config struct {
	HTTP   HTTP
	DB     Postgres
	Redis  Redis
	Docs   Docs
	IniDir string
}

// Load reads config.ini next to the working directory, then the executable directory, then "."
// Environment variables override: HTTP_HOST, HTTP_PORT, POSTGRES_*, REDIS_*, etc.
func Load() (*Config, error) {
	path, dir, err := findConfigFile()
	if err != nil {
		return nil, err
	}
	iniFile, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	get := func(s, k string) string {
		sect := iniFile.Section(s)
		if !sect.HasKey(k) {
			return ""
		}
		return strings.TrimSpace(sect.Key(k).String())
	}
	getInt := func(s, k string, def int) (int, error) {
		v := get(s, k)
		if v == "" {
			return def, nil
		}
		return strconv.Atoi(v)
	}
	getInt32 := func(s, k string, def int32) (int32, error) {
		n, err := getInt(s, k, int(def))
		if err != nil {
			return 0, err
		}
		return int32(n), nil
	}

	out := &Config{IniDir: dir}
	out.HTTP.Host = get("HTTP", "HOST")
	if v := os.Getenv("HTTP_HOST"); v != "" {
		out.HTTP.Host = v
	} else if v := os.Getenv("GIN_HOST"); v != "" {
		out.HTTP.Host = v
	}
	if out.HTTP.Host == "" {
		out.HTTP.Host = "0.0.0.0"
	}

	port, err := getInt("HTTP", "PORT", 8000)
	if err != nil {
		return nil, err
	}
	if v := os.Getenv("HTTP_PORT"); v != "" {
		port, err = strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("HTTP_PORT: %w", err)
		}
	} else if v := os.Getenv("APP_PORT"); v != "" {
		port, err = strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("APP_PORT: %w", err)
		}
	}
	out.HTTP.Port = port

	out.HTTP.Mode = get("HTTP", "MODE")
	if v := os.Getenv("GIN_MODE"); v != "" {
		out.HTTP.Mode = v
	}
	if out.HTTP.Mode == "" {
		out.HTTP.Mode = "release"
	}

	out.DB.Database = get("POSTGRES", "DATABASE_NAME")
	out.DB.Username = get("POSTGRES", "USERNAME")
	out.DB.Password = get("POSTGRES", "PASSWORD")

	if os.Getenv("POSTGRES_IP") != "" {
		out.DB.Host = os.Getenv("POSTGRES_IP")
	} else {
		out.DB.Host = get("POSTGRES", "IP")
	}
	if out.DB.Host == "" {
		out.DB.Host = "localhost"
	}

	dbPort, err := getInt("POSTGRES", "PORT", 5432)
	if err != nil {
		return nil, err
	}
	// In Docker, POSTGRES_IP is set; use internal port to reach the service on the bridge network.
	if os.Getenv("POSTGRES_IP") != "" {
		if v := os.Getenv("POSTGRES_INTERNAL_PORT"); v != "" {
			dbPort, err = strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("POSTGRES_INTERNAL_PORT: %w", err)
			}
		} else {
			dbPort = 5432
		}
	} else if v := os.Getenv("POSTGRES_PORT"); v != "" {
		dbPort, err = strconv.Atoi(v)
		if err != nil {
			return nil, err
		}
	}
	out.DB.Port = dbPort

	maxC, err := getInt32("POSTGRES", "DATABASE_POOL_MAX_CONNS", 20)
	if err != nil {
		return nil, err
	}
	out.DB.PoolMax = maxC
	minC, err := getInt32("POSTGRES", "DATABASE_POOL_MIN_CONNS", 0)
	if err != nil {
		return nil, err
	}
	out.DB.PoolMin = minC

	if os.Getenv("REDIS_HOST") != "" {
		out.Redis.Host = os.Getenv("REDIS_HOST")
	} else {
		out.Redis.Host = get("REDIS", "HOST")
	}
	if out.Redis.Host == "" {
		out.Redis.Host = "localhost"
	}

	redisPort, err := getInt("REDIS", "PORT", 6379)
	if err != nil {
		return nil, err
	}
	if os.Getenv("REDIS_HOST") != "" {
		if v := os.Getenv("REDIS_INTERNAL_PORT"); v != "" {
			redisPort, err = strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("REDIS_INTERNAL_PORT: %w", err)
			}
		} else {
			redisPort = 6379
		}
	}
	out.Redis.Port = redisPort

	redisDB, err := getInt("REDIS", "DB", 0)
	if err != nil {
		return nil, err
	}
	out.Redis.DB = redisDB
	out.Redis.Password = get("REDIS", "PASSWORD")
	if p := os.Getenv("REDIS_PASSWORD"); p != "" {
		out.Redis.Password = p
	}

	out.Docs.Username = get("DOCS", "USERNAME")
	if out.Docs.Username == "" {
		out.Docs.Username = "admin"
	}
	out.Docs.Password = get("DOCS", "PASSWORD")
	if out.Docs.Password == "" {
		out.Docs.Password = "change_me"
	}
	if u := os.Getenv("DOCS_USERNAME"); u != "" {
		out.Docs.Username = u
	}
	if p := os.Getenv("DOCS_PASSWORD"); p != "" {
		out.Docs.Password = p
	}

	return out, nil
}

func findConfigFile() (path string, dir string, err error) {
	name := "config.ini"
	if v := os.Getenv("CONFIG_INI"); v != "" {
		abs, e := filepath.Abs(v)
		if e != nil {
			return "", "", e
		}
		if _, e := os.Stat(abs); e != nil {
			return "", "", fmt.Errorf("CONFIG_INI not found: %w", e)
		}
		return abs, filepath.Dir(abs), nil
	}
	candidates := []string{
		name,
		filepath.Join("..", name),
	}
	if exe, e := os.Executable(); e == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(exeDir, name))
	}
	for _, c := range candidates {
		abs, e := filepath.Abs(c)
		if e != nil {
			continue
		}
		if st, e := os.Stat(abs); e == nil && !st.IsDir() {
			return abs, filepath.Dir(abs), nil
		}
	}
	return "", "", fmt.Errorf("config.ini not found; place it in the project root or set CONFIG_INI")
}
