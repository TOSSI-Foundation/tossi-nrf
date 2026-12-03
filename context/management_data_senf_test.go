// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package context

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/tossi-nrf/factory"
	"github.com/TOSSI-Foundation/tossi-nrf/util"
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

// TestSenfInfoReachesDiscovery follows a SenF profile from NFRegister to an
// NFDiscover answer: the BSON document NFRegisterProcedure stores, read back
// the way discovery decodes it.
func TestSenfInfoReachesDiscovery(t *testing.T) {
	originalNrfConfig := factory.NrfConfig
	t.Cleanup(func() { factory.NrfConfig = originalNrfConfig })
	factory.NrfConfig = factory.Config{Configuration: &factory.Configuration{}}

	var nfprofile models.NFProfile
	body := `{"nfInstanceId":"` + testNfInstanceId + `","nfType":"SENF","nfStatus":"REGISTERED",
		"plmnList":[{"mcc":"001","mnc":"01"}],
		"senfInfo":{"serviceArea":[{"shape":"POINT_UNCERTAINTY_CIRCLE","point":{"lat":48.1,"lon":11.6},"uncertainty":1500}]}}`
	err := json.Unmarshal([]byte(body), &nfprofile)
	if err != nil {
		t.Fatal(err)
	}
	var nf models.NFProfile
	if err = NnrfNFManagementDataModel(&nf, nfprofile); err != nil {
		t.Fatal(err)
	}
	raw, err2 := bson.Marshal(nf)
	if err2 != nil {
		t.Fatal(err2)
	}
	stored := bson.M{}
	if err = bson.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	found, err := util.Decode([]map[string]any{stored}, time.RFC3339)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].SenfInfo == nil || len(found[0].SenfInfo.ServiceArea) != 1 {
		t.Fatalf("discovered %+v", found)
	}
	out, err := json.Marshal(found[0])
	if err != nil {
		t.Fatal(err)
	}
	var answer struct {
		SenfInfo struct {
			ServiceArea []map[string]any `json:"serviceArea"`
		} `json:"senfInfo"`
	}
	if err = json.Unmarshal(out, &answer); err != nil {
		t.Fatal(err)
	}
	if len(answer.SenfInfo.ServiceArea) != 1 || answer.SenfInfo.ServiceArea[0]["shape"] != "POINT_UNCERTAINTY_CIRCLE" ||
		answer.SenfInfo.ServiceArea[0]["uncertainty"] != 1500.0 {
		t.Fatalf("discovery answer %s", out)
	}
}
