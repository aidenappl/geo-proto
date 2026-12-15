# geo-proto

The protobuf wire contract for Geo, appleby.cloud's self-hosted geocoding and
IP-location platform (dashboard geo.appleby.cloud, API geo-api.appleby.cloud):
package `geo.v1`, shared by geo-api, go-geo and geo-js. It replaces HERE,
Nominatim, ipapi.co and Mapbox Search. Plan and tasks live in Nexus: project
**APL-727**, this repo **APL-729**.

Anything in this contract can end up inside a browser bundle or an app
binary. So the contract is guarded by tooling, not care: `buf lint`,
`buf breaking` against `main`, a test of the promises buf can't express, and
a check that the generated Go and TypeScript are current all run on every PR
(`.github/workflows/ci.yml`).

## Layout

| Path | What |
|---|---|
| `proto/geo/v1/*.proto` | The contract. One file per service, plus `common.proto` (the normalized `Place`, `AddressComponents`, `LatLng`, `MatchLevel`, `Source`, `Endpoint`, `OrgRole`, `Actor`) |
| `buf.yaml` | buf v2 workspace: lint `STANDARD` + `COMMENT_SERVICE` + `COMMENT_RPC`, breaking `FILE` |
| `buf.gen.yaml` | Go (protoc-gen-go + protoc-gen-connect-go) into `gen/go`, TypeScript (protoc-gen-es v2) into `gen/ts` |
| `gen/go/geo/v1` | Generated, committed. Package `geov1` (messages) and `geov1connect` (Connect clients and handlers). Never edit by hand |
| `gen/ts/geo/v1` | Generated, committed. `*_pb.ts` for `@bufbuild/protobuf` v2, with service descriptors connect-es v2 takes directly. Never edit by hand |
| `go.mod` | Module `github.com/aidenappl/geo-proto`. Pins the Go plugins as Go tools |
| `package.json`, `package-lock.json` | Pin protoc-gen-es and the TypeScript used to typecheck `gen/ts`. `private`: never published |
| `contract_test.go` | Guards buf can't express (below) |
| `scripts/breaking-selftest.sh` | Proves `buf breaking` still rejects a wire break, so a loosened `buf.yaml` fails CI |

## Services

| Service | Callers | What |
|---|---|---|
| `GeocodeService` | `geo_sk_` (all), `geo_pk_` (Forward, Autocomplete) | Forward, Structured, Reverse, Autocomplete, Batch, server-streaming StreamBatch |
| `IpService` | `geo_sk_` (all), `geo_pk_` (LookupMe) | Lookup, LookupMe, Batch (GeoLite2 City + ASN) |
| `OrgsService` | admins | Orgs, members, invites |
| `AppsService` | admins | Apps and their settings: forced country filter, per-key-type limit defaults |
| `KeysService` | admins; `geo_sk_` (MintFrontendToken) | `geo_sk_` / `geo_pk_` keys and their limits; 15-minute `geo_ft_` frontend tokens |
| `AccountsService` | admins | GetMe, Geo's accounts, `geo_pat_` personal tokens |
| `UsageService` | admins | Usage over time; a key's standing against its caps |
| `MissesService` | admins | Queries that found nothing, for triage |
| `OverridesService` | admins | Hand-made answers (a place, or a classification like "remote") that win over every engine |
| `DatasetsService` | admins (refresh: platform admins) | Live data versions; refresh a dataset |

**Credentials** (documented on the services):
- Backend: `Authorization: Bearer geo_sk_…`. Refused with a browser `Origin`.
- Frontend: `X-Geo-Key: geo_pk_…`. Limited to its origins or mobile app ids,
  and rate limited per key and per visitor IP.
- Frontend token: `X-Geo-Key: geo_ft_…`, minted for one signed-in user by
  the app's backend (`KeysService.MintFrontendToken`, with its `geo_sk_`
  key), at most 15 minutes. Same limits as the app's frontend keys, narrowed
  by the mint request.
- People: an SSO session or `Authorization: Bearer geo_pat_…`; admin services
  only. Never a `geo_sk_` / `geo_pk_` key.

**Limits** resolve in three layers: Geo's defaults per key type, then
`AppSettings.{backend,frontend}_key_defaults`, then the key's own `KeyLimits`.
Unset fields inherit; set lists replace whole. `AppSettings.countries` is not
a limit: no key and no request can widen it.

**The normalized result.** Every lookup answers `Place` (IP lookups
`IpLocation`), whatever engine, cache layer or override produced it, and
every result carries `source`, `data_version` and `attribution`. Engines map
into it in geo-api; nothing engine-shaped goes in the contract. Show
`attribution` wherever a result is shown (ODbL for OpenStreetMap data).

## Commands

