package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/drakoRRR/po_kursova/internal/index"
	"github.com/drakoRRR/po_kursova/internal/server"
	"github.com/drakoRRR/po_kursova/internal/workerpool"
)

const dirWithTestData = "testdata"

func main() {
	idx := index.New()

	numWorkers := runtime.NumCPU()
	pool := workerpool.New(numWorkers)

	filesIndexed := 0

	err := filepath.WalkDir(dirWithTestData, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && filepath.Ext(path) == ".txt" {
			file := path
			pool.Submit(func() {
				log.Printf("📖 indexing %s", file)
				if err := idx.BuildIndex(file); err != nil {
					log.Printf("⚠️ failed to index %s: %v", file, err)
				} else {
					filesIndexed++
				}
			})
		}
		return nil
	})
	if err != nil {
		log.Fatalf("❌ walk error: %v", err)
	}

	pool.Wait()
	pool.Stop()

	mux := http.NewServeMux()
	httpHandler := server.NewHTTPHandler(idx)
	httpHandler.RegisterRoutes(mux)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Println("🌐 HTTP server started on :8080")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ HTTP server error: %v", err)
		}
	}()

	tcpHandler := server.NewTCPHandler(idx)
	go func() {
		log.Println("🔌 TCP server started on :9090")
		if err := tcpHandler.Start(":9090"); err != nil {
			log.Fatalf("❌ TCP server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("🛑 Server stopped")
}
