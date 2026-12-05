package main

import (
	"log"
	"os"

	flag "github.com/spf13/pflag"

	"github.com/178619/stube/pkg/app"
)

func main() {
	var fConfig *string = flag.StringP("config", "c", "config.json", "Path to the config file")
	var fHost *string = flag.StringP("host", "H", "", "Hostname / IP")
	var fPort *int = flag.IntP("port", "p", 0, "Port number")
	var fValidate *bool = flag.BoolP("validate", "C", false, "Validate config file (Create if not exist) then exit")
	flag.Parse()
	cfg := app.DefaultConfig()
	err := cfg.ReadFile(*fConfig)
	if (*fValidate || !flag.CommandLine.Changed("config")) && os.IsNotExist(err) {
		err := cfg.WriteFile(*fConfig)
		if *fValidate && err != nil {
			log.Fatal(err)
		} else if err != nil {
			log.Printf("Warning: Failed to create a config file: %v. Proceeding with default options", err)
		}
	} else if err != nil {
		log.Fatal(err)
	}
	if *fHost != "" {
		cfg.Server.Host = *fHost
	}
	if *fPort > 0 {
		cfg.Server.Port = *fPort
	}
	if *fValidate {
		err := cfg.Validate()
		if err != nil {
			log.Fatal(err)
		}
		log.Print("Config OK")
		return
	}
	a, err := app.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Local server: http://%s", a.Listener.Addr().String())
	err = a.Run()
	if err != nil {
		log.Fatal(err)
	}
}
