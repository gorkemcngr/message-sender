package shared

import (
	"fmt"
	"log"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Duration struct{ time.Duration }

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var s string
	if err := value.Decode(&s); err != nil {
		return err
	}
	dd, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	d.Duration = dd
	return nil
}

type Config struct {
	App      AppConfig      `yaml:"app"`
	DB       DBConfig       `yaml:"db"`
	Redis    RedisConfig    `yaml:"redis"`
	Webhook  WebhookConfig  `yaml:"webhook"`
	Schedule ScheduleConfig `yaml:"schedule"`
}

type AppConfig struct {
	Env  string `yaml:"env"`
	Port string `yaml:"port"`
}

type DBConfig struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	User           string `yaml:"user"`
	SSLMode        string `yaml:"sslmode"`
	MaxConnections int    `yaml:"maxConnections"`
	Name           string `yaml:"-"`
	Password       string `yaml:"-"`
	URL            string `yaml:"-"`
}

type RedisConfig struct {
	Addr     string   `yaml:"addr"`
	Password string   `yaml:"password"`
	DB       int      `yaml:"db"`
	TTL      Duration `yaml:"ttl"`
}

type WebhookConfig struct {
	URL     string   `yaml:"url"`
	AuthKey string   `yaml:"authKey"`
	Timeout Duration `yaml:"timeout"`
}

type ScheduleConfig struct {
	Interval Duration `yaml:"interval"`
}

type Secrets struct {
	DB SecretDB `yaml:"db"`
}

type SecretDB struct {
	Name     string `yaml:"name"`
	Password string `yaml:"password"`
}

func NewConfig() *Config {
	cfgPath := getEnv("CONFIG_PATH", "configs/config.yaml")
	secPath := getEnv("SECRET_PATH", "configs/secrets.yaml")

	cfg := readConfigYAML(cfgPath)
	secs := readSecretsYAML(secPath)
	cfg.DB.Name = secs.DB.Name
	cfg.DB.Password = secs.DB.Password

	if cfg.DB.Name == "" {
		log.Fatalf("❌ secrets: db.name boş olamaz (dosya: %s)", secPath)
	}
	if cfg.DB.Password == "" {
		log.Println("⚠️  secrets: db.password boş (parolasız bağlantı varsayılıyor)")
	}

	cfg.DB.URL = buildPostgresDSN(
		cfg.DB.User,
		cfg.DB.Password,
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Name,
		cfg.DB.SSLMode,
	)

	log.Printf("✅ Config loaded (env=%s, port=%s, db_host=%s, db_name=%s, user=%s)",
		cfg.App.Env, cfg.App.Port, cfg.DB.Host, cfg.DB.Name, cfg.DB.User)

	return cfg
}

func buildPostgresDSN(user, password, host string, port int, dbName, sslmode string) string {
	if sslmode == "" {
		sslmode = "disable"
	}
	if password == "" {
		return fmt.Sprintf("postgres://%s@%s:%d/%s?sslmode=%s", user, host, port, dbName, sslmode)
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s", user, password, host, port, dbName, sslmode)
}

func readConfigYAML(path string) *Config {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("❌ cannot read config file %s: %v", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("❌ cannot parse yaml %s: %v", path, err)
	}
	return &cfg
}

func readSecretsYAML(path string) *Secrets {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("❌ cannot read secrets file %s: %v", path, err)
	}
	var s Secrets
	if err := yaml.Unmarshal(data, &s); err != nil {
		log.Fatalf("❌ cannot parse secrets yaml %s: %v", path, err)
	}
	return &s
}

func getEnv(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}
