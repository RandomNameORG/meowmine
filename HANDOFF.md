# Meowmine Handoff

Updated: 2026-07-09 (America/Los_Angeles)

## Repository State

- Working directory: `/Users/jacksonc/i/kitten-crypto-mining-ventures`
- Branch: `logo/concepts`
- HEAD: `e931f92` (`Merge pull request #32 from RandomNameORG/feat-2d-assets`)
- The worktree is intentionally dirty. Nothing from this work has been staged,
  committed, pushed, or opened as a PR.
- At handoff time the rebuilt Web app is listening on
  `http://localhost:8080` (PID `30578`). Restart with
  `./bin/meowmine-web -addr=:8080` after rebuilding.

Pre-existing untracked work that was not created or modified for the idle-game
engine work:

- `assets/logo/`
- `tools/logo-studio/`
- root `meowmine-web`

Do not remove or rewrite those paths while landing the engine/frontend work.
`.reference/blazor-clicker` is a gitignored research checkout.

## Product Direction

- Keep one Go game engine and one save/version line.
- CLI, Web, curve tests, and a future WASM adapter must use the same commands,
  time model, catalogs, and state transitions.
- TypeScript/React owns rendering and interaction, not game formulas.
- Tailwind CSS v4 is the frontend styling entry point. The remaining custom CSS
  is imported through `src/tailwind-overrides.css` for canvas/layout behavior.
- The target is an office-idle game: useful progress with hourly or less
  frequent check-ins, no dead fleet after an unattended workday, and no large
  advantage from watching the screen every five minutes.
- For curve exploration, keep the simple `--time-scale` model requested by the
  user. Do not reintroduce the discarded subprocess-worker orchestration.

The design and measured baseline are in
`docs/research/office-idle-single-engine.md`.

## Implemented

### Shared Core Contract

- Added `game.Command` and `State.ApplyCommand` in
  `packages/core/game/command.go`.
- Web API actions, CLI TUI actions, and curve policies now dispatch that same
  command contract. Reset/retire remain host lifecycle operations where they
  replace the current `State`.
- Added `State.NowUnix()`. Shipping, modifiers, events, research, mercenaries,
  rate/countdown queries, venting, pause, pump-and-dump, and logs now follow the
  state clock instead of independently calling wall time.
- Added `NewFirstRunState()` so deterministic balance tests do not inherit the
  developer machine's prestige data.
- Legacy efficiency is snapshotted on `State` at creation/load instead of
  reading `legacy.json` for every GPU rate calculation. This removed the main
  simulation hot path. Buying the efficiency legacy perk refreshes the current
  state through the shared command dispatcher.
- GPU/room/event/skill catalogs have read-only ID indexes for hot lookups.

### Event And Idle Safety

- Corrected event cadence from a measured 58.5 events/hour to the intended
  approximately one event every 5-10 minutes.
- Added `MaybeFireEventWindow(seconds)` for statistically scaled event rolls in
  batched curve previews. A batch can resolve at most one event, so it is not an
  exact replacement for per-second event sequencing.
- Theft, damage, overclock damage, and room-fire events cannot remove or break
  the last running GPU.
- Natural wear cannot kill the last running GPU either: it pins at 0 hours and
  "limps" at half output (`wornOutEarnFactor` in `tick.go`) until repaired.
  A limping rig is repairable through every repair path (`RepairGPU`,
  `RepairAllBroken`, the auto-repair skill chain, and the web `Repairable`
  flag), logs `log.gpu.wornout` once on transition, and is queryable via
  `State.GPUWornOut`. Invariant locked by
  `TestSimUnattended24hKeepsLastRigAlive` (24h unattended, seeds 1-3: at least
  one running GPU every tick plus positive final-hour output) and
  `TestRepairWornOutLimpingGPU` in `sim_test.go`.

### Order Queue

- Added a FIFO order queue (`packages/core/game/queue.go`, `State.Queue`,
  save-compatible via `omitempty`). One check-in can schedule up to
  `MaxQueueLen` (8) risk-free spend-BTC orders — `buy_gpu`, `repair_gpu`,
  `unlock_room` — which Tick executes automatically once affordable
  (idle-safety rule 6). Upgrades stay manual because of the brick chance.
- Semantics: strict FIFO (a waiting head blocks later orders), wait on
  not-yet-affordable / no-slot / not-yet-broken, drop with a log entry when
  the target vanishes. A single offline catch-up Tick drains the whole
  affordable block. A pre-queued `repair_gpu` waits for the breakage — a
  one-shot, capped alternative to the auto-repair skill chain.
- Command contract: `queue_add` (payload in the new `Command.Queued` field),
  `queue_remove` (index in `Amount`), `queue_clear`. Repair cost math is now
  shared through `repairCost` so RepairGPU/RepairAllBroken/queue can't drift.
- Hosts: web snapshot exposes `queue` (index/action/label); StorePanel gets a
  排队购买 button when broke or slots-full, RoomsPanel 排队解锁, both render a
  removable-chip QueueStrip. CLI store/rooms views take `[Q]` to queue and
  `[X]` to clear, and show a queue summary line.
- Tests in `queue_test.go`: validation/cap, wait-then-execute, strict FIFO
  blocking, pre-queued repair, drop-on-vanished-target, offline drain,
  command-contract routing. Web API smoke passed (queue_add/remove/reject +
  auto-execution on tick).

### Curve Lab

New packages:

- `packages/core/curve/`
- `packages/cli/cmd/meowmine-curve/`

Capabilities:

- Policies: `unattended`, hourly `office`, five-minute `engaged`.
- Arbitrary frequency sweep with `--cadences=5m,15m,30m,1h,...`.
- Checkpoints, multiple deterministic seeds, difficulty/event switches, JSON
  output, milestone timing, actions, GPU state, no-output time, and heat time.
