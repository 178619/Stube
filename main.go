package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	flag "github.com/spf13/pflag"

	"github.com/178619/stube/pkg/app"
)

func chdirToExecutable() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	dir := filepath.ToSlash(filepath.Dir(exe))
	tmp := os.Getenv("GOTMPDIR")
	if tmp == "" {
		tmp = os.TempDir()
	}
	tmp, err = filepath.EvalSymlinks(tmp)
	if err == nil {
		tmp = filepath.ToSlash(tmp)
		if dir == tmp || strings.HasPrefix(dir, tmp+"/") {
			return nil
		}
	}
	tmp = os.Getenv("GOCACHE")
	if tmp == "" {
		tmp, err = os.UserCacheDir()
		if err == nil {
			tmp = filepath.Join(tmp, "go-build")
		}
	}
	if err == nil {
		tmp, err = filepath.EvalSymlinks(tmp)
		if err == nil {
			tmp = filepath.ToSlash(tmp)
			if dir == tmp || strings.HasPrefix(dir, tmp+"/") {
				return nil
			}
		}
	}
	return os.Chdir(dir)
}

func main() {
	var fConfig *string = flag.StringP("config", "c", "config.json", "Path to the config file")
	var fPath *string = flag.StringP("path", "P", "", "Path to the library (Overrides config)")
	var fHost *string = flag.StringP("host", "H", "", "Hostname / IP (Overrides config)")
	var fPort *int = flag.IntP("port", "p", 0, "Port number (Overrides config)")
	var fValidate *bool = flag.BoolP("validate", "C", false, "Validate config file (Create if not exist) then exit")
	var fVersion *bool = flag.BoolP("version", "v", false, "Print version")
	flag.Parse()
	if *fVersion {
		info, ok := debug.ReadBuildInfo()
		if !ok {
			log.Fatal("Build Info Error")
		}
		println(info.Main.Version)
		return
	}
	if flag.CommandLine.Changed("config") {
		if abs, err := filepath.Abs(*fConfig); err == nil {
			*fConfig = abs
		}
	}
	if flag.CommandLine.Changed("path") {
		if *fPath == "" {
			log.Fatal("flag: Empty path may resolve to unintended directory.\nIf this was intended, use '.' instead.")
		}
		if abs, err := filepath.Abs(*fPath); err == nil {
			*fPath = abs
		}
	}
	if err := chdirToExecutable(); err != nil {
		log.Fatal(err)
	}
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
	if flag.CommandLine.Changed("path") {
		cfg.Library = []*app.PathConfig{{Path: *fPath}}
	}
	for _, p := range cfg.Library {
		if p == nil {
			log.Fatal("config: null in library")
		}
		if !filepath.IsAbs(p.Path) {
			if p.Path == "" {
				log.Fatal("config: Library has an empty path which may resolve to unintended directory.\nIf this was intended, use '.' instead.")
			}
			p.Path = filepath.Join(filepath.Dir(*fConfig), p.Path)
		}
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
