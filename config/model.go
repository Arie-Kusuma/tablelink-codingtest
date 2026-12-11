package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App              string            `mapstructure:"app"`
	AppVer           string            `mapstructure:"app_version"`
	Env              string            `mapstructure:"env"`
	PasswordSecret   string            `mapstructure:"password_secret"`
	SignatureSecret  string            `mapstructure:"signature_secret"`
	Http             HttpConfig        `mapstructure:"http"`
	Log              LogConfig         `mapstructure:"log"`
	Database         DatabaseConfig    `mapstructure:"database"`
	Redis            RedisConfig       `mapstructure:"redis"`
	Toggle           ToggleConfig      `mapstructure:"toggle"`
	JWT              JWTConfig         `mapstructure:"jwt"`
	BasicAuths       string            `mapstructure:"basic_auths"`
	InternalApiKey   string            `mapstructure:"internal_api_key"`
	Kaisel           ExternalAPIConfig `mapstructure:"kaisel"`
	Kokai            ExternalAPIConfig `mapstructure:"kokai"`
	Beru             ExternalAPIConfig `mapstructure:"beru"`
	Mail             Mail              `mapstructure:"mail"`
	CuanForce        CuanForce         `mapstructure:"cuan_force"`
	Limiter          Limiter           `mapstructure:"limiter"`
	User             UserConfig        `mapstructure:"user_settings"`
	TrialDuration    int               `mapstructure:"trial_duration"`
	Partner          PartnerConfig     `mapstructure:"partner"`
	Midtrans         MidtransConfig    `mapstructure:"midtrans"`
	FlagSeedDemoDate string            `mapstructure:"flag_seed_demo_date"`
	GoogleOAuth      OAuthConfig       `mapstructure:"google_oauth"`
	FusionAuth       FusionAuth        `mapstructure:"fusion_auth"`
	Soyuz            FusionAuth        `mapstructure:"soyuz"`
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

type ToggleConfig struct {
	AppName string `mapstructure:"app_name"`
	URL     string `mapstructure:"url"`
	Token   string `mapstructure:"token"`
}

type RestyConfig struct {
	Enable  bool          `mapstructure:"enable"`
	URL     string        `mapstructure:"url"`
	Timeout time.Duration `mapstructure:"timeout"`
}

type JWTConfig struct {
	Secret             string        `mapstructure:"secret"`
	AccessTokenExpire  time.Duration `mapstructure:"access_token_expire"`
	RefreshTokenExpire time.Duration `mapstructure:"refresh_token_expire"`
	DefaultTimezone    string        `mapstructure:"default_timezone"`
}

type Mail struct {
	*Redirect
	Host     string `mapstructure:"host"`
	Name     string `mapstructure:"name"`
	Port     int    `mapstructure:"port"`
	Sender   string `mapstructure:"sender"`
	Email    string `mapstructure:"email"`
	Password string `mapstructure:"password"`
}

type Redirect struct {
	BaseURL                        string `mapstructure:"base_url"`
	InviteConfirmation             string `mapstructure:"invite_confirmation"`
	ExistingUserInviteConfirmation string `mapstructure:"existing_user_invite_confirmation"`
	ForgotPassword                 string `mapstructure:"forgot_password"`
}

type ExternalAPIConfig struct {
	URL           string        `mapstructure:"url"`
	User          string        `mapstructure:"user"`
	Password      string        `mapstructure:"password"`
	Timeout       time.Duration `mapstructure:"timeout"`
	BaseURL       string        `mapstructure:"base_url"`
	BasicUser     string        `mapstructure:"basic_user"`
	BasicPassword string        `mapstructure:"basic_password"`
}

type CuanForce struct {
	URL                 string        `mapstructure:"url"`
	AccessToken         string        `mapstructure:"access_token"`
	Timeout             time.Duration `mapstructure:"timeout"`
	WorkflowID          string        `mapstructure:"workflow_id"`
	ProductID           string        `mapstructure:"product_id"`
	SalesPersonID       string        `mapstructure:"sales_person_id"`
	SalesRunSystemEmail []string      `mapstructure:"sales_run_system_email"`
}

type UserConfig struct {
	TrialExpires    time.Duration `mapstructure:"trial_expires"`
	ExpiresBannerAt int           `mapstructure:"expires_banner_at"`
	LimitTenant     int           `mapstructure:"limit_tenant"`
}

type Limiter struct {
	UserTokenExpiration  int `mapstructure:"user_token_expiration"`
	UserTokenMax         int `mapstructure:"user_token_max"`
	LoginEmailExpiration int `mapstructure:"login_email_expiration"`
	LoginEmailTokenMax   int `mapstructure:"login_email_token_max"`
}

type PartnerConfig struct {
	DefaultPassword string `mapstructure:"default_password"`
}

type MidtransConfig struct {
	Enable               bool          `mapstructure:"enable"`
	MerchantID           string        `mapstructure:"merchant_id"`
	ClientKey            string        `mapstructure:"client_key"`
	ServerKey            string        `mapstructure:"server_key"`
	SnapUrl              string        `mapstructure:"snap_url"`
	CallbackUrl          string        `mapstructure:"callback_url"`
	CancelUrl            string        `mapstructure:"cancel_url"`
	AfterPaymentUrl      string        `mapstructure:"after_payment_url"`
	TransactionStatusUrl string        `mapstructure:"transaction_status_url"`
	Env                  string        `mapstructure:"env"`
	Timeout              time.Duration `mapstructure:"timeout"`
	ExpiryDuration       int64         `mapstructure:"expiry_duration"`
}

type FusionAuth struct {
	ApiKey        string `mapstructure:"api_key"`
	ApplicationId string `mapstructure:"application_id"`
	ClientId      string `mapstructure:"client_id"`
	ClientSecret  string `mapstructure:"client_secret"`
	JWTSecret     string `mapstructure:"jwt_secret"`
	Host          string `mapstructure:"host"`
	RedirectUrl   string `mapstructure:"redirect_url"`
}

func (m *MidtransConfig) GetCancelUrl(orderId string) string {
	return strings.ReplaceAll(m.CancelUrl, "{order_id}", orderId)
}

func (m *MidtransConfig) GetTransactionStatusUrl(orderId string) string {
	return strings.ReplaceAll(m.TransactionStatusUrl, "{order_id}", orderId)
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
