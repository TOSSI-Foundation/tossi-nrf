// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package util

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// An NFUpdate (the heartbeat PATCH) reads the stored profile back through
// Decode and ConvertNFProfileDiscoveryToNFProfile: senfInfo must survive
// that, or the first heartbeat erases the SenF Service Area.
func TestSenfInfoSurvivesTheUpdatePath(t *testing.T) {
	var p models.NFProfile
	body := `{"nfInstanceId":"9b2b6a3e-5c1d-4f7e-8a2b-3c4d5e6f7a80","nfType":"SENF","nfStatus":"REGISTERED",
		"plmnList":[{"mcc":"001","mnc":"01"}],
		"senfInfo":{"serviceArea":[{"shape":"POINT_UNCERTAINTY_CIRCLE","point":{"lat":52.52,"lon":13.4},"uncertainty":3000}]}}`
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		t.Fatal(err)
	}
	raw, err := bson.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	stored := bson.M{}
	if err = bson.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	found, err := Decode([]map[string]any{stored}, time.RFC3339)
	if err != nil || len(found) != 1 {
		t.Fatalf("decode: %v %d", err, len(found))
	}
	back := ConvertNFProfileDiscoveryToNFProfile(found[0])
	if back.SenfInfo == nil || len(back.SenfInfo.ServiceArea) != 1 {
		t.Fatalf("senfInfo lost: %+v", back.SenfInfo)
	}
}
