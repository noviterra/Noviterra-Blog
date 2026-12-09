// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	JWT struct {
		AccessSecret  string
		AccessExpire  int64
		RefreshSecret string
		RefreshExpire int64
	}
	Interceptor struct {
		ServiceToken string
		SkipToken    string
	}
	Repo struct {
		UserName string
		Password string
		Host     string
		Port     int
		DBName   string
	}
	AgentRPC zrpc.RpcClientConf
	Agent    struct {
		// StreamTimeout SSE 单词对话最长时长
		StreamTimeout int64
		// Heartbeat 心跳间隔 防止Nginx/网关把空闲连接掐断
		Heartbeat int64
	}
}
