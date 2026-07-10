# Office-idle single-engine research

- Status: proposed
- Date: 2026-07-09
- Reference: `https://github.com/cholf5/blazor-clicker`
- Reference revision: `e3ec35a223fb0528c67b8fbba6835459c973437c`
- Local checkout: `.reference/blazor-clicker` (gitignored)

## Goal

Meowmine should be a game that can sit beside work, not a game that competes
with work. A player can make a small number of meaningful decisions, leave it
alone for hours or days, and return to useful progress without finding that
missed interactions or unattended failures erased the gain.

The shipped product has two clients, WebAssembly and CLI, but only one game
engine, one save schema, one balance table, and one release version.

## What the reference proves

`blazor-clicker` is useful as an architecture and scope reference, not as a
balance template.

Keep these ideas:

1. The complete simulation is a browser-independent core with `Tick` as its
   only clock.
2. UI code renders state and forwards commands; it does not reimplement rules.
3. Catalogs and progression constants are centralized and auditable.
4. Saves are versioned and migrated step by step.
5. Headless tests cover formulas, purchases, offline progress, and prestige.
6. A single legible progression axis is stronger than many maintenance-heavy
   subsystems for a low-attention idle game.

Do not copy these choices:

- Rewriting in C# or Blazor. This project already has a portable Go core; a
  rewrite would create a second source of truth rather than simplify it.
- Cookie Clicker's `baseCost * 1.15^owned` curve or its content numbers. That
  curve is intentionally exponential and is not evidence that it fits an
  office-idle cadence.
- Click-frenzy and timing-window mechanics. They reward watching the screen and
  create an attention tax.
- Reference art, flavor text, or trademarked content. The checkout is for code
  and design study only.

## Current diagnosis

### Runtime

The core boundary is now explicit: `packages/core/game` has no UI dependency,
and Web, terminal UI, and curve policies dispatch the same `game.Command`
contract. All game-time reads follow `State.NowUnix()` and the latest
`State.Tick(now)`. The browser build is not yet a WebAssembly client, however;
`packages/web/cmd/meowmine-web` still owns an in-memory game, translates it into
a `stateView`, and the React client polls that server once per second.

The original passive simulator could not answer how many decisions and how
much elapsed time an office player needs. The curve lab now runs real purchase,
repair, skill, room, event, and tick paths against configurable check-in
cadences. It also snapshots legacy efficiency once per run: the previous hot
path read `legacy.json` for every GPU rate calculation, which both polluted a
first-run simulation with local machine state and dominated runtime.

The historical clock-split baseline on 2026-07-09 produced only 2.52, 21.82,
and 9.36 lifetime BTC for seeds 1-3 while leaving six modifiers active. Those
numbers are retained as evidence of the fixed clock bug, not as a valid balance
baseline.

### Attention and progression

The current opening is compressed:

- A normal run starts with BTC 150, a GTX 1060, and enough cash to order another
  GTX 1060 immediately.
- At neutral market price the starter card earns about BTC 0.36/s gross and
  BTC 0.351/s after base-room electricity and rent. Its BTC 120 purchase price
  is repaid in roughly 5.7 minutes.
- The eight catalog GPUs range from roughly 5 to 84 minutes of neutral-price
  payback. Room unlock prices then jump through 800, 3,000, 8,000, 25,000,
  80,000, 40,000, and 1,000,000. This produces an early rush followed by sharp,
  uneven walls rather than a smooth workday arc.
- GPU durability is only 2-40 hours. Heat can multiply wear by 3x or 8x, and a
  broken GPU earns nothing until repaired for 30% of its purchase price. This
  turns absence into a maintenance penalty.
- The design targets an event every 5-10 minutes while exposing skills,
  defenses, mercenaries, research, syndicate, mastery, and prestige in parallel.
  Even when events auto-resolve, the number of competing axes makes the next
  useful decision difficult to read.
- Offline catch-up stops at eight hours and advances wear and bills. Eight hours
  covers one workday but not an evening, weekend, holiday, or a player who simply
  forgot to reopen the game.

