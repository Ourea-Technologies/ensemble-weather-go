// SPDX-License-Identifier: BSD-2-Clause

// Error handling: a Pro-only option refused with PRO_REQUIRED, the free key's
// monthly coordinate allowance (MONTHLY_QUOTA_EXCEEDED), an out-of-coverage
// error by its code, error categories with errors.Is, and the rate-limit
// state. Runs with or without OUREA_API_KEY (a free API key, 1,000 coordinate
// forecasts a month).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	ew "oureawx.com/go/ensemble-weather"
)

func main() {
	ctx := context.Background()
	client := ew.NewClient() // OUREA_API_KEY, if set, is used

	// A Pro-only option: per-model breakdowns. A free key or no key gets
	// 403 PRO_REQUIRED; a Pro key gets the forecast.
	_, err := client.Forecast(ctx, "or/mt-hood-meadows", &ew.ForecastParams{Models: true})
	var apiErr *ew.Error
	switch {
	case err == nil:
		fmt.Println("models: served (a Pro key)")
	case errors.As(err, &apiErr) && apiErr.Code == ew.CodeProRequired:
		fmt.Println("per-model breakdowns need Pro:", apiErr.Message)
	default:
		log.Fatal(err)
	}

	// A forecast by coordinates. A free key has 1,000 a month; past that the
	// API answers 429 MONTHLY_QUOTA_EXCEEDED until 00:00 UTC on the 1st, and
	// RetryAfter is the time until then. With no key it is PRO_REQUIRED,
	// which may name a nearby location that needs no key.
	_, err = client.GetPointForecast(ctx, ew.Point{Lat: 45.33, Lon: -121.67}, nil)
	switch {
	case err == nil:
		fmt.Println("coordinates: served")
	case errors.As(err, &apiErr) && apiErr.Code == "MONTHLY_QUOTA_EXCEEDED":
		fmt.Printf("monthly coordinate allowance used up; resets in %s\n", apiErr.RetryAfter)
	case errors.Is(err, ew.ErrRateLimited):
		fmt.Printf("rate limited; retry after %s\n", apiErr.RetryAfter)
	case errors.Is(err, ew.ErrPermission):
		if near := apiErr.NearestLocation; near != nil {
			fmt.Printf("no key: try %s (%s, %.1f km away) without a key\n", near.URL, near.Slug, near.DistanceKm)
		} else {
			fmt.Println("no key:", apiErr.Message)
		}
	default:
		log.Fatal(err)
	}

	// Northern Italy is outside the forecast domain (CONUS).
	_, err = client.GetPointForecast(ctx, ew.Point{Lat: 45.0, Lon: 10.0}, nil)
	switch {
	case errors.As(err, &apiErr) && apiErr.Code == ew.CodeOutsideCoverage:
		fmt.Printf("outside coverage: %s (status %d, request %s; see %s)\n", apiErr.Message, apiErr.Status, apiErr.RequestID, apiErr.DocURL)
	case errors.Is(err, ew.ErrPermission): // no key: PRO_REQUIRED comes first
		fmt.Println("no key:", apiErr.Code)
	case errors.Is(err, ew.ErrRateLimited):
		fmt.Printf("rate limited; retry after %s\n", apiErr.RetryAfter)
	case err != nil:
		log.Fatal(err)
	}

	f, err := client.Forecast(ctx, "or/mt-hood-meadows", nil)
	if err != nil {
		log.Fatal(err)
	}
	if rl := f.RateLimit; rl != nil {
		fmt.Printf("rate limit: %d of %d left, resets in %d s (policy %s)\n", rl.Remaining, rl.Limit, rl.Reset, rl.Policy)
	} else {
		fmt.Println("no rate-limit headers: this anonymous response is shared at the edge cache")
	}
}