- `--time-scale=N` directly advances the virtual clock by up to N seconds per
  step and cuts steps at decisions/checkpoints.
- Default `--time-scale=60` is a fast preview. Use `--time-scale=1` for final
  balance evidence. Large values move shipping, events, heat, and repairs to
  batch boundaries and therefore change outcomes.

Useful commands:

```bash
make build-curve
make run-frequency

# Fast eight-hour frequency preview (default 60-second batches)
./bin/meowmine-curve \
  --duration=8h \
  --checkpoints=1h,4h,8h \
  --cadences=5m,15m,30m,1h,2h,4h \
  --runs=20 \
  --time-scale=60

# Very coarse long-horizon preview
./bin/meowmine-curve \
  --duration=72h \
  --cadences=5m,15m,30m,1h,2h,4h,8h \
  --runs=20 \
  --time-scale=300 \
  --json=/tmp/meowmine-curve.json

# Exact per-second regression
./bin/meowmine-curve --duration=8h --runs=20 --time-scale=1
```

Measured runtime on this machine:

- 8h, 20 seeds, six check-in frequencies, scale 60: about 0.44 seconds.
- 72h, 20 seeds, seven frequencies, scale 60: about 14 seconds.
- The same 72h preview at scale 300: about 1.1 seconds.
- Exact engaged 8h benchmark after legacy hot-path fix: about 0.29 seconds per
  seed, down from about 3.38 seconds.

### Frontend

- React UI was redesigned as a work-focused mining console with responsive
  desktop/mobile layouts.
- Tailwind v4 is installed and imported from `src/index.css`; Lucide icons are
  used for controls.
- Store, room, HUD, stage, tab, action-button, shipping, and slot-meter views
  were updated. The underlying game state remains owned by Go.

## Current Curve Findings

Exact 20-seed, eight-hour baseline (`--time-scale=1`):

- Five-minute check-ins: 101.17x hourly lifetime earnings.
- Fifteen-minute check-ins: 14.83x hourly.
- Thirty-minute check-ins: 2.29x hourly.
- Two-hour check-ins: 0.89x hourly.
- Four-hour check-ins: 0.78x hourly.
- Office median no-output time: 11.8%; engaged: 3.2%.
- Engaged median running GPUs: 46; office: 1.5.

The growth break is between 15 and 60 minutes. At 72 hours the exact run
previously measured five-minute/15-minute/30-minute policies at approximately
1058x/609x/414x hourly. The current economy rewards repeated purchases with a
compounding loop while hourly players spend most of the run maintaining one
GPU. The ratios, not one global mining multiplier, are the primary balance bug.

## Verification Completed

```bash
go test ./...
go vet ./...
make build

cd packages/web/frontend
npm test
npm run build
npm audit --omit=dev
```

Results:

- All Go tests passed.
- `go vet ./...` passed.
- All Go binaries built, including `bin/meowmine-curve`.
- Frontend: 10/10 tests passed, production build passed, audit reported zero
  vulnerabilities.
- Required one-hour simulator rerolls passed for seeds 1, 2, and 3:
  - seed 1: BTC 2105.4863, lifetime 2033.4863, 2 running GPUs.
  - seed 2: BTC 1465.3909, lifetime 1349.5348, 1 running GPU.
  - seed 3: BTC 1501.2843, lifetime 1402.4137, 2 running GPUs.
- The normal one-second simulator remained game-state identical after adding
  event windows; only the two constructor log timestamps vary before the fixed
  simulation epoch is applied.
- Web API smoke passed for snapshot, pause/resume, and unknown-command errors.
- Desktop and mobile frontend screenshots were previously checked with no
  overflow, blank canvas, overlap, or console errors.

## Known Gaps

1. (Resolved 2026-07-09) Natural durability plus heat no longer zeroes an
   unattended fleet: the last rig limps at half output instead of dying. The
   half-output tax while limping is a placeholder balance number; revisit it
   during the frequency-matrix retune.
2. Offline catch-up is capped at eight hours and still applies wear/bills; it
   does not cover evenings, weekends, or longer absences safely.
3. The current policy can take one purchase/repair/unlock action at each
   check-in. Frequent policies therefore compound hardware far faster than
   hourly policies.
4. Heat throttling is near-continuous for active fleets, so heat currently acts
   more like a permanent tax than an occasional planning constraint.
5. The browser still uses the Go HTTP in-memory state/view adapter. The planned
   static Go/WASM adapter and browser persistence are not implemented.
6. Batched curve previews are intentionally approximate. Do not use scale 60 or
   300 numbers as exact regression expectations.

## Recommended Next Slice

1. (Done 2026-07-09) Absence-safe baseline: the final rig degrades to a
   half-output limp instead of naturally dying, with a 24-unattended-hour
   invariant test.
2. (Done 2026-07-09) Purchase/repair/room-unlock order queue, capped at 8,
   executed by Tick when affordable; wired into web and CLI. The curve-lab
   policies do not use it yet — wiring a queue-at-check-in policy is part of
   the re-measurement in item 3.
3. Re-run the frequency matrix and target an eight-hour five-minute/hourly
   ratio below 1.20 while keeping the two-hour/hourly ratio near 1.0.
4. Extend offline progress to 24 hours at full value and seven days at reduced
   positive value without surprise destructive events.
5. Only after the measured curve is acceptable, add the Go WASM adapter and
   prove CLI/WASM parity from a shared save fixture.

Keep the worktree dirty for review unless explicitly asked to stage, commit,
push, or open a PR.
