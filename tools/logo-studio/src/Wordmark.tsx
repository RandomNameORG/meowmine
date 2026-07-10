import { AbsoluteFill, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";

// Wordmark — wide banner. `meowmine` types in letter-by-letter in monospace,
// then a tiny cat walks across the baseline left-to-right, leaving a faint
// trail of paw prints. Matches the inline-Tailwind/font-mono aesthetic of
// the web frontend (`index.css` `--font-mono`).
//
// Timeline (120 frames @ 30fps = 4s):
//   0.0–1.6s  letters appear one at a time (spring scale-in)
//   1.6–3.6s  cat walks the full baseline, paws fade in behind it
//   3.6–4.0s  hold + tagline fades in below

const TEXT = "meowmine";
const BG = "oklch(15% 0.012 200)";
const MINT = "oklch(82% 0.16 155)";
const GOLD = "oklch(85% 0.15 85)";
const MUTED = "oklch(70% 0.018 175)";

export const Wordmark = () => {
  const frame = useCurrentFrame();
  const { fps, durationInFrames, width, height } = useVideoConfig();

  // Per-letter spring entrance, staggered by 6 frames.
  const letters = TEXT.split("").map((ch, i) => {
    const enter = spring({
      frame: frame - i * 6,
      fps,
      config: { damping: 12, stiffness: 180 },
    });
    return { ch, scale: enter, opacity: Math.min(1, enter * 1.2) };
  });

  // Cat walk starts after the word is fully written.
  const walkStart = TEXT.length * 6 + 12; // ~58 frames
  const walkDur = 60;
  const walkProgress = interpolate(
    frame,
    [walkStart, walkStart + walkDur],
    [0, 1],
    { extrapolateLeft: "clamp", extrapolateRight: "clamp" },
  );
  const catX = interpolate(walkProgress, [0, 1], [-40, width + 40]);

  // Tiny up-down bob synced to walk pace (4 steps/sec at 30fps).
  const bob = walkProgress > 0 && walkProgress < 1
    ? Math.sin((frame - walkStart) * 0.5) * 3
    : 0;

  // Tagline fades in at the very end.
  const taglineOp = interpolate(
    frame,
    [durationInFrames - 30, durationInFrames - 6],
    [0, 1],
    { extrapolateLeft: "clamp", extrapolateRight: "clamp" },
  );

  // Paw prints — fixed positions along the baseline, fade in as the cat passes.
  const paws = [0.12, 0.22, 0.32, 0.42, 0.52, 0.62, 0.72, 0.82];
  const baselineY = height * 0.62;
  const wordX = width * 0.5;
  const fontSize = height * 0.45;

  return (
    <AbsoluteFill
      style={{
        background: BG,
        fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
      }}
    >
      {/* subtle mint glow behind the word */}
      <div
        style={{
          position: "absolute",
          inset: 0,
          background:
            "radial-gradient(ellipse 50% 60% at 50% 50%, oklch(82% 0.16 155 / 0.10), transparent 70%)",
        }}
      />

      {/* Wordmark — letters scale-in spring */}
      <div
        style={{
          position: "absolute",
          left: 0,
          right: 0,
          top: baselineY - fontSize * 0.85,
          display: "flex",
          justifyContent: "center",
          gap: 0,
          fontWeight: 700,
          fontSize,
          letterSpacing: -fontSize * 0.04,
          color: MINT,
          textShadow: `0 0 ${fontSize * 0.2}px oklch(82% 0.16 155 / 0.35)`,
          lineHeight: 1,
        }}
      >
        {letters.map((l, i) => (
          <span
            key={i}
            style={{
              display: "inline-block",
              transform: `scale(${l.scale})`,
              opacity: l.opacity,
              transformOrigin: "50% 80%",
            }}
          >
            {l.ch}
          </span>
        ))}
      </div>

      {/* Baseline — a thin mint underscore the cat walks on */}
      <div
        style={{
          position: "absolute",
          left: width * 0.08,
          right: width * 0.08,
          top: baselineY + 10,
          height: 2,
          background: `linear-gradient(90deg, transparent, ${MINT} 20%, ${MINT} 80%, transparent)`,
          opacity: 0.4,
        }}
      />

      {/* Paw prints behind the cat */}
      {paws.map((p, i) => {
        const px = width * 0.08 + (width * 0.84) * p;
        const passed = catX > px + 14;
        const opacity = passed ? interpolate(catX - px, [14, 80, 200], [0.5, 0.35, 0.15]) : 0;
        return (
          <div
            key={i}
            style={{
              position: "absolute",
              left: px - 6,
              top: baselineY + 18 + (i % 2 === 0 ? 0 : 8),
              width: 12,
              height: 8,
              opacity,
              fontSize: 14,
              color: MUTED,
              lineHeight: 1,
              fontFamily: "system-ui, sans-serif",
            }}
          >
            🐾
          </div>
        );
      })}

      {/* The cat itself */}
      <div
        style={{
          position: "absolute",
          left: catX,
          top: baselineY - 40 + bob,
          fontSize: 52,
          lineHeight: 1,
          fontFamily: "system-ui, 'Apple Color Emoji', 'Segoe UI Emoji', sans-serif",
          fontVariantEmoji: "emoji" as React.CSSProperties["fontVariantEmoji"],
          opacity: walkProgress > 0 ? 1 : 0,
          transform: "translateX(-50%)",
        }}
      >
        🐈
      </div>

      {/* Tagline */}
      <div
        style={{
          position: "absolute",
          left: 0,
          right: 0,
          top: baselineY + 50,
          textAlign: "center",
          fontSize: height * 0.07,
          color: GOLD,
          opacity: taglineOp,
          letterSpacing: height * 0.005,
        }}
      >
        cat-mining tycoon
      </div>
    </AbsoluteFill>
  );
};
