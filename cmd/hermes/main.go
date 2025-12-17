package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hermes/internal/config"
	"hermes/internal/device/smrx3"
	"hermes/internal/server"
	"hermes/internal/services"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfgManager, err := config.Load("appsettings.json")
	if err != nil {
		log.Fatalf("cannot read config: %v", err)
	}

	appCfg, err := cfgManager.GetConfig()
	if err != nil {
		log.Fatalf("cannot parse config: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	tempQueue := services.NewBeaconMessageTemporaryQueue(10 * time.Second)
	mainQueue := services.NewObjectMessageQueue[smrx3.PacketData](4096)

	receivers := make([]smrx3.Receiver, 0, appCfg.SmartMining.BleRxCount)
	for i := 0; i < appCfg.SmartMining.BleRxCount; i++ {
		receivers = append(receivers, smrx3.NewSimulatedReceiver(byte(i), appCfg.SmartMining.GwId, appCfg.SmartMining.UseUtcTime))
	}

	board := services.NewBoardReaderWriter(tempQueue, receivers, logger)
	analyzer := services.NewMessageAnalyzer(mainQueue, tempQueue, logger)
	azureSync := services.NewAzureSynchronizer(mainQueue, cfgManager, logger)
	tcpSync := services.NewTcpSynchronizer(mainQueue, cfgManager, logger)
	restSync := services.NewRestSynchronizer(mainQueue, cfgManager, logger)

	dbPath := appCfg.ConnectionStrings.Default
	if dbPath == "" {
		dbPath = "hermes.db"
	}
	logStore, err := services.NewLogStore(dbPath)
	if err != nil {
		logger.Warn("sqlite disabled", "err", err)
		logStore = nil
	}

	logger.Info("starting Hermes (Go port)", "addr", ":5001", "rxCount", len(receivers))

	go board.Run(ctx)
	go analyzer.Run(ctx)
	go azureSync.Run(ctx)
	go tcpSync.Run(ctx)
	go restSync.Run(ctx)

	srv := server.New(server.Dependencies{
		Config:   cfgManager,
		Board:    board,
		Analyzer: analyzer,
		Azure:    azureSync,
		Tcp:      tcpSync,
		Rest:     restSync,
		Logs:     logStore,
	})

	if err := srv.Run(ctx, ":5001"); err != nil && err != http.ErrServerClosed {
		logger.Error("server error", "err", err)
	}
}
