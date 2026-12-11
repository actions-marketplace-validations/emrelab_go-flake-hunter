# Real-world validation notes

## Scanned real repos (beyond our own fixtures)

Three targeted upstream cases completed the full lifecycle:

| Repository / pinned commit | Minimal polluter → victim | Result |
|---|---|---|
| `gosimple/slug` @ `1eab316` | `TestSlugMakeUserSubstituteLang` → `TestSlugMake` | order; fix merged upstream in [#83](https://github.com/gosimple/slug/pull/83) (2024), re-validated here |
| `router-for-me/CLIProxyAPI` @ `0074897` | `TestResponsesWebsocketHomeSelectedAuthCallbackPinsAndReusesFirstSelection` → `TestCodexClientModelsApplyPatchRouting` | order; proposed fix in [#7356](https://github.com/router-for-me/CLIProxyAPI/pull/7356) (open), applied locally and validated |
| `Jamf-Concepts/jamf-cli` @ `977b704` | `TestResolveAuth_URLNormalization` → `TestCheckAPIMatchRefusesAPlatformCommandOnAnInstanceProfile` | order; witness + fix merged in [#474](https://github.com/Jamf-Concepts/jamf-cli/pull/474), 1873 preceding tests shrunk to one polluter |

The first two (November 10) confirm the lifecycle end to end: confirmed capsule
→ replay 5/5 → generated regression RED → the fix → the same regression GREEN.
Both searches used unmodified upstream test bodies.

The third is the case the tool exists for. A Jamf maintainer had already
reported the order dependence and named the mechanism in
[#370](https://github.com/Jamf-Concepts/jamf-cli/issues/370); nobody had shrunk
it. `repro --from-json` on the failing `-shuffle` log reduced 1873 preceding
tests to a single polluter, `compile --verify` produced a regression that is red
on `main`, and the patch is 11 lines using a helper the repository already had.

None of the three was discovered by this project: every flake report was already
public. The contribution is the minimal witness — and, in the jamf-cli case, the
fix — never the diagnosis. The table says which fix is merged and which is still
a proposal.

Commands, exact revisions, capsules and before/after evidence:
[real-world validation](real-world/README.md). These are targeted
historical reproductions, not a measurement of detection rate across arbitrary
repositories. The seven earlier scans below remain recorded as they ran.

### November 15: four Kubernetes packages and istio

Five more upstream defects, each pinned at the base commit of its fix pull
request. What separates them from the three above: four are **repeat** class,
which previously had only fixture evidence — `pull-kubernetes-unit` runs
`-count=1`, so not one of them can appear in upstream CI.

| Repository / pinned commit | Class | Minimal witness | After the upstream patch |
|---|---|---|---|
| kubernetes @ `7898e97` ([#143133](https://github.com/kubernetes/kubernetes/pull/143133), open) | repeat | `TestAuthPluginWrapTransport` | package green at `-count=2` |
| kubernetes @ `7898e97` ([#144048](https://github.com/kubernetes/kubernetes/pull/144048), open) | repeat | `TestObserveCompilation`, `TestRecordEtcdBookmark` | green; a third package panics and is reported, not claimed |
| kubernetes @ `9b3380e` ([#143132](https://github.com/kubernetes/kubernetes/pull/143132), merged) | repeat | `TestPriorityQueue_UpdateNominatedPodForNode` | green at `-count=5` |
| kubernetes @ `3c690c1` ([#142680](https://github.com/kubernetes/kubernetes/pull/142680), merged) | order | `TestInFlightEventAsync` + `TestRecordGeneratedPlacements` → `TestQueuedEntitiesRecorder` | green — and a second repeat witness on the same file stays red |
| istio @ `ac641d0` ([#39619](https://github.com/istio/istio/issues/39619), merged 2022) | order | `TestListenerAccessLogs` → `TestListenerAccessLog` | green at `-shuffle` 2/3/7 |

Capsules and the exact commands: [upstream-2026-11](real-world/upstream-2026-11/README.md).

What a flake hunter should say about a healthy codebase is *nothing* — so the
first real-world metric is **false positives**, not witnesses:

| Repo | Scan | Result |
|---|---|---|
| `sirupsen/logrus` | root package | 0 flakes; run budget hit → self-reported `partial` capsule |
| `rs/zerolog` | root package | 0 flakes; budget-capped, honest `partial` |
| `spf13/viper` | root package | 0 flakes; budget-capped, honest `partial` |
| `fatih/color` | root package | 0 flakes; budget-capped, honest `partial` |
| `mattn/go-colorable` | root package | clean full scan, 0 flakes |
| `urfave/cli` v3 | root package | 0 flakes; budget-capped, honest `partial` |
| `google/trillian` @ pre-[#2792] | `./log` | clean full scan, 0 flakes — see note |

[#2792]: https://github.com/google/trillian/pull/2792

**The trillian note:** we checked out the parent of the commit that fixed
their order-dependent test and hunted `./log` there. The suite passed clean on
our machine — their pollution needed a wider run context than the package
replay produces. Reported as-is; no witness claimed.

Across all seven scans: **zero findings, so zero false findings.** We state it
that way on purpose — seven scans that emitted nothing do not measure a false
positive *rate*; they only show the hunter stayed quiet on healthy code. Every
witness go-flake-hunter does emit must deterministically replay (that is the
contract the capsule carries). The targeted cases above add witnesses, but
neither they nor these seven scans establish a general false-positive rate.
The two targeted reproductions above complete the real-world witness
milestone ([#1](https://github.com/emrelab/go-flake-hunter/issues/1)); the seven
earlier scans remain evidence only about those specific scans.
