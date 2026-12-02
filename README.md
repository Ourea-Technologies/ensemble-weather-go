# ensemble-weather-go

Official Go SDK for the [Ourea](https://oureawx.com) probabilistic weather API.

[![CI](https://github.com/Ourea-Technologies/ensemble-weather-go/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Ourea-Technologies/ensemble-weather-go/actions/workflows/ci.yml?query=branch%3Amain)
[![Security](https://github.com/Ourea-Technologies/ensemble-weather-go/actions/workflows/security.yml/badge.svg?branch=main)](https://github.com/Ourea-Technologies/ensemble-weather-go/actions/workflows/security.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/oureawx.com/go/ensemble-weather.svg)](https://pkg.go.dev/oureawx.com/go/ensemble-weather)
[![Version](https://img.shields.io/github/v/tag/Ourea-Technologies/ensemble-weather-go?sort=semver&label=version)](https://pkg.go.dev/oureawx.com/go/ensemble-weather?tab=versions)
[![Go](https://img.shields.io/github/go-mod/go-version/Ourea-Technologies/ensemble-weather-go?label=go)](go.mod)
[![Licence: BSD-2-Clause](https://img.shields.io/badge/licence-BSD--2--Clause-blue.svg)](LICENSE)
[![Docs](https://img.shields.io/badge/docs-docs.oureawx.com-informational)](https://docs.oureawx.com/go)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/Ourea-Technologies/ensemble-weather-go/badge)](https://scorecard.dev/viewer/?uri=github.com/Ourea-Technologies/ensemble-weather-go)

## Install

```sh
go get oureawx.com/go/ensemble-weather@v0.1.0
```

## Quickstart

A forecast at any coordinates in the forecast domain (CONUS), with a free API
key. Create an account at https://oureawx.com/register, then make a key at
https://oureawx.com/account, and export it:

```sh
export OUREA_API_KEY=ow_...
```

Save this as `main.go` in a new module (`go mod init example`, then the
`go get` above) and `go run .`:

```go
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
```

This is [`examples/point-forecast/main.go`](examples/point-forecast/main.go)
without its header comment; CI runs it. A free key gets **1,000 forecasts by
coordinates per UTC calendar month**, shared by the account's keys. Past
that, the call returns an `*ew.Error` with `Code == "MONTHLY_QUOTA_EXCEEDED"`
(a `429`, so `errors.Is(err, ew.ErrRateLimited)`) until 00:00 UTC on the 1st;
its `RetryAfter` is the time until then. A Pro key is unmetered.

### No key: named locations

No signup and no key: forecasts for named locations (ski areas, passes,
towns) are open to anonymous calls. This one prints Mt. Hood Meadows' next
24 hours' temperature as a range (p10 to p90) and the chance of at least 6 in
(15 cm) of snow in the next 24 hours:

```go
package main

import (
	"context"
	"fmt"
	"log"

	ew "oureawx.com/go/ensemble-weather"
)

func main() {
	client := ew.NewClient()

	f, err := client.Forecast(context.Background(), "or/mt-hood-meadows", &ew.ForecastParams{
		Chances: []ew.Chance{
			{Variable: ew.Snowfall, Op: ew.AtLeast, Threshold: ew.Inches(6), Window: ew.Hours(24)},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	unit := f.Units.For(ew.Temperature).Symbol()
	for _, hour := range f.Series.Timeseries {
		if r, ok := hour.Ensemble.Temperature.Range80(); ok {
			fmt.Printf("%s  %s %s\n", hour.ValidTime.Format("Mon 15:04 MST"), r, unit)
		}
	}
	for _, c := range f.Probabilities {
		if c.Value != nil {
			fmt.Printf("Chance of >= %g %s of snow in %d-%d h: %.0f%% (%d members)\n",
				c.Threshold, c.ThresholdUnit.Symbol(), c.WindowStartHours, c.WindowEndHours, *c.Value*100, c.Members)
		}
	}
}
```

This is [`examples/quickstart/main.go`](examples/quickstart/main.go) without
its header comment; CI runs it on every change.

## Authentication

Pass a key to the constructor, or set `OUREA_API_KEY` and call
`NewClient()` with no options:

```go
client := ew.NewClient(ew.WithAPIKey("ow_..."))
```

| | Anonymous | Free key | Pro key |
|---|---|---|---|
| Named-location forecasts, current conditions, alerts | yes, 10-day (240 h) horizon | yes, 10-day (240 h) horizon | yes, 15-day (360 h) horizon |
| Forecasts at coordinates (`GetPointForecast`) | no (`PRO_REQUIRED`) | 1,000 per month | yes, unmetered |
| Current conditions and alerts at coordinates | no | no | yes |
| Per-model breakdowns, historical runs | no | no | yes |
| Ensemble members | pooled view | pooled view | every variable |
| Snow trend (`SnowTrend`) | no (`PLUS_REQUIRED`) | no (`PLUS_REQUIRED`; a Plus key works) | yes |

Get a key: create an account at https://oureawx.com/register, then make a
key at https://oureawx.com/account. The free key's 1,000 forecasts by
coordinates reset at 00:00 UTC on the 1st of each month; past them the API
answers `429 MONTHLY_QUOTA_EXCEEDED`. A key on a Plus or Founder account is
a Free key for forecasts by coordinates.

Plans and limits: https://oureawx.com/pricing. The key is sent only as
`X-API-Key`, only to the configured base URL, and never appears in errors,
logs or `fmt` output. Search, catalog details, composition and attribution are sent
without the key so every caller shares one edge-cache entry;
`WithKeyOnOpenRoutes()` sends it there too.

## Probabilities, not single numbers

Every forecast value is a distribution, `Quantiles`, computed by the server
from the full ensemble (up to five weather models). Ask the server for the
number you need; the SDK never sums, averages or interpolates quantiles
itself, because only the server has every member. (Summing hourly medians,
for instance, does not give the median storm total.) More:
https://docs.oureawx.com/concepts/probabilities.

**A chance**, with its reference class (variable, threshold, window, members):

```go
f, err := client.Forecast(ctx, "or/mt-hood-meadows", &ew.ForecastParams{
	Chances: []ew.Chance{
		{Variable: ew.Snowfall, Op: ew.AtLeast, Threshold: ew.Inches(12), Window: ew.Hours(72)},
		{Variable: ew.Temperature, Op: ew.AtMost, Threshold: ew.Fahrenheit(32), Window: ew.HoursBetween(6, 18), Aggregation: ew.AggregationAll},
	},
})
// f.Probabilities[i] answers Chances[i] (matched by the term the server echoes, never by position);
// Value is nil (never 0) when the server cannot answer, with the reason in NullReason.
```

**A window total**, the distribution of each member's own total:

```go
f, err := client.Forecast(ctx, "or/mt-hood-meadows", &ew.ForecastParams{
	Totals: []ew.Total{{Variable: ew.Snowfall, Window: ew.Hours(72)}},
})
if q := f.WindowTotals[0].Quantiles; q != nil {
	median, _ := q.Median()
	r, _ := q.Range80() // p10..p90
	fmt.Println(median, r, f.WindowTotals[0].Unit.Symbol())
}
```

**Quantiles**: the percentiles the server sent, as pointers (nil means
absent), with the served ranges as views:

```go
t := f.Series.Timeseries[0].Ensemble.Temperature
median, ok := t.Median() // p50: the median, not "the forecast"
r80, ok := t.Range80()   // p10..p90
r50, ok := t.Range50()   // p25..p75
```

Thresholds may carry any unit (`ew.Inches`, `ew.Celsius`, `ew.MilesPerHour`,
...); the SDK converts your threshold to the request's units with exact
factors and rounds it as the server does. Response values are never
converted: choose the unit system and the server converts.

| Units | Temperature | Precipitation, snowfall | Wind | Heights |
|---|---|---|---|---|
| `ew.UnitsMetric` (default) | °C | mm | m/s | m |
| `ew.UnitsImperial` | °F | in | mph | ft |
| `ew.UnitsKelvin` | K | mm | m/s | m |

## Names that differ from the API's JSON

Struct fields are the JSON names in Go case (`valid_time` is `ValidTime`),
except where a JSON field repeats a word of the type holding it and would
read twice (`f.Forecast.Forecast`, `p.Probability`). Those take the names of
one table shared by every Ourea SDK (ensemble-weather-spec BEHAVIOR.md 3.0);
the struct tag keeps the JSON name, so `encoding/json` maps them both ways,
and each field's doc comment starts with its JSON name. The GeoJSON routes
(`AlertOutlines`, `AvalancheZones`) are passed through untouched: an
avalanche zone's `Properties.ForecastURL` stays `forecast_url`.

| Type | JSON field | Go field |
|---|---|---|
| `ForecastResponse` | `forecast` | `Series` |
| `ForecastResponse` | `elevation_forecasts` | `Elevations` |
| `CurrentResponse` | `current` | `Now` |
| `CurrentConditions` | `condition` | `Code` |
| `CurrentConditions` | `condition_text` | `Text` |
| `CurrentConditions` | `condition_icon` | `Icon` |
| `CurrentStation` | `station_id` | `ID` |
| `ProbabilityResult` | `probability` | `Value` |
| `ProbabilityThresholds` | `daily_precipitation_probability` | `DailyPrecipitation` |
| `ProbabilityThresholds` | `daily_precipitation_occurrence_probability` | `DailyPrecipitationOccurrence` |
| `ProbabilityThresholds` | `daily_snow_probability` | `DailySnow` |
| `WindowTotal` | `window_start_hours` | `StartHours` |
| `WindowTotal` | `window_end_hours` | `EndHours` |
| `ModelMembers` | `members` | `Items` |
| `MemberForecast` | `member_id` | `ID` |
| `MemberPlume` | `members` | `Pool` |
| `AlertsResponse` | `alerts` | `Items` |
| `AlertsResponse` | `alert_count` | `Count` |
| `LocationsResponse` | `locations` | `Items` |
| `NearbyLocationsResponse` | `location` | `Origin` |
| `NearbyLocationsResponse` | `locations` | `Items` |
| `NearbyPointResponse` | `locations` | `Items` |
| `RunsResponse` | `runs` | `Items` |
| `ElevationForecast` | `elevation` | `Height` |
| `ElevationSummary` | `elevation` | `Height` |
| `SnowTrendElevation` | `elevation` | `Height` |
| `CatalogElevation` | `elevation_m` | `HeightM` |
| `CatalogStation` | `source_station_id` | `SourceID` |
| `CatalogStation` | `station_status` | `Status` |
| `CatalogStation` | `station_url` | `URL` |
| `CatalogNearbyStation` | `station_status` | `Status` |
| `CatalogTemplate` | `template_variant` | `Variant` |
| `CatalogContentEntry` | `resolved_locale` | `Locale` |
| `SensorObservation` | `observation_time` | `ObservedAt` |
| `PassHour` | `snow_level_above_pass` | `SnowLevelMargin` |
| `PassStatusSegment` | `status` | `State` |
| `PassStatusSegment` | `status_text` | `Text` |
| `AvalancheForecast` | `forecast_url` | `URL` |
| `SeasonTotal` | `total` | `Amount` |
| `SnowTrendDay` | `snow` | `Amount` |
| `Error` | `error` | `Code` |

## Every route

| Method on `*Client` | Route | Access |
|---|---|---|
| `Forecast`, `GetPointForecast` | a named location's forecast; one at coordinates | anonymous; key (Free: 1,000 a month) |
| `Current`, `GetPointCurrent` | current conditions (a mountain pass also gets `Pass`) | anonymous; Pro |
| `Alerts`, `GetPointAlerts` | active alerts | anonymous; Pro |
| `Nearby`, `GetPointNearby` | nearby locations | anonymous |
| `Search` | search by name, optionally `Sort` by a metric and `Near` a point | anonymous |
| `Explore`, `AllExplore` | places ranked by a metric (`ExploreSnow5d`, `ExploreBaseDepth`, `ExploreSeasonPrecip`, ...) | anonymous |
| `Season` | observed season-to-date precipitation and snowfall | anonymous |
| `SnowTrend` | each recent run's daily snowfall, run by run | Plus or Pro |
| `Snowpack`, `SnowpackPlume` | the modelled snowpack and its snow-depth plume (beta) | anonymous |
| `AlertOutlines`, `AvalancheZones` | GeoJSON for maps: alert outlines, avalanche zones and ratings | anonymous |
| `Locations`, `AllLocations` | every location, or a state's, paged | anonymous |
| `CatalogLocations`, `AllCatalogLocations`, `CatalogLocation`, `CatalogStations`, `AllCatalogStations`, `CatalogStation` | the catalog | anonymous |
| `Runs`, `Composition`, `Attribution` | served runs, the blend's models and members, data credits | anonymous |

`Members: ew.MembersAsPlume` on a forecast returns the plume view: columns
in `f.Series.Plume`, ready to draw. `ew.MembersOn` puts each hour's members
in `TimeSeriesPoint.Members`.

## More examples

Each is a complete program; run it with `go run ./examples/<name>`.

| Example | Shows |
|---|---|
| [point-forecast](examples/point-forecast/main.go) | the quickstart above: a forecast at coordinates with elevation (free key from `OUREA_API_KEY`) |
| [quickstart](examples/quickstart/main.go) | a named location, anonymous (no key) |
| [chance-of-snow](examples/chance-of-snow/main.go) | several `Chance` terms in one call, with windows and member counts |
| [storm-total](examples/storm-total/main.go) | `Total` window distributions for precipitation and snowfall |
| [search-and-catalog](examples/search-and-catalog/main.go) | search, then page through the catalog with the cursor |
| [current-and-alerts](examples/current-and-alerts/main.go) | current conditions and active alerts for a location |
| [error-handling](examples/error-handling/main.go) | `PRO_REQUIRED` on a Pro-only option (`Models: true`), recognising `MONTHLY_QUOTA_EXCEEDED`, an out-of-coverage error by its code; reading rate-limit state |
| [units](examples/units/main.go) | the same forecast in metric and imperial |
| [snow-report](examples/snow-report/main.go) | `Explore` rankings, a season to date, and the run-by-run snow trend |

On Go 1.23+, list calls also come as iterators that follow the cursor:

```go
for loc, err := range client.AllCatalogLocations(ctx, nil) {
	if err != nil {
		return err
	}
	fmt.Println(loc.Key())
}
```

## Errors, retries and rate limits

Every call returns `error`; failures are `*ew.Error` values with `Status`,
`Code` (the API's code, kept verbatim), `Message`, `RequestID`, `DocURL` (the
code's page in the API docs), `Param` (the parameter a 400 is about),
`NearestLocation` (on a `PRO_REQUIRED` from a coordinate route, a nearby
location that needs no key), `RetryAfter` and `RateLimit`. Test the category with `errors.Is` and a sentinel, and read
the details with `errors.As`:

```go
_, err := client.GetPointForecast(ctx, ew.Point{Lat: 45.0, Lon: 10.0}, nil)
var apiErr *ew.Error
switch {
case errors.As(err, &apiErr) && apiErr.Code == ew.CodeOutsideCoverage:
	// outside the forecast domain
case errors.Is(err, ew.ErrRateLimited):
	time.Sleep(apiErr.RetryAfter)
}
```

Sentinels: `ErrAuthentication`, `ErrPermission`, `ErrNotFound`,
`ErrInvalidRequest`, `ErrOutsideCoverage`, `ErrRateLimited`,
`ErrUnavailable`, `ErrConnection`, and `ErrUsage` (refused before sending,
such as an invalid `Chance`).

Connection errors (except TLS verification failures), 429, 502, 503 and 504
are retried twice by default (`WithMaxRetries`), with full-jitter backoff; a
429, 503 or 504 `Retry-After` is honoured exactly when it is 60 s or less, and
returned in `RetryAfter` when it is longer, so `MONTHLY_QUOTA_EXCEEDED`,
whose `Retry-After` is the time until the month turns, is returned at once
rather than waited out. Nothing else is retried. Each
attempt times out after 30 s (`WithTimeout`), and `ctx` bounds the whole call.

Every result embeds `ResponseMeta`: `f.RateLimit` holds the response's
`RateLimit-*` headers (nil on edge-cacheable responses, which carry none),
and `f.Revalidated` reports a `304` served from the client's ETag cache
(256 entries / 32 MiB in memory by default; `WithCache` replaces or, with
nil, disables it).

## Documentation

- Guides: https://docs.oureawx.com
- This SDK's guide: https://docs.oureawx.com/go
- API reference for this package: https://pkg.go.dev/oureawx.com/go/ensemble-weather
- The OpenAPI contract (API v1): [ensemble-weather-spec](https://github.com/Ourea-Technologies/ensemble-weather-spec), pinned here in [`spec/`](spec/)

This SDK targets API contract v1. Its own version (0.x) is independent of the
API version.

## Supported versions

Go 1.22 and the two latest Go releases, all tested in CI. The iterators
(`AllLocations`, `AllCatalogLocations`, `AllCatalogStations`, `AllExplore`) need Go 1.23;
the page calls work on every supported version. The SDK uses only the
standard library.

## Contributing, security, licence

- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md)
- Security: report vulnerabilities privately, as [SECURITY.md](SECURITY.md) describes
- Licence: [BSD-2-Clause](LICENSE)
