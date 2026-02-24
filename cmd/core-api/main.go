package main

import (
	"log"
	"net/http"
	"os"
)

const defaultHTTPPort = "8080"

func envOrDefault(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func versionFromEnv() string {
	return envOrDefault("GIT_SHA", "dev")
}

func newMux(versionProvider func() string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(versionProvider()))
	})
	return mux
}

func run(listenAndServe func(string, http.Handler) error) error {
	port := envOrDefault("HTTP_PORT", defaultHTTPPort)
	mux := newMux(versionFromEnv)

	log.Printf("core-api listening on :%s", port)
	return listenAndServe(":"+port, mux)
}

func main() {
	if err := run(http.ListenAndServe); err != nil {
		log.Fatal(err)
	}
}
