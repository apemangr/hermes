package config

// Config mirrors the legacy appsettings.json structure.
type Config struct {
	ConnectionStrings ConnectionStrings `mapstructure:"connectionStrings" json:"connectionStrings"`
	Logging           Logging           `mapstructure:"Logging" json:"Logging"`
	NLog              map[string]any    `mapstructure:"NLog" json:"NLog"`
	CommChannels      CommChannels      `mapstructure:"CommChannels" json:"CommChannels"`
	SmartMining       SmartMining       `mapstructure:"SmartMining" json:"SmartMining"`
}

type ConnectionStrings struct {
	Default string `mapstructure:"DefaultConnection" json:"DefaultConnection"`
}

type Logging struct {
	LogLevel LogLevel `mapstructure:"LogLevel" json:"LogLevel"`
}

type LogLevel struct {
	Default               string `mapstructure:"Default" json:"Default"`
	// Microsoft can be a string or nested map depending on the config shape; keep it flexible.
	Microsoft             any    `mapstructure:"Microsoft" json:"Microsoft"`
	MicrosoftHostingLife  string `mapstructure:"Microsoft.Hosting.Lifetime" json:"Microsoft.Hosting.Lifetime"`
}

type CommChannels struct {
	IotHub IotHub  `mapstructure:"IotHub" json:"IotHub"`
	Rest   Rest    `mapstructure:"Rest" json:"Rest"`
	TCP    TCPChan `mapstructure:"TCP" json:"TCP"`
}

type IotHub struct {
	Enabled          bool   `mapstructure:"Enabled" json:"Enabled"`
	ConnectionString string `mapstructure:"ConnectionString" json:"ConnectionString"`
}

type Rest struct {
	Enabled bool   `mapstructure:"Enabled" json:"Enabled"`
	Address string `mapstructure:"Address" json:"Address"`
	Port    int    `mapstructure:"Port" json:"Port"`
	Action  int    `mapstructure:"Action" json:"Action"`
	Endpoint string `mapstructure:"Endpoint" json:"Endpoint"`
	BaseURL string `mapstructure:"BaseURL" json:"BaseURL"`
	AuthHeader string `mapstructure:"AuthHeader" json:"AuthHeader"`
	CookieHeader string `mapstructure:"CookieHeader" json:"CookieHeader"`
}

type TCPChan struct {
	Enabled bool   `mapstructure:"Enabled" json:"Enabled"`
	Address string `mapstructure:"Address" json:"Address"`
	Port    int    `mapstructure:"Port" json:"Port"`
}

type SmartMining struct {
	GwId       int  `mapstructure:"GwId" json:"GwId"`
	UseUtcTime bool `mapstructure:"UseUtcTime" json:"UseUtcTime"`
	BleRxCount int  `mapstructure:"BleRxCount" json:"BleRxCount"`
}
