import { AbsoluteFill, interpolate, useCurrentFrame, useVideoConfig } from "remotion";

// HashCoin — terminal-glitch concept logo. Hex characters scroll chaotically,
// then converge into a paw-print silhouette, which flashes and resolves into
// a ₿ coin. Mining-as-alchemy. Square; for GitHub social card / concept art.
//
// Timeline (120 frames @ 30fps = 4s):
//   0.0–1.5s  hex rain — random hex chars in a grid, mint-on-black
//   1.5–2.5s  converge — chars settle into the paw shape
//   2.5–3.0s  flash — bright frame, transition
//   3.0–4.0s  ₿ coin reveal with subtle pulse

const BG = "oklch(8% 0.008 200)";
const MINT = "oklch(82% 0.16 155)";
const MINT_DIM = "oklch(60% 0.13 155)";
const GOLD = "oklch(85% 0.15 85)";
const ORANGE = "oklch(72% 0.18 40)";

// 11 columns × 11 rows = 121 cells. Cells inside the paw shape ("1") survive
// the converge phase; the rest fade out.
// Paw print: 1 large pad in the middle, 4 toe pads above.
const PAW_MASK = [
  "00000000000",
  "00010001000",
  "00111011100",
  "00111011100",
  "00010001000",
  "00000000000",
  "00011111000",
  "00111111100",
  "01111111110",
  "01111111110",
  "00111111100",
] as const;

// Deterministic pseudo-random — same each render, no flicker on re-render.
const rand = (i: number, seed: number) => {
  const x = Math.sin(i * 12.9898 + seed * 78.233) * 43758.5453;
  return x - Math.floor(x);
};

const HEX = "0123456789abcdef";

