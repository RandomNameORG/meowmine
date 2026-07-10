import { ActionBar, ActionButton } from "../components/ActionButton";
import { QueueStrip } from "../components/QueueStrip";
import type { ActionRequest, Snapshot } from "../types";

interface Props {
  snapshot: Snapshot;
  dispatch: (payload: ActionRequest) => void;
}

export function RoomsPanel({ snapshot, dispatch }: Props) {
  return (
    <>
      <QueueStrip queue={snapshot.queue} dispatch={dispatch} />
      <div className="list">
        {snapshot.rooms.map((room) => {
          const canAfford = snapshot.state.btc >= room.unlock_cost;
          return (
            <article
              key={room.id}
              className={`row room-card ${room.current ? "current" : ""} ${room.unlocked ? "" : "locked"}`}
            >
              <div className="room-card-media">
                <img src={room.background} alt={`${room.name} 场景`} loading="lazy" />
                <span className="room-card-capacity">
                  {room.unlocked ? `${room.gpu_count}/${room.slots}` : room.unlock_cost_fmt}
                </span>
              </div>
              <div className="room-card-content">
                <div className="row-head">
                  <span className="row-title">{room.name}</span>
                  {room.current && <span className="tag current">当前</span>}
                </div>
                <div className="copy">{room.flavor}</div>
                <div className="facts">
                  <span className="fact">net {room.net_fmt}</span>
                  <span className="fact">heat {room.heat ? room.heat.toFixed(0) : 0}°</span>
                  <span className="fact">tick {room.heat_tick_in || 0}s</span>
                </div>
                <ActionBar>
                  {room.unlocked ? (
                    <ActionButton
                      label={room.current ? "已在此处" : "进入"}
                      icon="入"
                      intent="primary"
                      disabled={room.current}
                      onClick={() => dispatch({ action: "switch_room", id: room.id })}
                    />
                  ) : (
                    <>
                      <ActionButton
                        label={canAfford ? "解锁" : "余额不足"}
                        icon="解"
                        intent="primary"
                        disabled={!canAfford}
                        onClick={() => dispatch({ action: "unlock_room", id: room.id })}
                      />
                      {!canAfford && (
                        <ActionButton
                          label="排队解锁"
                          icon="队"
                          onClick={() =>
                            dispatch({
                              action: "queue_add",
                              queued: { action: "unlock_room", id: room.id },
                            })
                          }
                        />
                      )}
                    </>
                  )}
                </ActionBar>
              </div>
            </article>
          );
        })}
      </div>
    </>
  );
}
