package grpc

import (
	"github.com/spf13/viper"
)

type Config struct {
	GrpcClient struct {
		Addr string `mapstructure:"addr" default:"0.0.0.0:9000"`
	} `mapstructure:"grpc_client"`
}

// Inject dependencies
func (m *Config) Inject(conf *viper.Viper) {
	conf.Unmarshal(m)
}
