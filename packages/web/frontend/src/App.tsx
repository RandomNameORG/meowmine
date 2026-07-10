import { useEffect, useMemo, useState } from "react";
import { Fan, Pause, Play, RotateCcw, X } from "lucide-react";
import { EventBanner } from "./components/EventBanner";
import { GameStage } from "./components/GameStage";
import { Hud } from "./components/Hud";
import { LogStrip } from "./components/LogStrip";
import { StageFoot } from "./components/StageFoot";
import { Tabs } from "./components/Tabs";
import { useSnapshot } from "./hooks/useSnapshot";
import { DefensePanel } from "./panels/DefensePanel";
import { GPUsPanel } from "./panels/GPUsPanel";
import { LogPanel } from "./panels/LogPanel";
import { MercsPanel } from "./panels/MercsPanel";
import { RoomsPanel } from "./panels/RoomsPanel";
import { SkillsPanel } from "./panels/SkillsPanel";
import { StatsPanel } from "./panels/StatsPanel";
import { StorePanel } from "./panels/StorePanel";
import type { Snapshot, TabId } from "./types";

export function App() {
  const { snapshot, message, dispatch } = useSnapshot();
  const [tab, setTab] = useState<TabId | null>(null);

  const toggleTab = (id: TabId) => setTab((cur) => (cur === id ? null : id));

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === "Escape") setTab(null);
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, []);

  const room = useMemo(
    () => snapshot?.rooms.find((r) => r.id === snapshot.state.current_room) ?? null,
    [snapshot],
  );
  const roomName = room?.name ?? "loading";
  const roomFlavor = room?.flavor ?? "loading";
  const status = !snapshot
    ? { tone: "warn", label: "连接中" }
    : snapshot.state.paused
      ? { tone: "warn", label: "已暂停" }
      : snapshot.state.mining_paused
        ? { tone: "warn", label: "恢复中" }
        : { tone: "live", label: "挂机中" };

  const reset = () => {
    if (window.confirm("确定重开当前矿场？现有进度会被清空。")) {
      dispatch({ action: "reset" });
    }
  };

  return (
    <main className="game">
      <div className="stage-viewport">
        <GameStage snapshot={snapshot} />
      </div>

      <header className="hud-top">
        <div className="brand">
          <div className="catmark" aria-hidden="true">
            <img
              src="/assets/2d/spritesheet/characters/player/idle/down-1.png"
              alt=""
            />
          </div>
          <div className="brand-copy">
            <h1>MEOWMINE</h1>
            <div className="subtitle">
              <span className={`status-pill ${status.tone}`}>
                <span className={`status-dot ${status.tone === "warn" ? "warn" : ""}`} />
                {status.label}
              </span>
              <span>{snapshot?.state.kitten_name ?? "矿业大亨喵"}</span>
            </div>
          </div>
        </div>
        {snapshot && <Hud state={snapshot.state} room={room} />}
        <div className="global-actions" aria-label="矿场控制">
          <button
            type="button"
            className="icon-button"
            onClick={() => dispatch({ action: "toggle_pause" })}
            aria-label={snapshot?.state.paused ? "继续挖矿" : "暂停挖矿"}
            title={snapshot?.state.paused ? "继续挖矿" : "暂停挖矿"}
          >
            {snapshot?.state.paused ? <Play size={17} /> : <Pause size={17} />}
          </button>
          <button
            type="button"
            className="icon-button"
            onClick={() => dispatch({ action: "vent" })}
            aria-label="紧急排热"
            title="紧急排热"
          >
            <Fan size={17} />
          </button>
          <button
            type="button"
            className="icon-button danger"
            onClick={reset}
            aria-label="重开矿场"
            title="重开矿场"
          >
            <RotateCcw size={17} />
          </button>
        </div>
      </header>

      <div className="hud-room">
        <span className="room-kicker">当前矿场</span>
        <strong>{roomName}</strong>
        <span className="room-flavor">{roomFlavor}</span>
      </div>

      <EventBanner event={snapshot?.last_event} />

      <div className="hud-bottom">
        <StageFoot room={room} />
        <LogStrip log={snapshot?.log ?? []} />
      </div>

      <Tabs active={tab} onSelect={toggleTab} />

      {!snapshot && (
        <div className="loading-state">
          <span className="status-dot warn" />
          {message}
        </div>
      )}

      {tab && snapshot && (
        <aside className="drawer" id="inspector">
          <PanelHeader tab={tab} snapshot={snapshot} onClose={() => setTab(null)} />
          <section className="panel">
            {tab === "store" ? (
              <StorePanel snapshot={snapshot} dispatch={dispatch} />
            ) : tab === "rooms" ? (
              <RoomsPanel snapshot={snapshot} dispatch={dispatch} />
            ) : tab === "gpus" ? (
              <GPUsPanel snapshot={snapshot} dispatch={dispatch} />
            ) : tab === "defense" ? (
              <DefensePanel snapshot={snapshot} dispatch={dispatch} />
            ) : tab === "skills" ? (
              <SkillsPanel snapshot={snapshot} dispatch={dispatch} />
            ) : tab === "mercs" ? (
              <MercsPanel snapshot={snapshot} dispatch={dispatch} />
            ) : tab === "log" ? (
              <LogPanel snapshot={snapshot} />
            ) : (
              <StatsPanel snapshot={snapshot} />
            )}
          </section>
        </aside>
      )}
    </main>
  );
}

function PanelHeader({
  tab,
  snapshot,
  onClose,
}: {
  tab: TabId;
  snapshot: Snapshot;
  onClose: () => void;
}) {
  const room = snapshot.rooms.find((r) => r.id === snapshot.state.current_room);
  const ownedGpus = snapshot.gpus.filter((g) => g.room === snapshot.state.current_room);
  const broken = ownedGpus.filter((g) => g.status === "broken").length;
  const learnedSkills = snapshot.skills.filter((s) => s.unlocked).length;

  const heading: Record<TabId, { title: string; meta: string }> = {
    store: { title: "显卡商店", meta: `${snapshot.gpu_defs.length} 款 · 余额 ${snapshot.state.btc_fmt}` },
    rooms: { title: "房间矩阵", meta: `${snapshot.rooms.filter((r) => r.unlocked).length}/${snapshot.rooms.length} 已解锁` },
    gpus: { title: "当前房间机架", meta: room ? `${room.gpu_count}/${room.slots} 槽位${broken ? ` · ${broken} 损坏` : ""}` : "" },
    defense: { title: "防御与维护", meta: room ? `${room.name} · ${room.heat.toFixed(0)}°/${room.max_heat.toFixed(0)}°` : "" },
    skills: { title: "技能树", meta: `${learnedSkills}/${snapshot.skills.length} 已学 · TP ${snapshot.state.tech_point}` },
    mercs: { title: "雇佣猫", meta: `${snapshot.mercs.length} 人在职 · ${snapshot.merc_defs.length} 类可雇` },
    log: { title: "日志", meta: `${snapshot.log.length} 条记录` },
    stats: { title: "运营状态", meta: `累计收益 ${snapshot.state.lifetime_earned_fmt}` },
  };
  const h = heading[tab];

  return (
    <div className="panel-header">
      <div className="panel-heading">
        <span className="panel-title">{h.title}</span>
        <span className="panel-meta">{h.meta}</span>
      </div>
      <button type="button" className="icon-button drawer-close" onClick={onClose} aria-label="关闭面板" title="关闭 · Esc">
        <X size={15} />
      </button>
    </div>
  );
}
