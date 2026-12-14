package main

import (
	"OpenLinkHub/src/controller"
	"OpenLinkHub/src/logger"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const shutdownTimeout = 6 * time.Second

// waitForExit listens for a program termination and switches the device back to hardware mode
func waitForExit() {
	terminateSignals := make(chan os.Signal, 1)
	signal.Notify(terminateSignals, syscall.SIGINT, syscall.SIGTERM)
	sig := <-terminateSignals
	logger.Log(logger.Fields{"signal": sig.String()}).Info("Shutdown signal received, stopping OpenLinkHub...")

	done := make(chan struct{})
	go func() {
		controller.Stop() // Back to hardware mode
		close(done)
	}()

	select {
	case <-done:
		logger.Log(logger.Fields{}).Info("OpenLinkHub stopped cleanly")
	case <-time.After(shutdownTimeout):
		logger.Log(logger.Fields{"timeout": shutdownTimeout.String()}).Warn("Shutdown timed out waiting for device cleanup; forcing exit")
	}
	os.Exit(0)
}

// main entry point
func main() {
	go waitForExit()
	controller.Start()
}
