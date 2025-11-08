package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/puoxiu/give-msg/pusher"
	"github.com/puoxiu/give-msg/pusher/config"
)

func initArgs() string {
	configFile := flag.String("config", "config/config.yaml", "the path of config file.")
	flag.Parse()

	if configFile == nil {
		fmt.Println("config file is nil...")
		os.Exit(1)
	}

	return *configFile
}


func main() {
	configFile := initArgs()
	// 初始化配置
	if err := config.InitConfig(configFile); err != nil {
		fmt.Println("init config failed: ", err)
		os.Exit(1)
	}
	// 统计
	if err := pusher.InitStats(); err != nil {
		fmt.Println("init stats failed...")
		os.Exit(1)
	}
	// 初始化连接管理器
	if err := pusher.InitConnMgr(); err != nil {
		fmt.Println("init conn mgr failed...")
		os.Exit(1)
	}
	// 初始化websocket服务
	if err := pusher.InitWSServer(); err != nil {
		fmt.Println("init ws server failed...")
		os.Exit(1)
	}
	// 初始化合并器
	if err := pusher.InitMerger(); err != nil {
		fmt.Println("init merger failed...")
		os.Exit(1)
	}
	// 初始化service接口
	if err := pusher.InitService(); err != nil {
		fmt.Println("init service failed: ", err)
		os.Exit(1)
	}

	fmt.Println("server start...")
	// 信号通道
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)
	// 等待信号
	<-sigChan
	fmt.Println("receive interrupt signal, exit...")
	os.Exit(0)
}
