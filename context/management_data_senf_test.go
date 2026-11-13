// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package context

import (
	"testing"

	"github.com/Shiva-Marshall/Tossi-libs/openapi/models"
	"github.com/omec-project/nrf/factory"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// A SenF profile (NF type SENF, TS 29.510 V20.1.0) keeps senfInfo through
// registration and the database round trip, so a NEF or AF can select the
// SenF by its service area (TS 23.137 5.2.1).
func TestNnrfNFManagementDataModelKeepsSenfInfo(t *testing.T) {
	originalNrfConfig := factory.NrfConfig
	t.Cleanup(func() { factory.NrfConfig = originalNrfConfig })
	factory.NrfConfig = factory.Config{Configuration: &factory.Configuration{}}

	radius := float32(3000)
	area := models.GeographicArea{PointUncertaintyCircle: &models.PointUncertaintyCircle{
		GADShape: models.GADShape{Shape: models.SUPPORTEDGADSHAPES_POINT_UNCERTAINTY_CIRCLE},
		Point:    &models.GeographicalCoordinates{Lat: 48.1, Lon: 11.6}, Uncertainty: &radius,
	}}
	nfprofile := models.NFProfile{
		NfInstanceId: testNfInstanceId,
		NfType:       models.NFTYPE_SENF,
		NfStatus:     models.NFSTATUS_REGISTERED,
		PlmnList:     []models.PlmnId{{Mcc: "001", Mnc: "01"}},
		SenfInfo:     &models.SenfInfo{ServiceArea: []models.GeographicArea{area}},
	}
	var nf models.NFProfile
	if err := NnrfNFManagementDataModel(&nf, nfprofile); err != nil {
		t.Fatal(err)
	}
	raw, err := bson.Marshal(nf)
	if err != nil {
		t.Fatal(err)
	}
	var stored models.NFProfile
	if err := bson.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	if stored.NfType != models.NFTYPE_SENF || stored.SenfInfo == nil || len(stored.SenfInfo.ServiceArea) != 1 {
		t.Fatalf("stored %+v", stored.SenfInfo)
	}
	c := stored.SenfInfo.ServiceArea[0].PointUncertaintyCircle
	if c == nil || c.Uncertainty == nil || *c.Uncertainty != radius || c.Point == nil || c.Point.Lat != 48.1 {
		t.Fatalf("service area %+v", stored.SenfInfo.ServiceArea[0])
	}
}
