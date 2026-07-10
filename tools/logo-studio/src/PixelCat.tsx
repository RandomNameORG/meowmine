import { AbsoluteFill, interpolate, useCurrentFrame, useVideoConfig } from "remotion";

// PixelCat — square logo. Pixel-art cat stacked on three GPU bricks with
// ₿ symbols rising from the rack. Loops cleanly: cat blinks, ear twitches,
// ₿ floats up and fades. Palette tracks the web frontend's mint/gold/orange
// from `index.css` (oklch(82% 0.16 155), gold 85% 0.15 85, orange 72% 0.18 40).

const BG = "oklch(15% 0.012 200)";
const MINT = "oklch(82% 0.16 155)";
const MINT_DARK = "oklch(60% 0.13 155)";
const GOLD = "oklch(85% 0.15 85)";
const ORANGE = "oklch(72% 0.18 40)";
const INK = "oklch(96% 0.018 145)";
const OUTLINE = "oklch(8% 0.008 200)";

const CELL = 16; // logical pixel size in the 25x25 grid (400 / 25 = 16)

// Render a chunky pixel rect aligned to the grid — keeps everything looking like a sprite.
const Pix = ({ x, y, w = 1, h = 1, color, opacity = 1 }: {
  x: number; y: number; w?: number; h?: number; color: string; opacity?: number;
}) => (
  <div
    style={{
      position: "absolute",
      left: x * CELL,
      top: y * CELL,
      width: w * CELL,
      height: h * CELL,
      background: color,
      opacity,
      imageRendering: "pixelated",
    }}
  />
);

export const PixelCat = () => {
  const frame = useCurrentFrame();
  const { fps, durationInFrames } = useVideoConfig();
  const t = frame / fps; // seconds

  // Cat blinks for 3 frames every ~2.5s — a state-change-only animation.
  const blinking = frame % Math.round(2.5 * fps) < 3;

  // Ear twitch: tiny vertical jitter on the right ear, peaks once per loop.
  const earTwitch = interpolate(
    Math.sin((frame / durationInFrames) * Math.PI * 2),
    [-1, 1],
    [0, -2],
    { extrapolateRight: "clamp" },
  );

  // Three ₿ symbols rise from the rack, staggered. Each cycle is the full duration.
  const btcs = [0, 0.33, 0.66].map((phase) => {
    const local = ((t / (durationInFrames / fps)) + phase) % 1;
    const y = interpolate(local, [0, 1], [16, 4]);
    const opacity = interpolate(local, [0, 0.1, 0.7, 1], [0, 1, 1, 0]);
    return { y, opacity, phase };
  });

  return (
    <AbsoluteFill style={{ background: BG, fontFamily: "ui-monospace, Menlo, monospace" }}>
      {/* soft mint glow under the rack */}
      <div
        style={{
          position: "absolute",
          inset: 0,
          background:
            "radial-gradient(ellipse 60% 40% at 50% 75%, oklch(82% 0.16 155 / 0.18), transparent 70%)",
        }}
      />

      {/* === GPU STACK (3 bricks) === */}
      {/* bottom GPU: orange */}
      <Pix x={5} y={19} w={15} h={2} color={ORANGE} />
      <Pix x={5} y={19} w={15} h={1} color="oklch(60% 0.20 35)" /> {/* top highlight */}
      <Pix x={6} y={20} color={GOLD} />
      <Pix x={8} y={20} color={GOLD} />
      <Pix x={10} y={20} color={GOLD} />

      {/* middle GPU: gold */}
      <Pix x={5} y={17} w={15} h={2} color={GOLD} />
      <Pix x={5} y={17} w={15} h={1} color="oklch(74% 0.15 75)" />
      <Pix x={6} y={18} color={ORANGE} />
      <Pix x={8} y={18} color={ORANGE} />
      <Pix x={10} y={18} color={ORANGE} />

      {/* top GPU: mint */}
      <Pix x={5} y={15} w={15} h={2} color={MINT} />
      <Pix x={5} y={15} w={15} h={1} color={MINT_DARK} />
      <Pix x={6} y={16} color={GOLD} />
      <Pix x={8} y={16} color={GOLD} />
      <Pix x={10} y={16} color={GOLD} />

      {/* === CAT === */}
      {/* body */}
      <Pix x={9} y={11} w={7} h={4} color={INK} />
      {/* head */}
      <Pix x={10} y={7} w={5} h={5} color={INK} />
      {/* left ear */}
      <Pix x={10} y={6} w={1} h={1} color={INK} />
      <Pix x={10} y={5} w={1} h={1} color={INK} />
      {/* right ear with twitch */}
      <div style={{ position: "absolute", transform: `translateY(${earTwitch}px)` }}>
        <Pix x={14} y={6} w={1} h={1} color={INK} />
        <Pix x={14} y={5} w={1} h={1} color={INK} />
      </div>
      {/* tail curling around the right side */}
      <Pix x={16} y={12} w={1} h={3} color={INK} />
      <Pix x={17} y={11} w={1} h={1} color={INK} />
      <Pix x={17} y={10} w={1} h={1} color={INK} />
      {/* eyes — blink hides them for 3 frames */}
      {!blinking ? (
        <>
          <Pix x={11} y={9} color={MINT} />
          <Pix x={13} y={9} color={MINT} />
        </>
      ) : (
        <>
          <Pix x={11} y={9} w={1} h={1} color={INK} opacity={0.85} />
          <Pix x={13} y={9} w={1} h={1} color={INK} opacity={0.85} />
        </>
      )}
      {/* nose + smug mouth */}
      <Pix x={12} y={10} color={ORANGE} opacity={0.9} />
      {/* small chest tuft */}
      <Pix x={11} y={11} w={3} h={1} color="oklch(85% 0.012 200)" opacity={0.6} />

      {/* === FLOATING ₿ SYMBOLS ===
          Positioned to the LEFT and RIGHT of the cat (columns 9-16) so they
          never occlude the face. Three columns: 3 (left), 21 (right), 22 (far right). */}
      {btcs.map((btc, i) => {
        const col = [3, 21, 22.5][i];
        return (
          <div
            key={i}
            style={{
              position: "absolute",
              left: col * CELL,
              top: btc.y * CELL,
              color: GOLD,
              opacity: btc.opacity,
              fontSize: CELL * 1.4,
              fontWeight: 900,
              textShadow: `0 0 ${CELL * 0.6}px oklch(85% 0.15 85 / 0.7)`,
              letterSpacing: -1,
              transform: "translate(-50%, -50%)",
            }}
          >
            ₿
          </div>
        );
      })}

      {/* === GROUND OUTLINE — anchors the stack visually === */}
      <Pix x={4} y={21} w={17} h={1} color={OUTLINE} opacity={0.5} />
    </AbsoluteFill>
  );
};
