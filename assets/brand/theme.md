---
repo:
  id: "meowmine"
  name: "MEOWMINE 矿业大亨喵"
version: "1.1.0"
producer:
  params: {}
global:
  color:
    ink:
      $value: "#1E2227"
      $type: color
    charcoal:
      $value: "#2B3138"
      $type: color
    green:
      $value: "#3FA450"
      $type: color
    mint:
      $value: "#6EE7B7"
      $type: color
    pale-mint:
      $value: "#A7F3D0"
      $type: color
    cream:
      $value: "#F7E9C3"
      $type: color
    gold:
      $value: "#FFC46B"
      $type: color
    amber:
      $value: "#FFB23A"
      $type: color
    sky:
      $value: "#8AD1FF"
      $type: color
  pixel:
    grid:
      $value: "chunky low-res grid: subject drawn as if on a 32x32-to-64x64 logical grid then upscaled, every pixel a large visible square, no fine detail; mechanical rotors simplify to 6-blade pinwheels"
      $type: string
    outline:
      $value: "1px ink outline on characters and items; interior shading may use charcoal"
      $type: string
    dither:
      $value: "sparse 2x2 checker dither only in large shadow areas; no gradient fills"
      $type: string
    lighting:
      $value: "single key light from upper-left; warm gold bounce on lit edges, charcoal shadow side"
      $type: string
  size:
    room-background:
      $value: "512x288"
      $type: string
    gpu-icon:
      $value: "128x128"
      $type: string
    character-frame:
      $value: "96x96 canvas, subject 48x48 to 64x64"
      $type: string
alias:
  style:
    room-background:
      $type: composite
      $value:
        prompt: "2D pixel-art side-view mining room stage, 512x288 logical pixels. Dark shell {global.color.ink}, mid surfaces {global.color.charcoal}, terminal/LED accents in {global.color.mint} and {global.color.green}, warm practical lights {global.color.gold}. {global.pixel.lighting}. {global.pixel.dither}. Cozy garage-hacker startup mood, cute incremental-game world, readable silhouettes, generous empty floor for actor and racks."
        palette:
          - "{global.color.ink}"
          - "{global.color.charcoal}"
          - "{global.color.green}"
          - "{global.color.mint}"
          - "{global.color.pale-mint}"
          - "{global.color.cream}"
          - "{global.color.gold}"
          - "{global.color.amber}"
          - "{global.color.sky}"
        references:
          - "assets/reference/character_design.png"
        negative: "photorealistic rendering, anti-aliasing, gradient fills, outer glow, neon colors outside the palette, whole-room hue drift, muddy browns"
    gpu-icon:
      $type: composite
      $value:
        prompt: "Cute chibi pixel-art GPU item icon, STRAIGHT-ON FRONTAL VIEW: cooling fans face the viewer directly, flat orthographic front, no perspective, no 3/4 angle, no side view. {global.pixel.grid}. {global.pixel.outline}. Body {global.color.charcoal}/{global.color.ink}, fan blades {global.color.green}/{global.color.mint}, PCIe fingers and tier accents {global.color.gold}/{global.color.amber}. Subject fills ~80% of canvas on plain {global.color.ink} background. Match the approved style anchor exactly: same grid density, same pinwheel fans, same outline weight."
        palette:
          - "{global.color.ink}"
          - "{global.color.charcoal}"
          - "{global.color.green}"
          - "{global.color.mint}"
          - "{global.color.pale-mint}"
          - "{global.color.gold}"
          - "{global.color.amber}"
        references:
          - "assets/brand/approved/init-preview/r3-winner-native-32px.png"
          - "assets/reference/character_design.png"
        negative: "photorealistic miniature render, fine pixel grid, anti-aliased edges, 3/4 perspective, side view, orange-black gamer aesthetic, drop shadows, white background"
    character-sprite:
      $type: composite
      $value:
        prompt: "Chibi pixel-art tabby cat engineer exactly per the character sheet: cream/brown tabby fur, mint hoodie, gold goggles on head, headphones. {global.pixel.outline}. 96x96 canvas, subject 48x48 to 64x64, 4-frame idle/walk cycles in up/down/left/right."
        palette:
          - "{global.color.ink}"
          - "{global.color.charcoal}"
          - "{global.color.cream}"
          - "{global.color.mint}"
          - "{global.color.green}"
          - "{global.color.gold}"
        references:
          - "assets/reference/character_design.png"
        negative: "off-model cat, palette drift, anti-aliasing, different pixel density between frames"
---

# MEOWMINE 视觉主题(游戏内像素资产)

单一真相源:`assets/reference/character_design.png`(角色设定表,自带 9 色
色板与设计关键词)。本主题把该设定表的规则扩展到全部游戏内素材;web UI 的
mint/gold 终端配色(`packages/web/frontend/src/index.css` 的
`--color-mint`/`--color-gold`)与此色板同源。

## 风格锁

- **像素密度**:所有素材同一逻辑像素网格;禁止混用抗锯齿渲染图与像素画。
  显卡图标必须是像素画,不是照片级缩微渲染(这是上一批被整批打回的首因)。
- **色板**:上方 9 色是硬约束。房间背景不得整间漂移到板外色相
  (上一批 arctic 整间蓝青、alley 泥绿棕,均为反例)。每间房允许一个
  房间叙事重音色,但必须取自色板(如 arctic 用 sky,nuclear 用 amber)。
- **光照**:统一左上主光 + 暖金反弹;屏幕/LED 一律 mint/green 自发光。
- **描边**:角色与道具 1px ink 描边;背景大结构不描边,靠明度分层。
- **气质**:像素 Q 版、可爱、创业车库黑客感;宁可空也不要脏。避免:
  写实渲染、外发光、渐变填充、任何非色板霓虹色。

## 尺寸与路径契约(替换时路径不变)

| 素材 | 尺寸 | 落位 |
| --- | --- | --- |
| 房间背景 ×8 | 512×288 | `assets/2d/backgrounds/rooms/<roomID>/background.png` |
| 显卡图标 ×9 | 128×128 透明底 | `assets/2d/items/gpu_cards/<gpuDefID>.png` |
| 角色帧 ×32 | 96×96 画布 | `assets/2d/spritesheet/characters/player/{idle,walk}/<dir>-<n>.png` |

ID 清单与消费方见 `assets/ASSETS.md`。

## 房间叙事重音(取自色板)

alley 城中村=gold 灯泡暖;university 机房=green 荧光;warehouse=charcoal 冷灰;
basement=amber 白炽;seacontainer=sky 海光;arctic=sky+pale-mint 冰;
nuclear=amber 警示;orbit=ink 深空+mint 仪表。
