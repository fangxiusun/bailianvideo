package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"bailianvideo/internal/core"
	"bailianvideo/internal/server"
)

//go:embed frontend/dist
var frontendFiles embed.FS

func main() {
	daemon := flag.Bool("daemon", false, "Run as background process")
	addr := flag.String("addr", ":8080", "HTTP server address")
	dataDir := flag.String("data", "", "Data directory")
	useEmbed := flag.Bool("embed", true, "Use embedded frontend files")
	flag.Parse()

	if *daemon {
		detach()
		return
	}

	dir := *dataDir
	if dir == "" {
		dir = core.GetDataDir()
	}

	coreApp := core.NewCoreApp(dir)
	if err := coreApp.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize: %v\n", err)
		os.Exit(1)
	}
	defer coreApp.Shutdown()

	var srv *server.Server
	if *useEmbed {
		subFS, err := fs.Sub(frontendFiles, "frontend/dist")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create sub filesystem: %v\n", err)
			os.Exit(1)
		}
		srv = server.NewWithEmbed(coreApp, *addr, subFS)
	} else {
		srv = server.New(coreApp, *addr)
	}

	fmt.Printf("百炼视频 Web服务已启动\n")
	hostDisplay := "localhost"
	if strings.HasPrefix(*addr, ":") {
		if *addr != ":80" && *addr != ":" {
			hostDisplay = "localhost" + *addr
		}
	} else {
		hostDisplay = *addr
	}
	fmt.Printf("访问地址: http://%s\n", hostDisplay)

	if err := srv.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
