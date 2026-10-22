// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0

/*
 * NRF UriList
 */

package context

import "github.com/Shiva-Marshall/Tossi-libs/openapi/models"

type Links struct {
	Item []models.Link `json:"item" bson:"item"`
}
