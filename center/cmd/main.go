package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/puoxiu/give-msg/center"
	"github.com/puoxiu/give-msg/center/config"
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
	if err := center.InitStats(); err != nil {
		fmt.Println("init stats failed...")
		os.Exit(1)
	}
	// 初始化连接管理器
	if err := center.InitGateConnMgr(); err != nil {
		fmt.Println("init conn mgr failed...")
		os.Exit(1)
	}
	// 初始化service接口
	if err := center.InitService(); err != nil {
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
