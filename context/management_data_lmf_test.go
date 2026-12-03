// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package context

import (
	"testing"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/tossi-nrf/factory"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// An LMF profile keeps lmfInfo and its default notification subscriptions
// through registration and the database round trip (TS 29.510 clause
// 6.1.6.2.2, TS 29.518 clause 5.2.2.3.5.3).
func TestNnrfNFManagementDataModelKeepsLmfFields(t *testing.T) {
	originalNrfConfig := factory.NrfConfig
	t.Cleanup(func() { factory.NrfConfig = originalNrfConfig })
	factory.NrfConfig = factory.Config{Configuration: &factory.Configuration{}}

	lmfID := "lmf-1"
	lpp := models.N1MESSAGECLASS_LPP
	nrppa := models.N2INFORMATIONCLASS_NRPPA
	subscriptions := []models.DefaultNotificationSubscription{
		{NotificationType: models.NOTIFICATIONTYPE_N1_MESSAGES, CallbackUri: "http://lmf/n1", N1MessageClass: &lpp},
		{NotificationType: models.NOTIFICATIONTYPE_N2_INFORMATION, CallbackUri: "http://lmf/n2", N2InformationClass: &nrppa},
	}
	nfprofile := models.NFProfile{
		NfInstanceId:                     testNfInstanceId,
		NfType:                           models.NFTYPE_LMF,
		NfStatus:                         models.NFSTATUS_REGISTERED,
		PlmnList:                         []models.PlmnId{{Mcc: "001", Mnc: "01"}},
		LmfInfo:                          &models.LmfInfo{LmfId: &lmfID},
		DefaultNotificationSubscriptions: subscriptions,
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
	if stored.LmfInfo == nil || stored.LmfInfo.GetLmfId() != lmfID {
		t.Fatalf("lmfInfo = %+v", stored.LmfInfo)
	}
	if len(stored.DefaultNotificationSubscriptions) != 2 ||
		stored.DefaultNotificationSubscriptions[0].GetN1MessageClass() != lpp ||
		stored.DefaultNotificationSubscriptions[1].CallbackUri != "http://lmf/n2" {
		t.Fatalf("defaultNotificationSubscriptions = %+v", stored.DefaultNotificationSubscriptions)
	}
}
