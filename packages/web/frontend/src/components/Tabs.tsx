import { useEffect } from "react";
import {
  BarChart3,
  BookOpenText,
  Boxes,
  Cpu,
  Map,
  ShieldCheck,
  ShoppingBag,
  Users,
  type LucideIcon,
} from "lucide-react";
import type { TabId } from "../types";

const TABS: ReadonlyArray<readonly [TabId, string, LucideIcon, string]> = [
  ["store", "商店", ShoppingBag, "1"],
  ["gpus", "机群", Cpu, "2"],
  ["rooms", "房间", Map, "3"],
  ["defense", "安防", ShieldCheck, "4"],
  ["skills", "研究", Boxes, "5"],
  ["mercs", "雇员", Users, "6"],
  ["log", "日志", BookOpenText, "7"],
  ["stats", "数据", BarChart3, "8"],
];

interface Props {
  active: TabId | null;
  onSelect: (id: TabId) => void;
}

export function Tabs({ active, onSelect }: Props) {
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (e.metaKey || e.ctrlKey || e.altKey) return;
      const idx = Number(e.key);
      if (idx >= 1 && idx <= TABS.length) {
        onSelect(TABS[idx - 1][0]);
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [onSelect]);

  return (
    <nav className="dock" aria-label="矿场功能">
      {TABS.map(([id, label, Icon, key]) => (
        <button
          key={id}
          type="button"
          className={id === active ? "active" : ""}
          title={`${label} · ${key}`}
          aria-label={label}
          aria-current={id === active ? "page" : undefined}
          onClick={() => onSelect(id)}
        >
          <span className="dock-key" aria-hidden="true">{key}</span>
          <Icon className="dock-icon" size={19} strokeWidth={1.8} aria-hidden="true" />
          <span className="dock-label">{label}</span>
        </button>
      ))}
    </nav>
  );
}
