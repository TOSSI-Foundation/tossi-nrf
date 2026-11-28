// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"net/http"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/Tossi-libs/util/http2_util"
	utilLogger "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	"github.com/gin-gonic/gin"
	"github.com/TOSSI-Foundation/tossi-nrf/logger"
)

func main() {
	router := utilLogger.NewGinWithZap(logger.GinLog)

	router.POST("", func(c *gin.Context) {
		var ND models.NotificationData

		if err := c.ShouldBindJSON(&ND); err != nil {
			logger.UtilLog.Panicw("Main failed", "error", err)
		}
		logger.UtilLog.Infow("Main", "nd", utilLogger.Text(ND))
		c.JSON(http.StatusNoContent, gin.H{})
	})

	srv, err := http2_util.NewServer(":30678", "/opt/sslkey", router)
	if err != nil {
		logger.UtilLog.Panicw("Main failed", "error", err)
	}

	err2 := srv.ListenAndServeTLS("/var/run/certs/tls.crt", "/var/run/certs/tls.key")
	if err2 != nil && err2 != http.ErrServerClosed {
		logger.UtilLog.Panicw("Main failed", "error", err2)
	}
}
