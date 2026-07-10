import { X } from "lucide-react";
import type { ActionRequest, QueueItem } from "../types";

interface Props {
  queue: QueueItem[];
  dispatch: (payload: ActionRequest) => void;
}

// 排队订单条：展示待执行订单（余额/机位就绪后由引擎自动执行），可单删或清空。
export function QueueStrip({ queue, dispatch }: Props) {
  if (queue.length === 0) return null;
  return (
    <div className="queue-strip">
      <span className="queue-strip-title">排队订单 {queue.length}</span>
      {queue.map((item) => (
        <span key={item.index} className="queue-chip">
          {item.label}
          <button
            type="button"
            className="queue-chip-x"
            aria-label={`取消 ${item.label}`}
            onClick={() => dispatch({ action: "queue_remove", amount: item.index })}
          >
            <X size={12} aria-hidden="true" />
          </button>
        </span>
      ))}
      <button
        type="button"
        className="queue-clear"
        onClick={() => dispatch({ action: "queue_clear" })}
      >
        清空
      </button>
    </div>
  );
}
