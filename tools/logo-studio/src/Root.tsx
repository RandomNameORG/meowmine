import { Composition } from "remotion";
import { PixelCat } from "./PixelCat";
import { Wordmark } from "./Wordmark";
import { HashCoin } from "./HashCoin";

export const Root = () => {
  return (
    <>
      {/* Concept A — pixel-art cat sitting on a stack of GPUs, ₿ floating up.
          Square; for README hero + favicon-ish use. */}
      <Composition
        id="PixelCat"
        component={PixelCat}
        durationInFrames={90}
        fps={30}
        width={400}
        height={400}
      />
      {/* Concept B — typed-on wordmark `meowmine` in mono, 🐈 walks the baseline.
          Wide; for README banner / web brand bar. */}
      <Composition
        id="Wordmark"
        component={Wordmark}
        durationInFrames={120}
        fps={30}
        width={960}
        height={240}
      />
      {/* Concept C — terminal-glitch: hex chars converge into a paw, then to ₿.
          Square; concept logo / GitHub social card. */}
      <Composition
        id="HashCoin"
        component={HashCoin}
        durationInFrames={120}
        fps={30}
        width={400}
        height={400}
      />
    </>
  );
};