The problem is not just one multiplier. The economic curve, maintenance curve,
decision density, and offline policy all currently ask for more attention than
the intended play style.

## Decision: one Go engine, two thin clients

Keep Go as the sole implementation language for game rules.

```text
                    packages/core
              commands | Tick | snapshot
                  save schema vN
                    /          \
           native Go CLI      js/wasm adapter
                                  |
                           React render shell
```

Rules for this boundary:

1. `packages/core` owns all state transitions, formulas, catalogs, RNG, virtual
   time, offline progress, and save migration.
2. CLI calls the core directly. The browser calls a small `js/wasm` adapter that
   exposes the same command and snapshot contract.
3. React owns layout, input, animation, browser storage, and file import/export;
   it never computes prices, rates, unlocks, event outcomes, or offline yield.
4. The single-player web build is static and requires no Go HTTP game server.
5. CLI and WASM embed the same release version and save-schema version. There is
   no separately balanced "web version" or "terminal version".
6. SSH can remain an adapter over the same core, but it does not get separate
   rules or a separate release line.

Blazor is not the conclusion to take from the reference. Its useful conclusion
is that one portable domain engine plus thin hosts is simpler and easier to
test. In this repository, Go already fills that role.

## Office-idle contract

These are acceptance targets, not flavor text:

| Phase | Elapsed time | Meaningful decisions | Expected check-in |
| --- | ---: | ---: | ---: |
| Onboarding | 0-10 min | 3-5 total | 1-3 min |
| First desk | 10-60 min | 2-4 total | 10-20 min |
| Workday | 1-8 h | 4-8 total | 30-90 min |
| Multi-day | 8-72 h | 1-3 per day | 4-12 h |
| Long game | 3-30 days | 1-2 per day | daily or less |

Progression targets for a normal first run:

- The first paid purchase takes 3-5 minutes; it is not affordable at spawn.
- The first room fills after 45-75 minutes, not within the opening tutorial.
- The second room becomes a useful choice after 2-4 elapsed hours.
- A new hardware tier or equally visible milestone appears every 30-120 minutes
  during a workday, with the interval widening smoothly rather than jumping.
- First prestige takes about 2-3 workdays of elapsed time and no more than
  12-20 deliberate actions.
- Checking every five minutes must not produce more than about 20% additional
  eight-hour progress over checking every hour. Active play can be fun, but it
  must not be the dominant multiplier.

Idle-safety rules:

1. No resource expires because the player did not return at a precise time.
2. No unattended event can destroy equipment or reduce a run to zero output.
3. Wear may create a bounded efficiency loss, but repair is queued or automatic;
   returning to a dead fleet is not an acceptable outcome.
4. Offline progress is 100% for the first 24 hours, then reduced but positive
   through seven days. Offline simulation never applies surprise losses.
5. Missed choices use a conservative automatic default and appear in a compact
   return summary.
6. Purchases, repairs, and upgrades can be queued so one check-in can schedule
   the next block of progress.

## Progression shape

The primary axis should be visible mining capacity:

```text
earn -> add or replace hardware -> unlock a better room -> improve automation
     -> reach a clear lifetime milestone -> prestige -> repeat faster
```

Rooms and GPUs can keep their theme and trade-offs, but maintenance systems
must be optional optimization rather than gates. Skills, defenses, mercenaries,
research, syndicate, and mastery should not all compete for attention in the
first workday. Each system must either:

- automate an existing concern,
- provide a long-horizon choice with no timing pressure, or
- stay hidden until the preceding axis is understood.

Do not tune the new curve by changing only `MiningScale`. Price, output,
capacity, durability, repair, room gates, offline yield, and prestige form one
system. Tune them against milestone time and action-count targets.

## Curve lab baseline

The deterministic curve lab now lives at `packages/cli/cmd/meowmine-curve`.
Web, terminal UI, and the lab dispatch the same `game.Command` contract, and
all game-time reads follow the state's virtual clock. The lab advances one
real engine second per iteration without sleeping and can export raw JSON.

