# Improvements Log

## Completed (2026-03-04)

### Bug Fixes
1. **UTF-8 safe truncation** — `truncatedResult()` now walks back continuation bytes to avoid splitting multi-byte characters at the 128KB boundary
2. **Event zero-value timestamps** — `formatTimestamp()` returns empty string for zero-value times instead of "0001-01-01T00:00:00Z"
3. **Deterministic configmap keys** — `ListConfigMapsHandler` now sorts data keys alphabetically via `sort.Strings()`

### New Features
4. **`get_cronjob` tool** — fills the list/get symmetry gap; registered in register.go, tested with success/not-found/missing-params/managedFields subtests

### Code Quality
5. **`contextParamDesc` constant** — extracted duplicated context parameter description into `helpers.go` constant; all 16 resource tools now reference it
6. **`formatTimestamp()` helper** — centralized timestamp formatting in `helpers.go`

### Test Coverage
7. **22 tests → 62 subtests** (was 19 tests → 42 subtests)
8. Added missing namespace tests for: deployments, services, events, configmaps, jobs, cronjobs, ingresses
9. Added not-found + missing-params tests for: services, configmaps, jobs, ingresses
10. Added `TestGetCronJob` — success, not found, missing params, managedFields stripped
11. Added `TestContextRouting` — verifies multi-context client routing
12. Added `TestListPods/labelSelector_filters_pods` — verifies label filtering works
13. Added `TestListEvents/zero_timestamps_render_as_empty`
14. Added `TestListConfigMaps/data_keys_are_sorted`
15. Added `TestGetPod/managedFields_stripped`
16. Added `TestFormatTimestamp` — zero value + non-zero value
17. Added `TestTruncatedResult/utf8_multibyte_not_split`
18. Updated `TestReadonlyEnforcement` — now expects 17 tools
19. Updated `TestJSONOutputFormat` — includes `get_cronjob`

## Remaining Nice-to-Haves

- **Logging/observability** — handlers have no structured logging; consider `slog` for production
- **ClientFactory cache invalidation** — no way to clear stale clients after credential rotation
- **`ListContexts()` as method** — currently a package-level function, not tied to ClientFactory
- **`go.mod` Go version** — specifies `go 1.25.0` which is pre-release; may cause issues for some contributors
