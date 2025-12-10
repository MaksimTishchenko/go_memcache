package loader

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const NormalErrorRate = 0.01

type WorkerJob struct {
	Line string
}

type WorkerResult struct {
	Success bool
}

// ProcessFile обрабатывает указанный файл в нескольких потоках
func ProcessFile(path string, dry bool, workers int) error {
	log.Printf("Processing file: %s", path)
	var reader *bufio.Scanner

	f, openErr := os.Open(path)
	if openErr != nil {
		return fmt.Errorf("open file: %w", openErr)
	}
	defer f.Close()

	if strings.HasSuffix(path, ".gz") {
		gzReader, gzErr := gzip.NewReader(f)
		if gzErr != nil {
			return fmt.Errorf("open gzip: %w", gzErr)
		}
		defer gzReader.Close()
		reader = bufio.NewScanner(gzReader)
	} else {
		reader = bufio.NewScanner(f)
	}

	jobs := make(chan WorkerJob, 100)
	results := make(chan WorkerResult, 100)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				parsed, err := ParseTSVLine(job.Line)
				if err != nil {
					log.Printf("Parse error: %v", err)
					results <- WorkerResult{Success: false}
					continue
				}

				data, err := SerializeUserApps(parsed)
				if err != nil {
					log.Printf("Serialize error: %v", err)
					results <- WorkerResult{Success: false}
					continue
				}

				err = InsertToMemcache(parsed.DevType, parsed.DevID, data, dry)
				if err != nil {
					log.Printf("Memcache error: %v", err)
				}
				results <- WorkerResult{Success: err == nil}
			}
		}()
	}

	// Feeding jobs
	total := 0
	for reader.Scan() {
		jobs <- WorkerJob{Line: reader.Text()}
		total++
	}
	close(jobs)
	f.Close()

	go func() {
		wg.Wait()
		close(results)
	}()

	// Collecting results
	errors := 0
	for result := range results {
		if !result.Success {
			errors++
		}
	}

	errRate := float64(errors) / float64(total)
	log.Printf("Processed %d rows, %d errors (%.2f%%)", total, errors, errRate*100)

	if errRate < NormalErrorRate {
		newName := filepath.Join(filepath.Dir(path), "."+filepath.Base(path))
		if err := os.Rename(path, newName); err != nil {
			log.Printf("Failed to rename: %v", err)
		} else {
			log.Printf("Renamed file to: %s", newName)
		}
	} else {
		log.Printf("Too many errors, file not renamed")
	}

	return nil
}