export const HashCoin = () => {
  const frame = useCurrentFrame();
  const { fps, width, height } = useVideoConfig();
  const t = frame / fps;

  const phase: "rain" | "converge" | "flash" | "coin" =
    t < 1.5 ? "rain" : t < 2.5 ? "converge" : t < 3.0 ? "flash" : "coin";

  // Grid metrics
  const cols = PAW_MASK[0].length;
  const rows = PAW_MASK.length;
  const cellW = width / cols;
  const cellH = height / rows;
  const fontSize = Math.min(cellW, cellH) * 0.7;

  // Per-cell behavior: each cell is either "in paw" (1) or "out" (0).
  // During rain: all cells render hex chars, characters cycle ~6/sec.
  // During converge: out-cells fade out + drift, in-cells lock to mint.
  // During flash: the whole grid pulses bright.
  // During coin: replaced by a single big ₿ glyph.

  const convergeProgress = interpolate(t, [1.5, 2.5], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const flashIntensity = interpolate(t, [2.45, 2.55, 2.7, 3.0], [0, 1, 0.6, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const coinProgress = interpolate(t, [3.0, 3.6], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  // Subtle pulse on the coin — one breath cycle over the remaining 1s.
  const coinPulse = phase === "coin"
    ? 1 + Math.sin((t - 3.0) * Math.PI) * 0.04
    : 1;

  return (
    <AbsoluteFill
      style={{
        background: BG,
        fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
      }}
    >
      {/* Faint scanline texture for the terminal vibe */}
      <div
        style={{
          position: "absolute",
          inset: 0,
          backgroundImage:
            "repeating-linear-gradient(0deg, transparent 0, transparent 3px, oklch(82% 0.16 155 / 0.04) 3px, oklch(82% 0.16 155 / 0.04) 4px)",
          mixBlendMode: "screen",
        }}
      />

      {/* Hex grid */}
      {phase !== "coin" && PAW_MASK.flatMap((row, ry) =>
        row.split("").map((bit, cx) => {
          const i = ry * cols + cx;
          const inPaw = bit === "1";
          const charSeed = Math.floor(t * 6) + i;
          const ch = HEX[Math.floor(rand(i, charSeed) * HEX.length)];

          // Out-cell behavior: fade + drift away during converge.
          const outOpacity = (1 - convergeProgress) * (0.5 + rand(i, 0) * 0.5);
          const driftX = inPaw ? 0 : (rand(i, 1) - 0.5) * cellW * 2 * convergeProgress;
          const driftY = inPaw ? 0 : (rand(i, 2) - 0.5) * cellH * 2 * convergeProgress;

          // In-cell behavior: stays put, shifts to brighter mint during converge.
          const inOpacity = inPaw
            ? 0.6 + 0.4 * Math.sin(t * 8 + i)
            : 0;
          const opacity = inPaw
            ? inOpacity * (0.6 + 0.4 * convergeProgress) + (1 - convergeProgress) * 0.7
            : outOpacity;

          const color = inPaw && convergeProgress > 0.5 ? MINT : MINT_DIM;
          const flashColor = flashIntensity > 0.3 ? GOLD : color;

          return (
            <div
              key={`${ry}-${cx}`}
              style={{
                position: "absolute",
                left: cx * cellW,
                top: ry * cellH,
                width: cellW,
                height: cellH,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                fontSize,
                fontWeight: 700,
                color: flashColor,
                opacity,
                transform: `translate(${driftX}px, ${driftY}px)`,
                textShadow:
                  inPaw && convergeProgress > 0.5
                    ? `0 0 ${fontSize * 0.6}px oklch(82% 0.16 155 / 0.7)`
                    : "none",
                lineHeight: 1,
              }}
            >
              {ch}
            </div>
          );
        }),
      )}

      {/* Flash overlay */}
      {flashIntensity > 0 && (
        <div
          style={{
            position: "absolute",
            inset: 0,
            background: `radial-gradient(circle at 50% 60%, oklch(85% 0.15 85 / ${flashIntensity * 0.6}), transparent 60%)`,
            mixBlendMode: "screen",
          }}
        />
      )}

      {/* Coin reveal — SVG-drawn ₿ for full control over stroke/contrast.
          Browser font fallback for U+20BF (BITCOIN SIGN) renders as a weak
          serif B with floating strokes; we draw the proper slashed-B ourselves. */}
      {phase === "coin" && (() => {
        const size = width * 0.6;
        return (
          <div
            style={{
              position: "absolute",
              inset: 0,
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              opacity: coinProgress,
              transform: `scale(${coinPulse})`,
            }}
          >
            <svg
              width={size}
              height={size}
              viewBox="0 0 100 100"
              style={{
                filter: `drop-shadow(0 0 ${size * 0.12}px oklch(85% 0.15 85 / 0.55))`,
              }}
            >
              <defs>
                <radialGradient id="coinFace" cx="35%" cy="28%" r="75%">
                  <stop offset="0%" stopColor="oklch(95% 0.10 85)" />
                  <stop offset="50%" stopColor={GOLD} />
                  <stop offset="100%" stopColor={ORANGE} />
                </radialGradient>
              </defs>
              {/* Coin disc */}
              <circle cx="50" cy="50" r="48" fill="url(#coinFace)" stroke="oklch(50% 0.18 30)" strokeWidth="2" />
              <circle cx="50" cy="50" r="44" fill="none" stroke="oklch(72% 0.18 40 / 0.6)" strokeWidth="0.5" />
              {/* ₿ glyph — drawn by hand: rounded B + two vertical strokes through it */}
              <g stroke="oklch(20% 0.05 30)" strokeWidth="7" strokeLinecap="round" fill="none">
                {/* upper stroke through B */}
                <line x1="42" y1="22" x2="42" y2="32" />
                <line x1="56" y1="22" x2="56" y2="32" />
                {/* lower stroke through B */}
                <line x1="42" y1="68" x2="42" y2="78" />
                <line x1="56" y1="68" x2="56" y2="78" />
              </g>
              {/* Body of B */}
              <path
                d="M 35 28 L 35 72 L 58 72 Q 70 72 70 60 Q 70 52 62 50 Q 70 48 70 40 Q 70 28 58 28 Z"
                fill="oklch(20% 0.05 30)"
              />
              {/* Inner whites carved out of B */}
              <path
                d="M 43 35 L 43 46 L 56 46 Q 62 46 62 40 Q 62 35 56 35 Z"
                fill="url(#coinFace)"
              />
              <path
                d="M 43 53 L 43 65 L 58 65 Q 64 65 64 59 Q 64 53 58 53 Z"
                fill="url(#coinFace)"
              />
            </svg>
          </div>
        );
      })()}
    </AbsoluteFill>
  );
};
