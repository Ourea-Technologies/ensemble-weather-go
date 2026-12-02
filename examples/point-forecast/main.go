// SPDX-License-Identifier: BSD-2-Clause

// Point forecast: a forecast at coordinates with an explicit elevation (the
// top of a ski lift), with a free API key (1,000 coordinate forecasts a
// month). Make one at https://oureawx.com/account and export it as
// OUREA_API_KEY; without one the example says so and exits.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	ew "oureawx.com/go/ensemble-weather"
)

func main() {
	apiKey := os.Getenv("OUREA_API_KEY") // free API key, 1,000 coordinate forecasts a month
	if apiKey == "" {
		fmt.Println("point-forecast: set OUREA_API_KEY to your free API key to run this example")
		return
	}
	client := ew.NewClient(ew.WithAPIKey(apiKey))

	at := ew.Point{Lat: 45.3311, Lon: -121.6649, ElevationM: ew.Ptr(2050.0)}
	f, err := client.GetPointForecast(context.Background(), at, &ew.ForecastParams{MaxHours: 48})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s, %d members from %d models (run %s)\n",
		f.Location.Name, f.ModelRun.TotalMembers, len(f.ModelRun.Models), f.ModelRun.InitializedAt.Format("2006-01-02 15Z"))
	wind := f.Units.For(ew.WindSpeed).Symbol()
	for _, hour := range f.Series.Timeseries {
		median, ok := hour.Ensemble.WindSpeed.Median()
		if !ok {
			continue
		}
		fmt.Printf("%s  wind median %.1f %s", hour.ValidTime.Format("Mon 15:04"), median, wind)
		if r, ok := hour.Ensemble.WindSpeed.Range80(); ok {
			fmt.Printf(" (p10-p90 %s)", r)
		}
		fmt.Println()
	}
	if f.RateLimit != nil {
		fmt.Printf("rate limit: %d of %d left\n", f.RateLimit.Remaining, f.RateLimit.Limit)
	}
}
