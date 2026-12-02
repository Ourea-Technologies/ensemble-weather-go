// SPDX-License-Identifier: BSD-2-Clause

package main

import (
	"strings"
	"testing"

	"oureawx.com/go/ensemble-weather/internal/stub"
)

func TestErrorHandling(t *testing.T) {
	out := stub.RunMain(t, main, nil)
	for _, want := range []string{
		"per-model breakdowns need Pro: `models` requires a Pro subscription.",
		"no key: Forecasts by coordinates need an API key.",
		"no key: PRO_REQUIRED",
		"no rate-limit headers",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("anonymous: no %q in:\n%s", want, out)
		}
	}
	out = stub.RunMain(t, main, map[string]string{"OUREA_API_KEY": "ow_example"})
	for _, want := range []string{
		"models: served (a Pro key)",
		"coordinates: served",
		"outside coverage: 45,10 is outside",
		"status 404, request stub-request; see https://docs.oureawx.com/features/errors/#outside_coverage",
		"rate limit: 599 of 600 left",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("with a key: no %q in:\n%s", want, out)
		}
	}
}
