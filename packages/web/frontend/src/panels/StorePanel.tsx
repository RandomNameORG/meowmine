import { useMemo, useRef, useState } from "react";
import { Check, SlidersHorizontal } from "lucide-react";
import { QueueStrip } from "../components/QueueStrip";
import { SlotMeter } from "../components/SlotMeter";
import { computeSlotStats } from "../lib/slotStats";
import { affordableOnly, sortGpuDefs } from "../lib/sort";
import type { ActionRequest, Snapshot } from "../types";
import { gpuIconSrc } from "../util";

interface Props {
  snapshot: Snapshot;
  dispatch: (payload: ActionRequest) => void;
}

export function StorePanel({ snapshot, dispatch }: Props) {
  const [pending, setPending] = useState<string | null>(null);
  const [affordOnly, setAffordOnly] = useState(false);
  const lastClickAt = useRef(0);

  const room = useMemo(
    () => snapshot.rooms.find((r) => r.id === snapshot.state.current_room) ?? null,
    [snapshot.rooms, snapshot.state.current_room],
  );
  const slot = computeSlotStats(snapshot, room);
  const slotsFull = !!slot && slot.free === 0;

  const visible = useMemo(() => {
    let defs = sortGpuDefs(snapshot.gpu_defs);
    if (affordOnly) defs = affordableOnly(defs, snapshot.state.btc);
    return defs;
  }, [snapshot.gpu_defs, snapshot.state.btc, affordOnly]);

  const handleBuy = (id: string) => {
    const now = Date.now();
    if (now - lastClickAt.current < 350) return;
    lastClickAt.current = now;
    setPending(id);
    dispatch({ action: "buy_gpu", id });
    window.setTimeout(() => setPending(null), 600);
  };

  return (
    <div className="store-panel">
      <SlotMeter snapshot={snapshot} room={room} />
      <QueueStrip queue={snapshot.queue} dispatch={dispatch} />

      <div className="catalog-tools">
        <div className="catalog-count">
          <SlidersHorizontal size={14} aria-hidden="true" />
          {visible.length} / {snapshot.gpu_defs.length} 款设备
        </div>
        <button
          type="button"
          onClick={() => setAffordOnly((v) => !v)}
          className={`filter-toggle ${affordOnly ? "active" : ""}`}
          aria-pressed={affordOnly}
        >
          {affordOnly && <Check size={13} aria-hidden="true" />}
          只看买得起
        </button>
      </div>

      {visible.length === 0 && affordOnly && (
        <div className="text-muted text-xs px-3 py-6 text-center">
          暂时没有买得起的显卡 · 卖一张拆解或挖一会儿
        </div>
      )}

      <div className="catalog-grid">
        {visible.map((def) => {
          const canAfford = snapshot.state.btc >= def.price;
          const inFlight = pending === def.id;
          const disabled = !canAfford || inFlight || slotsFull;
          // 6-state CTA: in-flight, full, broke+full, broke, full, normal.
          const buttonLabel = inFlight
            ? "下单中…"
            : slotsFull && !canAfford
              ? "机位已满"
              : slotsFull
                ? "机位已满"
                : !canAfford
                  ? "余额不足"
                  : "购买";

          return (
            <article
              key={def.id}
              className={`gpu-card tier-${def.tier} ${disabled ? "disabled" : ""}`}
            >
              <header className="gpu-card-head">
                <span className="gpu-name">{def.name}</span>
                <span className="tier-badge">{def.tier}</span>
              </header>

              <div className="gpu-card-body">
                <div className="gpu-art">
                  <img
                    className="gpu-art-image"
                    src={gpuIconSrc(def.id)}
                    alt={`${def.name} 显卡`}
                    loading="lazy"
                  />
                </div>
                <div className="gpu-card-copy">
                  <p>{def.flavor}</p>
                  <div className="gpu-specs">
                    <Stat label="效率" value={def.efficiency.toFixed(4)} />
                    <Stat label="功耗" value={def.power_draw.toFixed(2)} />
                    <Stat label="热量" value={def.heat_output.toFixed(2)} />
                  </div>
                </div>
              </div>

              <footer className="gpu-purchase">
                <div className="gpu-price-row">
                  <span className="gpu-price-label">价格</span>
                  <strong className="gpu-price">{def.price_fmt}</strong>
                  {slot && (
                    <span className="gpu-capacity">机位 {slot.used}/{slot.total}</span>
                  )}
                </div>
                <button
                  type="button"
                  className={`buy-button ${inFlight ? "pending" : ""}`}
                  disabled={disabled}
                  onClick={() => handleBuy(def.id)}
                >
                  {buttonLabel}
                </button>
                {(!canAfford || slotsFull) && (
                  <button
                    type="button"
                    className="buy-button queue"
                    onClick={() =>
                      dispatch({ action: "queue_add", queued: { action: "buy_gpu", id: def.id } })
                    }
                  >
                    排队购买
                  </button>
                )}
              </footer>
            </article>
          );
        })}
      </div>
    </div>
  );
}

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="gpu-spec">
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}