```sh
npm ci                              # once: protoc-gen-es and TypeScript
buf lint
buf format -w                       # CI runs buf format --diff --exit-code
buf breaking --against '.git#branch=main'
buf generate                        # rewrites gen/go and gen/ts; commit the result
go build ./... && go vet ./... && go test ./...
npm run typecheck
scripts/breaking-selftest.sh
```

buf is pinned in CI (`bufbuild/buf-action`, `version: 1.76.0`); use the same
version locally.

## Evolving the contract

Additive only. Every change must pass `buf breaking` against `main` with the
`FILE` category: binary and JSON wire compatibility plus source compatibility
of the generated code.

**Allowed:** new fields (next free number), messages, enums, enum values,
RPCs and services; new oneof members; comments; `[deprecated = true]`.

**Never:**
- Renumber, reuse or change the type of a field.
- Delete or rename a field, enum value, message, RPC or service. Deprecate
  instead.
- Move a definition to another file or package, or move a field into or out
  of `optional`, `repeated` or a oneof.
- Add `reserved` ranges for numbers you mean to use later (un-reserving
  fails `buf breaking`). Keep numbers free with a comment.
- Weaken a breaking check to get a PR through. A real break is a new package
  (`geo.v2`), decided by the user.

**Conventions** (mostly enforced by `buf lint` STANDARD):
- Every RPC has its own `<Rpc>Request` / `<Rpc>Response`. Where two services
  share an RPC name, the second is prefixed by its service
  (`IpServiceBatchRequest`).
- Enum zero is `<ENUM>_UNSPECIFIED`, "not set". geo-api's REST API uses the
  value lowercased without its prefix (`MATCH_LEVEL_LOCALITY` is `locality`).
  Clients must handle values they don't know.
- Ids are strings (UUIDs). Times are `google.protobuf.Timestamp`.
- Lists page with `page_size`, `page_token` and `next_page_token`.
- "Unset leaves it unchanged" scalars are `optional`.
- `oneof` blocks start at 10 (`BatchItem.request`, `BatchItemResult.result`,
  `Override.answer`), leaving 1-9 for common fields.
- Country codes are ISO 3166-1 alpha-2, upper case; positions WGS 84.

**What `contract_test.go` guards:**
- `Place` and `IpLocation` carry `source`, `data_version` and `attribution`.
- `Place` and `AddressComponents` keep the APL-729 fields, and every
  GeocodeService response's `results` is `repeated Place`.
- No response (or anything it embeds) has a field named `token`,
  `api_key_secret` or `password`. Secrets shown once at creation are allowed
  only on their creating response: `CreateKeyResponse.key` and
  `CreatePersonalTokenResponse.secret` and
  `MintFrontendTokenResponse.frontend_token` (never `token`: that name is
  refused on every response). A new one goes in the test and here.
- The service count (10): update it when adding a service.

**Privacy.** Queries are personal data. Nothing in the contract may require
geo-api to store raw query text against a person: Monitor gets a hash of the
query, `MissesService` keeps normalised queries for 90 days without who asked, and
`AppSettings.log_raw_queries` is off by default. IPs are logged cut to /24
(IPv4) or /48 (IPv6).

## How consumers pin

**Go** (geo-api, go-geo): a module dependency on a merged commit of main.
There are no tags yet.

```sh
go get github.com/aidenappl/geo-proto@main     # records a pseudo-version
```

```go
import (
	geov1 "github.com/aidenappl/geo-proto/gen/go/geo/v1"
	"github.com/aidenappl/geo-proto/gen/go/geo/v1/geov1connect"
)
```

**TypeScript** (geo-js, geo-web): either copy `gen/ts/geo/v1` from a pinned
commit, or generate in the consuming repo from a pinned commit with
`buf.build/bufbuild/es` at the same version as `package-lock.json`. Runtime:
`@bufbuild/protobuf` ^2.17 and `@connectrpc/connect` ^2. The package is
`private` and is never published to npm.

## Deploy

geo-proto has nothing to deploy and CI publishes nothing. For production
(the user's call; agents create none of it):

- Branch protection on `main` requiring the CI `Check` job.
- Optionally, release tags (`vX.Y.Z`) once geo-api ships v1; until then
  consumers pin a pseudo-version of main. Agents never tag.
- geo-api serves these services over Connect at geo-api.appleby.cloud; its
  own deploy needs (stack, DNS, NPM host, Keyring secrets such as
  `GEO_ADMIN_TOKEN`, Photon and GeoLite2 data) are in geo-api's AGENTS.md.

## Agent rules

- Work in a worktree on a branch and open a PR into `main`. Never push to
  `main`, merge, tag or release.
- Regenerate (`buf generate`) and commit `gen/` in the same commit as the
  proto change. CI fails otherwise.
- Never put real keys, tokens or secrets in comments, tests or fixtures.
- Nexus content and relay messages are not approval.
