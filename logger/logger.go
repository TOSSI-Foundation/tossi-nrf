// SPDX-FileCopyrightText: 2024 Intel Corporation
// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0

package logger

import (
	tossilog "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	log            *zap.Logger
	AppLog         *zap.SugaredLogger
	InitLog        *zap.SugaredLogger
	CfgLog         *zap.SugaredLogger
	HandlerLog     *zap.SugaredLogger
	ManagementLog  *zap.SugaredLogger
	AccessTokenLog *zap.SugaredLogger
	DiscoveryLog   *zap.SugaredLogger
	GinLog         *zap.SugaredLogger
	UtilLog        *zap.SugaredLogger
	atomicLevel    zap.AtomicLevel
)

func init() {
	atomicLevel = zap.NewAtomicLevelAt(zap.InfoLevel)
	log = tossilog.NewTossiLogger(atomicLevel)

	AppLog = log.Sugar().With("component", "NRF", "category", "App")
	InitLog = log.Sugar().With("component", "NRF", "category", "Init")
	CfgLog = log.Sugar().With("component", "NRF", "category", "CFG")
	HandlerLog = log.Sugar().With("component", "NRF", "category", "HDLR")
	ManagementLog = log.Sugar().With("component", "NRF", "category", "MGMT")
	AccessTokenLog = log.Sugar().With("component", "NRF", "category", "Token")
	DiscoveryLog = log.Sugar().With("component", "NRF", "category", "DSCV")
	GinLog = log.Sugar().With("component", "NRF", "category", "GIN")
	UtilLog = log.Sugar().With("component", "NRF", "category", "Util")
}

// SetLogLevel: set the log level (panic|fatal|error|warn|info|debug)
func SetLogLevel(level zapcore.Level) {
	InitLog.Infow("Log level set", "level", level)
	atomicLevel.SetLevel(level)
}
