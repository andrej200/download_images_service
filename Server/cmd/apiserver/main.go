package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/andrej200/GoProject/internal/app/apiserver"

	"github.com/BurntSushi/toml"
)

var (
	configPath string
)

func init() {
	flag.StringVar(&configPath, "config-path", "configs/apiserver.toml", "path to config file")
}

func main() {

	flag.Parse()

	config := apiserver.NewConfig()
	_, err := toml.DecodeFile(configPath, config)
	if err != nil {
		log.Fatal(err)
	}

	// s := apiserver.New(config)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT)
	// go func() {
	// 	<-sigChan
	// 	// поймали один из
	// 	// s.Store.Close()
	// 	os.Exit(0)
	// }()

	if err := apiserver.Start(config, sigChan); err != nil {
		log.Fatal(err)
	}
}
