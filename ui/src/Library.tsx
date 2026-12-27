import { useState } from "react";
import { Check, Plus, Search, Trash2, PenLine, Sparkles } from "lucide-react";
import { Art } from "./Art";
import {
  key,
  lookOf,
  preview,
  sceneKey,
  suggestedRooms,
  type Entry,
  type Scene,
  type Light,
  type Look,
  type State,
} from "./model";
import { FadeSelect } from "./Fade";
import { TimingFields, type Timing } from "./Timing";

export function SceneLibrary({
  scenes,
  notes,
  playing,
  run,
  edit,
  remove,
  create,
}: {
  scenes: Scene[];
  /** Text shown above the scenes of one group. */
  notes: Record<string, string>;
  playing?: string;
  run: (s: Scene) => void;
  edit: (s: Scene) => void;
  remove: (id: string) => void;
  create?: () => void;
}) {
  const [choice, setChoice] = useState("All"),
    [query, setQuery] = useState("");
  const groups = ["All", ...new Set(scenes.map((s) => s.group || "Other"))];
  // A group can disappear when another light is selected.
  const group = groups.includes(choice) ? choice : "All",
    words = query.trim().toLowerCase();
  const list = scenes.filter(
    (s) =>
      (group === "All" || (s.group || "Other") === group) &&
      (s.name + " " + (s.group || "")).toLowerCase().includes(words),
  );
  return (
    <section className="panel library" aria-label="Scenes">
      <div className="library-head">
        <div className="line flex-wrap">
          <h2>Scenes</h2>
          <label className="search">
            <Search size={16} />
            <input
              type="search"
              aria-label="Search scenes"
              placeholder="Search scenes"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </label>
          <button
            className="primary"
            disabled={!create}
            title={create ? undefined : "Select H1630 lamps to animate them"}
            onClick={create}
          >
            <Plus /> New animation
          </button>
        </div>
        <div className="moods" role="group" aria-label="Filter scenes">
          {groups.map((g) => (
            <button
              key={g}
              aria-pressed={group === g}
              className={group === g ? "active" : ""}
              onClick={() => setChoice(g)}
            >
              {g}
            </button>
          ))}
        </div>
      </div>
      <div className="library-body">
        {notes[group] && <p className="mb-4">{notes[group]}</p>}
        <div className="scenes">
          {list.map((s) => {
            const on = sceneKey(s) === playing;
            return (
              <div className={on ? "scene playing" : "scene"} key={sceneKey(s)}>
                <button
                  aria-pressed={on}
                  onClick={() => run(s)}
                  title={"Apply " + s.name}
                >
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
                  {on && <i>Playing</i>}
                  <span>{s.name}</span>
                </button>
                {(s.id || s.look.layers) && (
                  <div className="sceneTools">
                    {s.look.layers && (s.id || create) && (
                      <button
                        title={s.id ? "Edit " + s.name : "Customize " + s.name}
                        onClick={() => edit(s)}
                      >
                        <PenLine />
                      </button>
                    )}
                    {s.id && (
                      <button
                        title={"Delete " + s.name}
                        onClick={() => remove(s.id!)}
                      >
                        <Trash2 />
                      </button>
                    )}
                  </div>
                )}
              </div>
            );
          })}
        </div>
        {!list.length && <p role="status">No scenes match that search.</p>}
      </div>
    </section>
  );
}
export function DeviceForm({
  light,
  save,
  identify,
}: {
  light: Light;
  save: (e: object) => void;
  identify?: (id: string) => void;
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
      {identify && (
        <button
          type="button"
          className="soft self-start"
          disabled={!light.online}
          onClick={() => identify(light.id)}
        >
          <Sparkles size={15} />
          {light.identifying ? "Blinking…" : "Blink to identify"}
        </button>
      )}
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
      <div className="room-chips">
        {suggestedRooms.map((r) => (
          <button
            key={r}
            type="button"
            className={room === r ? "active" : ""}
            onClick={() => loc(room === r ? "" : r)}
          >
            {r}
          </button>
        ))}
      </div>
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
  sun,
  save,
}: {
  kind: string;
  all: Light[];
  targets: string[];
  presets: Scene[];
  look: Look;
  prev?: Entry;
  sun?: State["sun"];
  save: (e: Entry) => void;
}) {
  const [name, set] = useState(prev?.name || ""),
    [ids, choose] = useState(prev?.ids || targets),
    [timing, setTiming] = useState<Timing | undefined>(
      prev?.at
        ? { at: prev.at }
        : prev
          ? {
              time: prev.time,
              event: prev.event,
              offset: prev.offset,
              days: prev.days,
            }
          : { time: "18:00", days: [1, 2, 3, 4, 5, 6, 0] },
    ),
    [fade, setFade] = useState(prev?.transition || 0),
    [action, use] = useState(-1);
  const options: Scene[] = [
    { name: "Turn on", look: { mode: "on" }, art: 0 },
    { name: "Turn off", look: { mode: "off" }, art: 0 },
    {
      name: "Wake-up light",
      look: { mode: "wake", brightness: 100, kelvin: 4000 },
      art: 0,
    },
    ...presets,
  ];
  const current = action < 0 ? look : options[action].look;
  const waking = current.mode === "wake";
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
            ? {
                ...timing,
                transition: fade || undefined,
                enabled: prev ? !!prev.enabled : true,
              }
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
            <select
              value={action}
              onChange={(e) => {
                const n = +e.target.value;
                use(n);
                setFade(
                  options[n]?.look.mode === "wake"
                    ? 1800
                    : options[n]?.look.transition || 0,
                );
              }}
            >
              <option value={-1}>
                {prev ? "Saved" : "Current"} setting ·{" "}
                {look.mode === "wake" ? "wake-up light" : look.mode}
              </option>
              {options.map((o, i) => (
                <option value={i} key={i}>
                  {o.name}
                </option>
              ))}
            </select>
          </label>
          <FadeSelect
            label={waking ? "Brighten over" : "Fade"}
            value={fade}
            change={setFade}
          />
          {waking && (
            <p>
              Starts dim and warm at the scheduled time and reaches full
              brightness {fade ? "when the fade ends" : "after 30 minutes"}.
            </p>
          )}
          <TimingFields prev={prev} sun={sun} change={setTiming} />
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
        disabled={
          (kind !== "scene" && !ids.length) || (kind === "schedule" && !timing)
        }
        className="primary"
      >
        <Check /> Save {kind}
      </button>
    </form>
  );
}
