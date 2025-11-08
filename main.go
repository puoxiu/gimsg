package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/puoxiu/give-msg/config"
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

	if err := config.InitConfig(configFile); err != nil {
		fmt.Println("init config failed...")
		os.Exit(1)
	}

	fmt.Println("init config success...")
	fmt.Printf("Config: %+v\n", config.G_config)


	
}
