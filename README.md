# geo-proto

The protobuf wire contract for Geo, appleby.cloud's self-hosted geocoding and
IP-location platform: package `geo.v1`, served by
[geo-api](https://geo-api.appleby.cloud) over Connect (gRPC, gRPC-Web and
Connect JSON), and used by go-geo and geo-js.

| Service | For | What |
|---|---|---|
| `GeocodeService` | backends (`geo_sk_`), browsers and apps (`geo_pk_`) | Forward, structured and reverse geocoding, autocomplete, batch and streaming batch |
| `IpService` | backends, browsers (`LookupMe`) | Locate an IP address, the caller's own, or many |
| `OrgsService`, `AppsService`, `KeysService`, `AccountsService` | admins | Tenants, members, apps, keys and their limits, accounts and `geo_pat_` tokens |
| `UsageService`, `MissesService`, `OverridesService`, `DatasetsService` | admins | Usage and quotas, misses, hand-made answers, data versions |

Every lookup answers the same normalized `Place`: label, address components,
position, bbox, match level and confidence, plus the `source`,
`data_version` and `attribution` it came from.

## Use it

**Go:**

```sh
go get github.com/aidenappl/geo-proto@main
```

```go
import (
	geov1 "github.com/aidenappl/geo-proto/gen/go/geo/v1"
	"github.com/aidenappl/geo-proto/gen/go/geo/v1/geov1connect"
)

client := geov1connect.NewGeocodeServiceClient(http.DefaultClient, "https://geo-api.appleby.cloud")
```

Most Go backends should use go-geo instead.

**TypeScript:** `gen/ts` is generated for `@bufbuild/protobuf` v2 and
connect-es v2 (see AGENTS.md, "How consumers pin").

## Develop

```sh
npm ci
buf lint && buf format -w
buf generate                     # commit gen/ with the proto change
go build ./... && go test ./... && npm run typecheck
buf breaking --against '.git#branch=main'
```

Changes are additive only; CI fails any wire- or source-breaking change. See
[AGENTS.md](AGENTS.md).

## License

MIT