It runs the real core under three built-in policies:

- `unattended`: no actions after the initial state;
- `office`: inspect and act every 60 minutes;
- `engaged`: inspect and act every 5 minutes.

For configurable seed ranges it reports checkpoint state and raw data including:

- first paid GPU;
- first full room;
- each room and hardware-tier unlock;
- cumulative downtime from shipping, heat, breakage, and bills;
- first automation unlock;
- total deliberate actions;
- eight-hour and 72-hour lifetime earnings;
- engaged/office progress ratio.

The first 20-seed, eight-hour run uncovered an event-cadence bug: the code
produced 58.5 events/hour even though its contract said one every 5-10 minutes.
After fixing the per-second probability, protecting the final running rig from
destructive events, and adding regression tests for both, a 20-seed run still
measured an `engaged / office` lifetime ratio of `101.17x` at eight hours.
Office players had `11.8%` median no-output time while engaged players had
`3.2%`; engaged players reached a median 46 running GPUs versus 1.5 for office
players. Natural heat/wear could originally stop an unattended fleet by eight
hours; since 2026-07-09 the last running rig instead pins at zero durability
and limps at half output until repaired, so a 24-hour unattended run keeps at
least one producing GPU (regression-tested across seeds).

A frequency sweep over the same 20 seeds measured five-minute check-ins at
`101.17x` the lifetime earnings of hourly check-ins, 15-minute at `14.83x`, and
30-minute at `2.29x`. Two-hour and four-hour check-ins retained `0.89x` and
`0.78x` of the hourly result. This locates the steep compounding break between
15 and 60 minutes. At 72 hours the gap widened to `1058x` for five-minute,
`609x` for 15-minute, and `414x` for 30-minute check-ins relative to hourly.
The hourly policy still had a median one running GPU while the 30-minute policy
had 72, showing that attendance frequency selects a different growth track.

The performance work has two layers. Legacy efficiency is snapshotted instead
of reading `legacy.json` for every GPU rate calculation, and milestone sampling
no longer rescans unchanged state; the exact engaged eight-hour benchmark fell
from about 3.38 seconds to 0.29 seconds per seed. For exploratory sweeps,
`--time-scale=N` advances the same core by up to N virtual seconds per step and
aligns at decisions/checkpoints. A 60-second scale runs the eight-hour,
20-seed frequency sweep in about 0.44 seconds and the 72-hour sweep in about 14
seconds. A 300-second scale runs the latter in about 1.1 seconds but is too
coarse for final evidence because events and heat resolve at batch boundaries.

Active compounding, wear during absence, and near-continuous heat throttling
remain the next balance problems; they are now measured rather than guessed.

Regression tests should assert broad target bands, not exact balances. A curve
change is acceptable when it moves those bands intentionally and the report is
included in the change description.

## Implementation order

1. Make engine time pure. **Done.**
2. Add the deterministic curve lab and baseline the current curve. **Done.**
3. Make absence safe: staged offline yield, no offline losses, bounded wear,
   and queued or automatic repair. **Partially done:** natural wear can no
   longer kill the last running rig (it limps at half output until repaired),
   and a capped FIFO order queue lets one check-in schedule buy/repair/unlock
   orders that Tick executes when affordable (rule 6). Offline yield staging
   beyond eight hours remains open.
4. Flatten the first-run milestone and ROI curve against the acceptance table.
5. Add a small command/snapshot/save adapter and compile the Go core to WASM.
6. Point the existing React shell at WASM, prove CLI/WASM parity from one saved
   fixture, then retire the server-owned single-player state path.

## Non-goals

- No C# or Blazor rewrite.
- No parallel web-only and CLI-only rules.
- No second save format.
- No active-management mini-games, daily streaks, or precise timing rewards.
- No large UI rewrite until the core contract and measured curve are stable.
- No balance edits justified only by "it feels faster" or "the number is
  bigger"; milestone timing and action counts are the evidence.
