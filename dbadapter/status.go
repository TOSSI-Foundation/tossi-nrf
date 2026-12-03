// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package dbadapter

import (
	"sort"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// StatusNumbers gives the NRF's numbers for its status line: the NFs registered, and how many of each type, such as
// "AMF:1,SMF:2".
func StatusNumbers() []any {
	if DBClient == nil {
		return []any{"nfs", 0}
	}
	profiles, err := DBClient.RestfulAPIGetMany(nfProfileCollection, bson.M{})
	if err != nil {
		return []any{"nfs", "unknown", "error", err.Error()}
	}
	byType := map[string]int{}
	for _, p := range profiles {
		t, _ := p["nfType"].(string)
		byType[t]++
	}
	types := make([]string, 0, len(byType))
	for t, n := range byType {
		types = append(types, t+":"+strconv.Itoa(n))
	}
	sort.Strings(types)
	return []any{"nfs", len(profiles), "by_type", strings.Join(types, ",")}
}
