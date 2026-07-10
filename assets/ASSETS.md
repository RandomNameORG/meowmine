# 素材清单与分类

整理日期:2026-07-09。本文件是 `assets/` 的唯一索引;后续 brand-studio
接入后,验收状态迁移到其 repo visual state,本清单保留为路径索引。

分类规则:

- **live/** 下述在用素材:被代码按固定路径消费,重做时**替换文件、路径不变**。
- **reference/** 设计参考:不被代码消费,给后续生成当输入。
- **archive/** 归档:生成中间产物、或从未接线的旧素材。目录结构镜像原路径,
  需要溯源时按原路径找回。只移动、未删除任何文件。

## 在用素材(代码消费路径,不可移动)

| 素材 | 路径 | 消费方 | 状态 |
| --- | --- | --- | --- |
| 房间背景 ×8 | `assets/2d/backgrounds/rooms/<roomID>/background.png` | web `main.go` roomView.Background | **待重做** |
| 显卡图标 ×9 | `assets/2d/items/gpu_cards/<gpuDefID>.png` | web `util.ts` gpuIconSrc | **已重做 2026-07-09**(theme v1.1.0 `chunky-frontal-chibi`,四轮评审全收;1024px 原稿在 `assets/brand/approved/`,活文件为 128px 透明底) |
| 角色帧 ×32 | `assets/2d/spritesheet/characters/player/{idle,walk}/{up,down,left,right}-{1..4}.png` | web `GameStage.tsx`、`App.tsx` 预载 | **待重做** |

roomID 见 `packages/core/data/rooms.json`(alley/university/warehouse/basement/
seacontainer/arctic/nuclear/orbit);gpuDefID 见 `gpus.json`(scrap/gtx1060/
gtx1060ti/rx580/gtx1080ti/rtx2070s/rtx3080/rtx4090/a100)。

「待重做」= 2026-07-09 用户评审结论:本批素材风格不统一(无共享色板/光源/
像素密度约束,各自独立生成),整批标记重做,等 brand-studio 主题锁定后按
campaign 重新生成并逐一验收替换。

生成 prompt 留档在素材旁(`*.prompt.txt` / `prompt-used.txt`),是上一批的
生成参数,重做时仅作反面/对照参考,不直接复用。

## 设计参考(`assets/reference/`)

- `character_design.png` — 主角猫设定图
- `玩法释义图.png` — 玩法结构示意

## 保留不动(本次未整理)

- `assets/logo/{pixel-cat,wordmark,hash-coin}/` — logo/concepts 分支的
  未提交概念稿(HANDOFF.md 标注),未接入游戏,等 logo 定稿再归类。

## 归档(`assets/archive/`,镜像原路径)

- `archive/ascii/` ×13 — TUI 时代规划的 ASCII 艺术(见 `docs/ASSETS.md`),
  Go 端从未接线加载,整目录归档。
- `archive/2d/items/gpu_cards/` — 图标生成中间产物(`generated/` 全套
  raw-sheet、单卡裁切、pipeline-meta,及 `gpu-icons-raw.png`)。
- `archive/2d/spritesheet/characters/player/{idle,walk}/` — 角色帧生成中间
  产物(raw-sheet、透明整张、方向 strip、预览 gif、pipeline-meta)。
  最终 32 帧留在原位。
