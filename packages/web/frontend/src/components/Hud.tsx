import type { GameState, Room } from "../types";

interface Props {
  state: GameState;
  room: Room | null;
}

export function Hud({ state, room }: Props) {
  const heat = room ? `${room.heat.toFixed(0)}°` : "-";
  const heatMax = room ? `/ ${room.max_heat.toFixed(0)}°` : "";
  const trend = state.market_trend > 0 ? "↑" : state.market_trend < 0 ? "↓" : "→";
  const trendCls = state.market_trend > 0 ? "gain" : state.market_trend < 0 ? "loss" : "";
  const hot = !!room && room.heat_pct > 0.78;
  const netLoss = state.room_net_fmt.trim().startsWith("-");

  return (
    <section className="hud">
      <Metric label="可用资产" value={state.btc_fmt} detail={`累计 ${state.lifetime_earned_fmt}`} variant="primary" />
      <Metric
        label="每秒净收益"
        value={state.room_net_fmt}
        detail={`${state.room_earn_fmt} − ${state.room_bill_fmt}`}
        variant={netLoss ? "loss" : "gain"}
      />
      <Metric
        label="市场指数"
        value={`${state.market_price.toFixed(2)} ${trend}`}
        detail={trendCls === "gain" ? "价格走高" : trendCls === "loss" ? "价格回落" : "市场平稳"}
        variant="gold"
        valueCls={trendCls}
      />
      <Metric
        label="机房温度"
        value={`${heat} ${heatMax}`}
        detail={room ? `${room.gpu_count}/${room.slots} 槽位 · ${room.heat_tick_in}s` : ""}
        variant="heat"
        valueCls={hot ? "hot" : ""}
      />
      <Metric label="技术点" value={`${state.tech_point} TP`} detail="技能 · 研发 · 强化通用" />
    </section>
  );
}

interface MetricProps {
  label: string;
  value: string;
  detail?: string;
  variant?: "primary" | "gain" | "loss" | "heat" | "gold";
  valueCls?: string;
}

function Metric({ label, value, detail, variant, valueCls = "" }: MetricProps) {
  return (
    <div className={`metric ${variant ?? ""}`}>
      <span className="label">{label}</span>
      <strong className={`value ${valueCls}`}>{value}</strong>
      {detail ? <span className="delta">{detail}</span> : null}
    </div>
  );
}
