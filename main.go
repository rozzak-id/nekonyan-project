package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/config"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/plugins"
)

func main() {
	fmt.Println(`
  _   _      _                                    ____            _           _
 | \ | | ___| | _____  _ __  _   _  __ _ _ __   |  _ \ _ __ ___ (_) ___  ___| |_
 |  \| |/ _ \ |/ / _ \| '_ \| | | |/ _' | '_ \  | |_) | '__/ _ \| |/ _ \/ __| __|
 | |\  |  __/   < (_) | | | | |_| | (_| | | | | |  __/| | | (_) | |  __/ (__| |_
 |_| \_|\___|_|\_\___/|_| |_|\__, |\__,_|_| |_| |_|   |_|  \___// |\___|\___|\__|
                             |___/                            |__/
          WhatsApp Bot Powered by Go + github.com/polymorfa/hypermeow
	`)

	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("❌ Gagal memuat config.json: %v", err)
	}

	db, err := database.New("database/store.json", cfg.Energi.Default)
	if err != nil {
		log.Fatalf("❌ Gagal memuat database: %v", err)
	}

	router := bot.NewRouter()
	plugins.RegisterAll(router)
	log.Printf("📦 Berhasil memuat %d command di %d kategori.", router.TotalCommands(), len(router.Categories()))

	engine, err := bot.NewEngine(cfg, db, router)
	if err != nil {
		log.Fatalf("❌ Gagal inisialisasi HyperMeow engine: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := engine.Start(ctx); err != nil {
		log.Fatalf("❌ Gagal menjalankan bot: %v", err)
	}

	// Wait for Ctrl+C / SIGTERM
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig

	log.Println("🛑 Mematikan Nekonyan Project dengan aman...")
	engine.Stop()
	log.Println("👋 Sampai jumpa!")
}
