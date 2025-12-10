package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"go-memcache-loader/internal/loader"
)

func main() {
	var (
		pattern string
		dry     bool
		workers int
	)

	flag.StringVar(&pattern, "pattern", "", "File pattern to load (e.g. sample_data/*.tsv)")
	flag.BoolVar(&dry, "dry", false, "Dry run (no data will be written to memcached)")
	flag.IntVar(&workers, "workers", 10, "Number of concurrent workers")
	flag.Parse()

	if pattern == "" {
		fmt.Println("Usage: --pattern=<glob>")
		os.Exit(1)
	}

	// Инициализация memcached-клиентов
	err := loader.InitMemcacheClients(map[string]string{
		"idfa": "127.0.0.1:11211",
		"gaid": "127.0.0.1:11211",
		"adid": "127.0.0.1:11211",
		"dvid": "127.0.0.1:11211",
	})
	if err != nil {
		log.Fatalf("Init memcached clients: %v", err)
	}

	files, err := filepath.Glob(pattern)
	if err != nil {
		log.Fatalf("Invalid pattern: %v", err)
	}

	if len(files) == 0 {
		log.Printf("No files matched pattern: %s", pattern)
		return
	}

	for _, file := range files {
		err := loader.ProcessFile(file, dry, workers)
		if err != nil {
			log.Printf("Failed to process %s: %v", file, err)
		}
	}
}
