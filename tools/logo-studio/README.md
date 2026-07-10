# meowmine logo-studio

Remotion compositions for the meowmine brand. Three concepts to choose from; once one is picked, the other two get deleted in a follow-up PR.

## Concepts

| ID | Size | Use | Description |
|---|---|---|---|
| `PixelCat` | 400×400 | README hero / favicon source | Pixel-art cat on a 3-tier GPU stack; ₿ symbols rise from the rack; cat blinks + ear twitches |
| `Wordmark` | 960×240 | README banner / web brand | `meowmine` types in monospace, then 🐈 walks the baseline leaving paw prints; tagline "cat-mining tycoon" fades in |
| `HashCoin` | 400×400 | GitHub social card / concept logo | Hex characters scroll, converge into a paw silhouette, flash, resolve into a ₿ coin |

## Run locally

```sh
cd tools/logo-studio
npm install
npm run dev          # opens Remotion Studio at http://localhost:3000
npm run render       # writes GIFs to ../../assets/logo/{concept}/logo.gif
npm run still        # writes poster PNGs to ../../assets/logo/{concept}/poster.png
```

Rendering uses Remotion's bundled headless Chromium (~150MB on first run; cached after).

## Style

Palette tracks the web frontend (`packages/web/frontend/src/index.css`):

- Mint: `oklch(82% 0.16 155)`
- Gold: `oklch(85% 0.15 85)`
- Orange: `oklch(72% 0.18 40)`
- Ink: `oklch(96% 0.018 145)`
- BG: `oklch(15% 0.012 200)`

All compositions follow the project's animation rules from `CLAUDE.md`: state-change-only motion (cat blinks, ear twitches — no idle decoration), `transform` instead of `left/top` for movement, and one driver per animation (`useCurrentFrame()` is the single source of truth — no `setInterval`s).

## Why `tools/`, not `packages/`

Logo-studio is a build tool, not a runtime package. It never ships in the binaries. `node_modules` is gitignored; only the rendered output (`assets/logo/*.gif`, `*.png`) lands in the repo.
