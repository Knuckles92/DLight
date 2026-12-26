import { useState } from "react";
import { Check, Play, Trash2, PenLine } from "lucide-react";
import { Art } from "./Art";
import {
  key,
  lookOf,
  preview,
  type Entry,
  type Scene,
  type Light,
  type Look,
} from "./model";

export function Cards({
  list,
  run,
  edit,
  remove,
}: {
  list: Scene[];
  run: (s: Scene) => void;
  edit?: (s: Scene) => void;
  remove?: (id: string) => void;
}) {
  return (
    <div className="scenes">
      {list.map((s) => (
        <div className="scene" key={s.id || s.name}>
          <button onClick={() => run(s)} title={"Apply " + s.name}>
            {s.id ? (
              <div
                className="custom-art"
                style={{
                  background:
                    "linear-gradient(145deg," +
                    preview(s.look).join(",") +
                    "," +
                    preview(s.look)[0] +
                    ")",
                }}
              />
            ) : (
              <Art n={s.art} />
            )}
            <i>
              <Play size={12} fill="currentColor" />
            </i>
            <span>{s.name}</span>
          </button>
          {((s.id && remove) || (s.look.layers && edit)) && (
            <div className="sceneTools">
              {s.look.layers && edit && (
                <button
                  title={s.id ? "Edit animation" : "Customize " + s.name}
                  onClick={() => edit(s)}
                >
                  <PenLine />
                </button>
              )}
              {s.id && remove && (
                <button title="Delete scene" onClick={() => remove(s.id!)}>
                  <Trash2 />
                </button>
              )}
            </div>
          )}
        </div>
      ))}
    </div>
  );
}
export function DeviceForm({
  light,
  save,
}: {
  light: Light;
  save: (e: object) => void;
}) {
  const [name, set] = useState(light.name),
    [room, loc] = useState(light.room),
    [layout, layoutSet] = useState(
      light.order || Array.from({ length: 12 }, (_, i) => i + 1),
    ),
    [swap, pick] = useState(-1);
  return (
    <form
      className="stack"
      onSubmit={(e) => {
        e.preventDefault();
        save({
          id: "device-" + light.id,
          kind: "device",
          name,
          room,
          order: layout,
        });
      }}
    >
      <label>
        Name
        <input
          required
          maxLength={50}
          value={name}
          onChange={(e) => set(e.target.value)}
        />
      </label>
      <label>
        Room
        <input
          maxLength={50}
          placeholder="Office"
          value={room}
          onChange={(e) => loc(e.target.value)}
        />
      </label>
      {light.model === "H1630" && (
        <>
          <h3>Position layout</h3>
          <p>
            Tap two physical positions to swap their assigned colors. The top
            row is closest to the top of the lamp.
          </p>
          <div className="zones">
            {layout.map((n, i) => (
              <button
                key={i}
                type="button"
                className={swap === i ? "primary" : "soft"}
                onClick={() => {
                  if (swap < 0) {
                    pick(i);
                    return;
                  }
                  const a = layout.slice();
                  a[swap] = n;
                  a[i] = layout[swap];
                  layoutSet(a);
                  pick(-1);
                }}
              >
                {n}
              </button>
            ))}
          </div>
        </>
      )}
      <button className="primary">Save changes</button>
    </form>
  );
}
export function EntryForm({
  kind,
  all,
  targets,
  presets,
  look,
  prev,
  save,
}: {
  kind: string;
  all: Light[];
  targets: string[];
  presets: Scene[];
  look: Look;
  prev?: Entry;
  save: (e: Entry) => void;
}) {
  const [name, set] = useState(prev?.name || ""),
    [ids, choose] = useState(prev?.ids || targets),
    [time, at] = useState(prev?.time || "18:00"),
    [days, repeat] = useState(prev?.days || [1, 2, 3, 4, 5, 6, 0]),
    [action, use] = useState(-1);
  const options: Scene[] = [
    { name: "Turn on", look: { mode: "on" }, art: 0 },
    { name: "Turn off", look: { mode: "off" }, art: 0 },
    ...presets,
  ];
  const current = action < 0 ? look : options[action].look;
  return (
    <form
      className="stack"
      onSubmit={(e) => {
        e.preventDefault();
        save({
          kind,
          name,
          id: prev?.id || key(),
          ...(kind !== "scene" ? { ids } : {}),
          ...(kind !== "group" ? lookOf(current) : {}),
          ...(kind === "schedule"
            ? { time, days, enabled: prev ? !!prev.enabled : true }
            : {}),
        } as Entry);
      }}
    >
      <label>
        Name
        <input
          required
          autoFocus
          placeholder={
            {
              scene: "Evening glow",
              group: "Downstairs",
              schedule: "Wind down",
            }[kind]
          }
          maxLength={50}
          value={name}
          onChange={(e) => set(e.target.value)}
        />
      </label>
      {kind === "schedule" && (
        <>
          <label>
            Action
            <select value={action} onChange={(e) => use(+e.target.value)}>
              <option value={-1}>
                {prev ? "Saved" : "Current"} setting · {look.mode}
              </option>
              {options.map((o, i) => (
                <option value={i} key={i}>
                  {o.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            Server time
            <input
              required
              type="time"
              value={time}
              onChange={(e) => at(e.target.value)}
            />
          </label>
          <div className="line justify-between">
            {["Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"].map((n, i) => {
              const d = (i + 1) % 7;
              return (
                <button
                  key={d}
                  type="button"
                  className={days.includes(d) ? "primary day" : "soft day"}
                  onClick={() =>
                    repeat(
                      days.includes(d)
                        ? days.filter((j) => j !== d)
                        : [...days, d],
                    )
                  }
                >
                  {n}
                </button>
              );
            })}
          </div>
        </>
      )}
      {kind !== "scene" && (
        <fieldset className="stack">
          <legend>Lights</legend>
          {all.map((l) => (
            <label className="line" key={l.id}>
              <input
                type="checkbox"
                checked={ids.includes(l.id)}
                onChange={(e) =>
                  choose(
                    e.target.checked
                      ? [...ids, l.id]
                      : ids.filter((j) => j !== l.id),
                  )
                }
              />
              {l.name}
            </label>
          ))}
        </fieldset>
      )}
      {kind === "scene" && (
        <p>
          Captures {current.mode} settings
          {current.brightness ? " at " + current.brightness + "%" : ""}.
        </p>
      )}
      <button
        disabled={kind !== "scene" && (!ids.length || !days.length)}
        className="primary"
      >
        <Check /> Save {kind}
      </button>
    </form>
  );
}
