package config

import (
	"bytes"
	"strings"

	"flamingo.me/dingo"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"graphics.gd/classdb/FileAccess"
)

type configList any

const (
	generatedDir = "generated"
	configType   = "yaml"
)

// 注册生成配置文件
func RegisterGeneratedConfig(config any, injector *dingo.Injector) {
	injector.BindMulti(new(configList)).ToInstance(config)
}

// 初始化配置对象
func NewViper(configType string, yamlConfig string) *viper.Viper {
	// 初始化配置对象
	runtime_viper := viper.New()
	// 如果你的 YAML 键是 database.driver，但环境变量是 DB_DRIVER，你需要一个替换器
	runtime_viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	//设置不读取配置
	runtime_viper.SetConfigType(configType)
	runtime_viper.ReadConfig(bytes.NewBuffer([]byte(yamlConfig)))
	return runtime_viper
}

// 初始化配置并加载数据
func NewConfig(cmd *cobra.Command) *viper.Viper {
	yamlConfig := ""
	configFile := "res://configs/config.yaml"
	if FileAccess.FileExists(configFile) {
		userfile := FileAccess.Open(configFile, FileAccess.Read)
		if userfile != FileAccess.Nil {
			buf := userfile.GetBuffer(FileAccess.GetSize(configFile))
			yamlConfig = string(buf)
		}
	}

	// 初始化配置对象
	runtime_viper := NewViper(configType, yamlConfig)
	return runtime_viper
}
