import type { ReactNode } from "react";
import {
  ArrowUp,
  FlaskConical,
  Gauge,
  Gift,
  LogIn,
  LockOpen,
  Recycle,
  UserMinus,
  UserPlus,
  Wrench,
  type LucideIcon,
} from "lucide-react";

export type ActionIntent = "default" | "primary" | "accent" | "warn" | "danger";

const ICONS: Record<string, LucideIcon> = {
  "升": ArrowUp,
  "频": Gauge,
  "修": Wrench,
  "拆": Recycle,
  "入": LogIn,
  "解": LockOpen,
  "研": FlaskConical,
  "赏": Gift,
  "雇": UserPlus,
  "离": UserMinus,
};

interface Props {
  label: string;
  icon?: string;
  intent?: ActionIntent;
  disabled?: boolean;
  onClick: () => void;
}

export function ActionButton({
  label,
  icon,
  intent = "default",
  disabled = false,
  onClick,
}: Props): ReactNode {
  const display = icon ?? label.slice(0, 1);
  const Icon = ICONS[display];
  return (
    <button
      type="button"
      className={`action-btn ${intent}`}
      disabled={disabled}
      onClick={onClick}
    >
      <span className="action-icon" aria-hidden="true">
        {Icon ? <Icon size={14} strokeWidth={2} /> : display}
      </span>
      <span>{label}</span>
    </button>
  );
}

export function ActionBar({ children }: { children: ReactNode }): ReactNode {
  return <div className="actions">{children}</div>;
}
