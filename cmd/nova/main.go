package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"nova/internal/server"
)

const version = "1.0.0"

func banner() {
	fmt.Println(`
 _   _  _____  _   _   _
| \ | ||  _  || \ | | / \
|  \| || | | ||  \| |/ _ \
| |\  || |_| || |\  / ___ \
|_| \_||_____||_| \_/_/   \_\

       NOVA SYSTEM v1.0.0
       Minimal Go Environment
`)
}

func help() {
	fmt.Println(`
Available commands:

  start [address]  Start HTTP server
  stop             Stop HTTP server
  status           Show server status
  help             Show commands
  version          Show version
  exit             Exit Nova

Examples:

  start
  start :8080
  status
  stop
`)
}

func interactive() {
	srv := server.New()
	scanner := bufio.NewScanner(os.Stdin)

	banner()
	fmt.Println("Type 'help' to see available commands.")
	fmt.Println()

	for {
		fmt.Print("nova > ")
		if !scanner.Scan() {
			break
		}

		args := strings.Fields(scanner.Text())
		if len(args) == 0 {
			continue
		}

		switch strings.ToLower(args[0]) {
		case "help":
			help()
		case "version":
			fmt.Println("Nova version", version)
		case "start":
			addr := ":3000"
			if len(args) > 1 {
				addr = args[1]
			}
			if err := srv.Start(addr); err != nil {
				fmt.Println("[ERROR]", err)
				continue
			}
			_, actualAddr := srv.Status()
			fmt.Println("[ONLINE] HTTP server started")
			fmt.Println("[URL] http://localhost" + actualAddr)
		case "stop":
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := srv.Stop(ctx)
			cancel()
			if err != nil {
				fmt.Println("[ERROR]", err)
			} else {
				fmt.Println("[OFFLINE] Server stopped")
			}
		case "status":
			running, addr := srv.Status()
			if running {
				fmt.Println("[ONLINE] Server running at", addr)
			} else {
				fmt.Println("[OFFLINE] Server is not running")
			}
		case "exit", "quit":
			fmt.Println("Shutting down Nova...")
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if running, _ := srv.Status(); running {
				_ = srv.Stop(ctx)
			}
			cancel()
			fmt.Println("Goodbye.")
			return
		default:
			fmt.Println("[ERROR] Unknown command:", args[0])
			fmt.Println("Type 'help' for available commands.")
		}
	}

	if running, _ := srv.Status(); running {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Stop(ctx)
	}
}

func serve(addr string) {
	srv := server.New()
	if err := srv.Start(addr); err != nil {
		fmt.Println("[ERROR]", err)
		os.Exit(1)
	}

	_, actualAddr := srv.Status()
	fmt.Println("[NOVA] HTTP server online")
	fmt.Println("[URL]  http://localhost" + actualAddr)
	fmt.Println("[INFO] Press Ctrl+C to stop")

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	<-signals

	fmt.Println("\n[NOVA] Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Stop(ctx); err != nil {
		fmt.Println("[ERROR]", err)
	}
	fmt.Println("[NOVA] Server offline")
}

func main() {
	if len(os.Args) == 1 {
		interactive()
		return
	}

	switch os.Args[1] {
	case "serve":
		flags := flag.NewFlagSet("serve", flag.ExitOnError)
		addr := flags.String("addr", ":3000", "HTTP server address")
		_ = flags.Parse(os.Args[2:])
		serve(*addr)
	case "version", "--version", "-v":
		fmt.Println("Nova", version)
	case "help", "--help", "-h":
		banner()
		help()
	default:
		fmt.Println("[ERROR] Unknown command:", os.Args[1])
		help()
		os.Exit(1)
	}
}
