package config

import (
	"github.com/suyuan32/simple-admin-common/config"
	"github.com/suyuan32/simple-admin-common/plugins/casbin"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

// Config 木兰低空业务 API 微服务配置 / Configuration for mulan-api microservice.
type Config struct {
	rest.RestConf
	Auth struct {
		AccessSecret string
		AccessExpire int64
	}
	DatabaseConf config.DatabaseConf
	RedisConf    config.RedisConf
	CasbinConf   casbin.CasbinConf
	CROSConf     config.CROSConf
	CoreRpc      zrpc.RpcClientConf
	MulanConf    MulanConf
}

// MulanConf 木兰低空基础设施集成配置 / Infrastructure integration settings.
type MulanConf struct {
	Emqx EmqxConf
	Dji  DjiConf
	Zlm  ZlmConf
	AI   AIConf
}

type EmqxConf struct {
	Enabled         bool   `json:",default=false"`
	BrokerUrl       string `json:",default=tcp://127.0.0.1:1883"`
	WsUrl           string `json:",default=/mqtt"`
	ApiUrl          string `json:",default=http://127.0.0.1:18083/api/v5"`
	ApiKey          string `json:",optional"`
	ApiSecret       string `json:",optional"`
	ServiceUsername string `json:",default=mulan-backend"`
	ServicePassword string `json:",optional"`
}

type DjiConf struct {
	Enabled       bool   `json:",default=false"`
	GatewayUrl    string `json:",default=http://127.0.0.1:30812"`
	WsUrl         string `json:",default=ws://127.0.0.1:30812/openapi/v0.9/notification/ws/v1/notifications"`
	EmqxBrokerUrl string `json:",default=tcp://127.0.0.1:1883"`
	ApiToken      string `json:",optional"`
}

type ZlmConf struct {
	Enabled    bool   `json:",default=false"`
	ApiUrl     string `json:",default=http://127.0.0.1:1987"`
	ApiSecret  string `json:",optional"`
	HookSecret string `json:",optional"`
}

type AIConf struct {
	Enabled bool   `json:",default=false"`
	BaseUrl string `json:",default=http://127.0.0.1:5510"`
}
