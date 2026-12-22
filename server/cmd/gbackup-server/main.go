package main

import (
	"context"
	"crypto/tls"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/NgugiMuthoni/GBackUp/server/internal/httpapi"
	"github.com/NgugiMuthoni/GBackUp/server/internal/pairing"
)

func main() {
	listenAddress := envOr("GBACKUP_LISTEN_ADDR", "127.0.0.1:8080")
	storePath := envOr("GBACKUP_STATE_PATH", "data/state.json")
	store, err := pairing.OpenStore(storePath)
	if err != nil {
		log.Fatalf("open pairing state: %v", err)
	}
	recoveryLinkTTL := httpapi.DefaultRecoveryLinkTTL
	if configuredTTL := os.Getenv("GBACKUP_RECOVERY_LINK_TTL"); configuredTTL != "" {
		recoveryLinkTTL, err = time.ParseDuration(configuredTTL)
		if err != nil || recoveryLinkTTL < pairing.MinRecoveryLinkTTL ||
			recoveryLinkTTL > pairing.MaxRecoveryLinkTTL {
			log.Fatalf("GBACKUP_RECOVERY_LINK_TTL must be between %s and %s", pairing.MinRecoveryLinkTTL, pairing.MaxRecoveryLinkTTL)
		}
	}
	handler, err := httpapi.NewHandlerWithRecoveryLinkTTL(store, recoveryLinkTTL)
	if err != nil {
		log.Fatalf("configure recovery link lifetime: %v", err)
	}

	certificate := os.Getenv("GBACKUP_TLS_CERT")
	privateKey := os.Getenv("GBACKUP_TLS_KEY")
	if (certificate == "") != (privateKey == "") {
		log.Fatal("GBACKUP_TLS_CERT and GBACKUP_TLS_KEY must be configured together")
	}
	if certificate == "" && !isLoopbackAddress(listenAddress) {
		log.Fatal("non-loopback listeners require a TLS certificate and private key")
	}

	server := &http.Server{
		Addr:              listenAddress,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("server shutdown: %v", err)
		}
	}()

	log.Printf("GBackUp coordination service listening on %s", listenAddress)
	if certificate != "" {
		err = server.ListenAndServeTLS(certificate, privateKey)
	} else {
		err = server.ListenAndServe()
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve coordination API: %v", err)
	}
}

func isLoopbackAddress(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	if host == "" {
		return false
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
