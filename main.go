// Package main provides the entry point for the aap-insight CLI tool.
package main

import (
	"log"
	"os"
	"runtime/pprof"

	"aap-insight/cmd"
)

// cpuprofile is removed as it's not used in the current implementation
// var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to file")

func main() {
	// Check for profiling flag manually
	for i, arg := range os.Args {
		if arg == "-cpuprofile" && i+1 < len(os.Args) {
			f, err := os.Create(os.Args[i+1])
			if err != nil {
				log.Fatal(err)
			}

			defer f.Close()

			if err := pprof.StartCPUProfile(f); err != nil {
				log.Printf("Error starting CPU profile: %v", err)

				return
			}

			defer pprof.StopCPUProfile()
			// Remove profiling args from os.Args
			os.Args = append(os.Args[:i], os.Args[i+2:]...)

			break
		}
	}

	cmd.Execute()
}
