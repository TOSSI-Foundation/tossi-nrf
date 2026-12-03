// SPDX-FileCopyrightText: 2025 Canonical Ltd
// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
// Copyright 2019 free5GC.org
// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
//
// SPDX-License-Identifier: Apache-2.0

package service

import (
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	openapiLogger "github.com/TOSSI-Foundation/Tossi-libs/openapi/logger"
	"github.com/TOSSI-Foundation/Tossi-libs/util/http2_util"
	utilLogger "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"github.com/TOSSI-Foundation/tossi-nrf/accesstoken"
	"github.com/TOSSI-Foundation/tossi-nrf/context"
	"github.com/TOSSI-Foundation/tossi-nrf/dbadapter"
	"github.com/TOSSI-Foundation/tossi-nrf/discovery"
	"github.com/TOSSI-Foundation/tossi-nrf/factory"
	"github.com/TOSSI-Foundation/tossi-nrf/logger"
	"github.com/TOSSI-Foundation/tossi-nrf/management"
	"github.com/TOSSI-Foundation/tossi-nrf/metrics"
	nrfUtil "github.com/TOSSI-Foundation/tossi-nrf/util"
	"github.com/urfave/cli/v3"
)

type NRF struct{}

type (
	// Config information.
	Config struct {
		cfg string
	}
)

var config Config

var nrfCLi = []cli.Flag{
	&cli.StringFlag{
		Name:     "cfg",
		Usage:    "nrf config file",
		Required: true,
	},
}

func (*NRF) GetCliCmd() (flags []cli.Flag) {
	return nrfCLi
}

func (nrf *NRF) Initialize(c *cli.Command) error {
	config = Config{
		cfg: c.String("cfg"),
	}

	absPath, err := filepath.Abs(config.cfg)
	if err != nil {
		logger.CfgLog.Errorw("Initialize failed", "error", err)
		return err
	}

	if err := factory.InitConfigFactory(absPath); err != nil {
		return err
	}

	nrf.setLogLevel()

	if err := factory.CheckConfigVersion(); err != nil {
		return err
	}

	factory.NrfConfig.CfgLocation = absPath

	context.InitNrfContext()

	return nil
}

func (nrf *NRF) setLogLevel() {
	cfgLogger := factory.NrfConfig.Logger
	if cfgLogger == nil {
		logger.InitLog.Warnw("NRF config without log level setting")
		return
	}

	utilLogger.ApplyLogSetting("NRF", cfgLogger.NRF, logger.InitLog, logger.SetLogLevel)
	utilLogger.ApplyLogSetting("OpenApi", cfgLogger.OpenApi, openapiLogger.OpenapiLog, openapiLogger.SetLogLevel)
	utilLogger.ApplyLogSetting("Util", cfgLogger.Util, utilLogger.UtilLog, utilLogger.SetLogLevel)
}

func (nrf *NRF) Start() {
	logger.InitLog.Infow("Starting the NF services")
	config := factory.NrfConfig.Configuration
	dbadapter.ConnectToDBClient(config.MongoDBName, config.MongoDBUrl, config.MongoDBStreamEnable, config.NfProfileExpiryEnable)

	router := utilLogger.NewGinWithZap(logger.GinLog)

	// An SBI client cannot parse gin's plain-text "404 page not found", which is
	// what an unserved path or a method the API does not define for a resource
	// would otherwise return.
	nrfUtil.RegisterProblemHandlers(router, logger.GinLog)

	accesstoken.AddService(router)
	discovery.AddService(router)
	management.AddService(router)

	go metrics.InitMetrics()

	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signalChannel
		// Waiting for other NFs to deregister
		time.Sleep(2 * time.Second)
		nrf.Terminate()
		os.Exit(0)
	}()

	bindAddr := factory.NrfConfig.GetSbiBindingAddr()
	logger.InitLog.Infow("Binding addr", "bind_addr", bindAddr)
	sslLog := filepath.Dir(factory.NrfConfig.CfgLocation) + "/sslkey.log"
	server, err := http2_util.NewServer(bindAddr, sslLog, router)

	if server == nil {
		logger.InitLog.Errorw("Initialize HTTP server failed", "error", err)
		return
	}

	if err != nil {
		logger.InitLog.Warnw("SBI server could not be set up", "error", err)
	}

	serverScheme := factory.NrfConfig.GetSbiScheme()
	utilLogger.LogReady(logger.AppLog, "NRF", "sbi", bindAddr, "scheme", serverScheme)
	switch serverScheme {
	case "http":
		err = server.ListenAndServe()
	case "https":
		err = server.ListenAndServeTLS(config.Sbi.TLS.PEM, config.Sbi.TLS.Key)
	default:
		logger.InitLog.Fatalw("HTTP server setup failed: invalid server scheme", "server_scheme", utilLogger.Text(serverScheme))
		return
	}

	if err != nil {
		logger.InitLog.Fatalw("HTTP server setup failed", "error", err)
	}
}

func (nrf *NRF) Terminate() {
	logger.InitLog.Infow("TossiCore NRF stopping")
	logger.InitLog.Infow("TossiCore NRF stopped")
}
