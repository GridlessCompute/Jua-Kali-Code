package main

import (
	"fmt"
	"os"
	"sync"

	"bluecollar/core"
	"bluecollar/serial"
	"bluecollar/webgui"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	cmd := os.Args[1]
	switch cmd {
	case "core":
		fmt.Println("Starting BlueCollar Core service...")
		core.Run()
	case "serial":
		fmt.Println("Starting BlueCollar Serial service...")
		serial.Run()
	case "webgui":
		fmt.Println("Starting BlueCollar WebGUI service...")
		webgui.Run()
	case "all", "run-all", "start":
		fmt.Println("Starting all BlueCollar services (Core, Serial, WebGUI) concurrently...")
		var wg sync.WaitGroup
		wg.Add(3)

		go func() {
			defer wg.Done()
			core.Run()
		}()

		go func() {
			defer wg.Done()
			serial.Run()
		}()

		go func() {
			defer wg.Done()
			webgui.Run()
		}()

		wg.Wait()
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: bluecollar <command>")
	fmt.Println("\nAvailable commands:")
	fmt.Println("  core      Run the central core API and control loop")
	fmt.Println("  serial    Run the serial port reader")
	fmt.Println("  webgui    Run the web GUI server")
	fmt.Println("  start     Run all services (core, serial, webgui) concurrently")
	fmt.Println("  help      Show this help message")
}
