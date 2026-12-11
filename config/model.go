package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App             string         `mapstructure:"app"`
	AppVer          string         `mapstructure:"app_version"`
	Env             string         `mapstructure:"env"`
	PasswordSecret  string         `mapstructure:"password_secret"`
	SignatureSecret string         `mapstructure:"signature_secret"`
	Http            HttpConfig     `mapstructure:"http"`
	Log             LogConfig      `mapstructure:"log"`
	Database        DatabaseConfig `mapstructure:"database"`
	Redis           RedisConfig    `mapstructure:"redis"`
	JWT             JWTConfig      `mapstructure:"jwt"`
	BasicAuths      string         `mapstructure:"basic_auths"`
	InternalApiKey  string         `mapstructure:"internal_api_key"`
}

func (c *Config) GetAppName() string {
	return c.App + "-" + c.Env
}

type HttpConfig struct {
	Port         int `mapstructure:"port"`
	WriteTimeout int `mapstructure:"write_timeout"`
	ReadTimeout  int `mapstructure:"read_timeout"`
}

type LogConfig struct {
	FileLocation    string `mapstructure:"file_location"`
	FileTDRLocation string `mapstructure:"file_tdr_location"`
	FileMaxSize     int    `mapstructure:"file_max_size"`
	FileMaxBackup   int    `mapstructure:"file_max_backup"`
	FileMaxAge      int    `mapstructure:"file_max_age"`
	Stdout          bool   `mapstructure:"stdout"`
}

type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	Name            string `mapstructure:"name"`
	Port            string `mapstructure:"port"`
	SSLMode         string `mapstructure:"ssl_mode"`
	MaxIdleConn     int    `mapstructure:"max_idle_conn"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
	MaxOpenConn     int    `mapstructure:"max_open_conn"`
	AutoMigrate     bool   `mapstructure:"auto_migrate"`
}

type RedisConfig struct {
	Mode           string        `mapstructure:"mode"`
	Address        string        `mapstructure:"address"`
	Port           int           `mapstructure:"port"`
	Password       string        `mapstructure:"password"`
	InviteExpire   time.Duration `mapstructure:"invite_expire"`
	RegisterExpire time.Duration `mapstructure:"register_expire"`
}

type JWTConfig struct {
	Secret             string        `mapstructure:"secret"`
	AccessTokenExpire  time.Duration `mapstructure:"access_token_expire"`
	RefreshTokenExpire time.Duration `mapstructure:"refresh_token_expire"`
	DefaultTimezone    string        `mapstructure:"default_timezone"`
}

type OAuthConfig struct {
	ClientID      string        `mapstructure:"client_id"`
	ClientSecret  string        `mapstructure:"client_secret"`
	RedirectURL   string        `mapstructure:"redirect_url"`
	StateDuration time.Duration `mapstructure:"state_duration"`
}

func (c *Config) LoadConfig(path string) {
	viper.AddConfigPath(".")
	viper.SetConfigName(path)
	viper.SetConfigType("yaml")

	err := viper.ReadInConfig()
	if err != nil {
		fmt.Println("fatal error config file: default \n", err)
		os.Exit(1)
	}

	// Set up environment variable mappings using struct tags
	viper.AutomaticEnv()

	// Set up a replacer to match the struct tags
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	err = viper.Unmarshal(c)
	if err != nil {
		fmt.Println("fatal error config file: default \n", err)
		os.Exit(1)
	}
}
