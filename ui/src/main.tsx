import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import "@fontsource-variable/manrope";
import {
  SlidersHorizontal,
  Layers3,
  Timer,
  AudioLines,
  Settings2,
  Radio,
  Plus,
  LampFloor,
  Power,
  ChevronRight,
  MoreHorizontal,
  Menu,
  X,
  RefreshCw,
  ArrowRight,
  Square,
  Trash2,
  PenLine,
  Wifi,
  LayoutGrid,
  Undo2,
  Sparkles,
} from "lucide-react";
import { Lamp } from "./Art";
import { Controls, Brightness, Mixer } from "./Editor";
import { Cards, DeviceForm, EntryForm } from "./Library";
import { Onboarding } from "./Onboarding";
import Sync from "./Sync";
import { AUTO, FadeSelect, left } from "./Fade";
import { describe, repeats } from "./Timing";
import { InstallPanel, LocationForm } from "./Server";
import {
  type Look,
  type State,
  type Light,
  type Entry,
  type Scene,
  post,
  preview,
  lookOf,
  scenes,
  nativeScenes,
  nativeModes,
  modelLabel,
  isDefaultName,
} from "./model";
import "./style.css";

const nav = [
  ["Controller", SlidersHorizontal],
  ["Scenes", Layers3],
  ["Schedules", Timer],
  ["Live sync", AudioLines],
  ["Settings", Settings2],
] as const;
const empty: State = {
  lights: [],
  items: [],
  demo: false,
  mqtt: false,
  timezone: "",
};
const idOf = (l: Light) => "lamp:" + l.id;
function App() {
  const [data, state] = useState(empty),
    [connected, connection] = useState(false),
    [nature, setNature] = useState<Scene[]>([]),
    [natural, setNatural] = useState<Scene[]>([]),
    [cloudScenes, setCloudScenes] = useState(false),
    [page, go] = useState(0),
    [target, pick] = useState(""),
    [menu, toggle] = useState(false),
    [modal, dialog] = useState(""),
    [draft, setDraft] = useState<Look | null>(null),
    [override, temp] = useState<Partial<Look>>({}),
    [editing, edit] = useState<Entry>(),
    [toast, notify] = useState(""),
    [pending, work] = useState(0),
    [fade, setFade] = useState(AUTO),
    [mood, setMood] = useState("All");
  const timer = useRef(0),
    generation = useRef(0),
    notice = useRef(0);
  useEffect(() => {
    let active = true,
      ws: WebSocket,
      t = 0;
    function connect() {
      fetch("/api/presets")
        .then((r) => r.json())
        .then((rows: (Scene & { collection?: string })[]) => {
          if (active) setNature(rows.filter((s) => s.collection === "nature"));
        })
        .catch(() => {
          if (active) setNature([]);
        });
      fetch("/api/natural")
        .then((res) => res.json())
        .then((rows: { name: string; mode: string; cloud?: boolean }[]) => {
          if (!active) return;
          setCloudScenes(rows.some((r) => r.cloud));
          const art: Record<string, number> = {
            natural_wave: 2,
            natural_fire: 3,
            natural_cherry_blossoms: 4,
            natural_forest: 5,
            natural_waterfall: 2,
            natural_rainforest: 5,
          };
          setNatural(
            rows.map(({ name, mode }) => ({
              name,
              look: { mode },
              art: art[mode] ?? 0,
            })),
          );
        })
        .catch(() => {
          if (active) setNatural([]);
        });
      ws = new WebSocket(
        (location.protocol === "https:" ? "wss://" : "ws://") +
          location.host +
          "/api/ws",
      );
      ws.onmessage = (e) => {
        if (active) {
          state(JSON.parse(e.data));
          connection(true);
        }
      };
      ws.onclose = () => {
        if (active) {
          connection(false);
          t = window.setTimeout(connect, 1800);
        }
      };
    }
    connect();
    return () => {
      active = false;
      ws.close();
      clearTimeout(t);
    };
  }, []);
  useEffect(() => {
    const escape = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        dialog("");
        toggle(false);
      }
    };
    window.addEventListener("keydown", escape);
    return () => window.removeEventListener("keydown", escape);
  }, []);
  const lampScenes = [...nativeScenes, ...natural];
  const lampModes = [...nativeModes, ...natural.map((s) => s.look.mode)];
  const { lights, items } = data,
    groups = items.filter((i) => i.kind === "group"),
    saved: Scene[] = items
      .filter((i) => i.kind === "scene")
      .map((i) => ({ id: i.id, name: i.name, art: 0, look: lookOf(i) })),
    presets = [...saved, ...scenes, ...nature],
    moods = [
      "All",
      ...new Set(scenes.map((s) => s.mood).filter((m): m is string => !!m)),
    ],
    // Firmware scenes have their own section, On the lamp.
    visibleScenes = scenes.filter(
      (s) =>
        !nativeModes.includes(s.look.mode) &&
        (mood === "All" || s.mood === mood),
    ),
    schedules = items.filter((i) => i.kind === "schedule");
  const rooms = [...new Set(lights.map((l) => l.room).filter(Boolean))];
  const initial = lights.find((l) => l.id === "demo-1") ?? lights[0];
  const current = target || (initial ? idOf(initial) : "");
  useEffect(() => {
    if (!target && initial) pick(idOf(initial));
  }, [initial, target]);
  const group = groups.find((g) => g.id === current);
  const selected = lights.filter(
    (l) =>
      current === "all" ||
      idOf(l) === current ||
      current === "room:" + l.room ||
      group?.ids?.includes(l.id),
  );
  const ids = selected.map((l) => l.id),
    first = selected[0],
    single = current.startsWith("lamp:"),
    title = single
      ? first?.name
      : current === "all"
        ? "All lights"
        : group?.name || current.slice(5);
  const light: Light = {
      ...first,
      ...override,
      on: selected.some((l) => l.on),
    },
    advanced = selected.every((l) => l.model === "H1630"),
    ready = connected && !!first && selected.every((l) => l.online);
  const show = (s: string) => {
    notify(s);
    clearTimeout(notice.current);
    notice.current = window.setTimeout(() => notify(""), 3500);
  };
  const action = async (op: string, p: unknown) => {
    try {
      work((v) => v + 1);
      state(await post(op, p));
      return true;
    } catch (e) {
      show((e as Error).message);
      return false;
    } finally {
      work((v) => v - 1);
    }
  };
  function cancelDraft() {
    clearTimeout(timer.current);
    generation.current++;
    temp({});
    setDraft(null);
  }
  function navigate(n: number, t?: string) {
    cancelDraft();
    go(n);
    toggle(false);
    dialog("");
    if (t) pick(t);
  }
  function send(l: Look) {
    cancelDraft();
    if (!ready) {
      show("Select connected lights first");
      return Promise.resolve(false);
    }
    if (!advanced && ["animation", "zones", ...lampModes].includes(l.mode)) {
      show("Select H1630 lamps for this scene");
      return Promise.resolve(false);
    }
    if (l.mode === "white" && selected.some((d) => d.model === "WLED")) {
      show("Select Govee lights for white temperature");
      return Promise.resolve(false);
    }
    return action("control", { ids, ...withFade(l) });
  }
  // Any choice but Automatic replaces the fade a scene brings.
  const withFade = (l: Look): Look =>
    fade === AUTO || l.mode === "stop"
      ? l
      : { ...l, transition: fade || undefined };
  const queue = (l: Look) => {
    if (!ready) {
      show("Lamp offline");
      return;
    }
    if (l.mode === "white" && selected.some((d) => d.model === "WLED")) {
      show("Select Govee lights for white temperature");
      return;
    }
    const next = { ...override, ...l };
    if (l.mode === "brightness" && override.mode) next.mode = override.mode;
    if (next.mode === "color") {
      next.kelvin = 0;
      next.layers = undefined;
      next.zones = undefined;
    }
    const revision = ++generation.current;
    clearTimeout(timer.current);
    temp(next.mode === "brightness" ? { brightness: l.brightness } : next);
    timer.current = window.setTimeout(async () => {
      await action("control", { ids, ...withFade(next) });
      if (revision === generation.current) temp({});
    }, 160);
  };
  const save = async (item: object) => {
    if (await action("save", item)) {
      dialog("");
      show("Saved");
    }
  };
  function open(kind: string, entry?: Entry) {
    if (kind === "schedule") setDraft(null);
    edit(entry);
    dialog(kind);
  }
  const remove = async (id: string) => {
    if (
      confirm("Delete this saved item?") &&
      (await action("remove", { id }))
    ) {
      if (target === id) pick("");
      show("Deleted");
    }
  };
  const apply = (s: Scene) => {
    send(s.look).then((ok) => {
      if (ok) show(s.name + " applied");
    });
  };
  const sceneLook = draft ? { brightness: light.brightness, ...draft } : light;
  function customize(s: Scene) {
    setDraft(s.look);
    open("mixer");
  }
  const [setupOpen, setSetupOpen] = useState(false);
  const onboardAuto = useRef(false);
  useEffect(() => {
    if (
      !onboardAuto.current &&
      connected &&
      !data.demo &&
      data.onboarded === false
    ) {
      onboardAuto.current = true;
      setSetupOpen(true);
    }
  }, [connected, data.demo, data.onboarded]);
  function scan() {
    void action("scan", {});
    show(
      data.demo
        ? "Simulator uses two sample lights"
        : "Searching your network…",
    );
  }
  const identify = async (id: string) => {
    const ok = await action("identify", { id });
    if (ok) show("Blinking light…");
    return ok;
  };
  const addWLED = async (ip: string, name?: string) => {
    try {
      work((v) => v + 1);
      state(await post("wled", { ip, ...(name ? { name } : {}) }));
      show("WLED device added");
      return "";
    } catch (e) {
      return (e as Error).message;
    } finally {
      work((v) => v - 1);
    }
  };
  const removeWLED = async (id: string) => {
    if (await action("remove", { id })) {
      if (target === "lamp:" + id) pick("");
      show("WLED removed");
      return true;
    }
    return false;
  };
  const showOnboarding =
    setupOpen || (connected && !data.demo && data.onboarded === false);
  const finishOnboarding = async () => {
    setSetupOpen(false);
    if (!data.demo) {
      await action("onboarding", { complete: true });
    }
  };
  const running = ["animation", "zones", "live", ...lampModes].includes(
    light.mode,
  );
  if (showOnboarding) {
    return (
      <>
        <Onboarding
          data={data}
          connected={connected}
          scan={scan}
          identify={identify}
          addWLED={addWLED}
          removeWLED={removeWLED}
          save={(item) => action("save", item)}
          applyLook={(targetIds, look) =>
            action("control", { ids: targetIds, ...look })
          }
          finish={finishOnboarding}
        />
        {toast && (
          <div role="status" className="toast">
            {toast}
          </div>
        )}
      </>
    );
  }
  return (
    <div className="shell">
      {menu && (
        <button
          className="shade"
          aria-label="Close navigation"
          onClick={() => toggle(false)}
        />
      )}
      <aside className={menu ? "open" : ""}>
        <div className="brand">
          <img width="36" height="36" src="/logo.svg" />
          DLight
          <button className="mobile ml-auto" onClick={() => toggle(false)}>
            <X />
          </button>
        </div>
        <nav>
          {nav.slice(0, 4).map(([name, Icon], i) => (
            <button
              key={name}
              onClick={() => navigate(i)}
              className={page === i ? "active" : ""}
            >
              <Icon />
              {name}
            </button>
          ))}
        </nav>
        <div className="sideLine" />
        <div className="sideTitle">
          My lights
          <button title="Discover lights" onClick={scan}>
            <RefreshCw />
          </button>
        </div>
        <nav className="lights">
          {lights.map((l) => (
            <button
              key={l.id}
              onClick={() => navigate(0, idOf(l))}
              className={current === idOf(l) ? "chosen" : ""}
            >
              <LampFloor />
              <span>{l.name}</span>
              <i
                style={{ color: l.on && l.online ? preview(l)[0] : "#53535e" }}
              />
            </button>
          ))}
          {!lights.length && (
            <button onClick={scan}>
              <Radio /> Find lights
            </button>
          )}
        </nav>
        <div className="sideTitle">
          Groups
          <button title="Create group" onClick={() => open("group")}>
            <Plus />
          </button>
        </div>
        <nav className="lights">
          {lights.length > 1 && (
            <button
              className={current === "all" ? "chosen" : ""}
              onClick={() => navigate(0, "all")}
            >
              <LayoutGrid />
              All lights
            </button>
          )}
          {rooms.map((r) => (
            <button
              className={current === "room:" + r ? "chosen" : ""}
              key={r}
              onClick={() => navigate(0, "room:" + r)}
            >
              <LayoutGrid />
              {r}
            </button>
          ))}
          {groups.map((g) => (
            <button
              key={g.id}
              className={g.id === current ? "chosen" : ""}
              onClick={() => navigate(0, g.id)}
            >
              <Layers3 />
              {g.name}
            </button>
          ))}
        </nav>
        <footer>
          <nav>
            <button
              className={page === 4 ? "active" : ""}
              onClick={() => navigate(4)}
            >
              <Settings2 />
              Settings
            </button>
          </nav>
          <div className="sideLine" />
          <div className="server">
            <i className={connected ? "dot" : "dot down"} />
            {!connected
              ? "Reconnecting…"
              : data.demo
                ? "Simulator"
                : "Server connected"}
          </div>
        </footer>
      </aside>
      <main>
        <div className="top">
          <button
            aria-label="Navigation"
            className="mobile"
            onClick={() => toggle(true)}
          >
            <Menu />
          </button>
          <span>{nav[page][0]}</span>
          {page === 0 && first && (
            <>
              <ChevronRight size={15} />
              <span>{title}</span>
            </>
          )}
          <div className="ml-auto line small">
            {pending > 0 && <RefreshCw size={14} className="spin" />}
            {!!data.undo && (
              <button
                className="soft"
                title="Undo the last change to your lights"
                disabled={!connected}
                onClick={async () => {
                  cancelDraft();
                  if (await action("undo", {})) show("Change undone");
                }}
              >
                <Undo2 /> Undo
              </button>
            )}
            <Wifi size={16} />
            {data.demo ? "Demo mode" : connected ? "Local network" : "Offline"}
          </div>
        </div>
        <div className="content">
          {page === 0 && first ? (
            <>
              <header>
                <div>
                  <h1>{title}</h1>
                  <p>
                    {single
                      ? modelLabel(first.model) +
                        (first.model !== "WLED" ? " · " + first.model : "")
                      : selected.length + " lights"}{" "}
                  </p>
                </div>
                <div className="line">
                  <span className="status">
                    <i className={ready ? "dot" : "dot down"} />
                    {ready ? "Online" : "Offline"}
                  </span>
                  <button
                    disabled={!ready}
                    className={"switch " + (light.on ? "on" : "")}
                    role="switch"
                    aria-checked={!!light.on}
                    aria-label="Power"
                    onClick={() => send({ mode: light.on ? "off" : "on" })}
                  >
                    <i>
                      <Power />
                    </i>
                  </button>
                  {(single || group) && (
                    <button
                      aria-label="Edit light or group"
                      className="square"
                      onClick={() =>
                        group ? open("group", group) : open("device")
                      }
                    >
                      <MoreHorizontal />
                    </button>
                  )}
                </div>
              </header>
              {light.error && <p role="alert">{light.error}</p>}
              <div className="pair">
                <div className="room">
                  <Lamp
                    look={
                      !draft && light.frame
                        ? { ...light, zones: light.frame }
                        : sceneLook
                    }
                    on={light.on || !!draft}
                    brightness={light.brightness || 1}
                  />
                  <div className="badge">
                    <i style={{ background: preview(sceneLook)[0] }} />
                    {draft
                      ? "Preview"
                      : light.fade
                        ? "Fading · " + left(light.fade.remaining)
                        : !light.on
                          ? "Off"
                          : (
                              {
                                white: "White",
                                color: "Solid color",
                                zones: "12 zones",
                                animation: "Animation",
                                rainbow: "Rainbow",
                                live: "Live sync",
                              } as Record<string, string>
                            )[light.mode] ||
                            lampScenes.find((s) => s.look.mode === light.mode)
                              ?.name}
                  </div>
                  {running && (
                    <button
                      className="stop"
                      onClick={() => send({ mode: "stop" })}
                    >
                      <Square size={13} /> Stop
                    </button>
                  )}
                  <Brightness
                    value={light.brightness || 1}
                    send={(brightness) =>
                      queue({ mode: "brightness", brightness })
                    }
                  />
                </div>
                <Controls
                  key={current}
                  light={light}
                  change={queue}
                  send={send}
                  save={() => open("scene")}
                  select={setDraft}
                  advanced={advanced}
                  fade={fade}
                  setFade={setFade}
                />
              </div>
              <div className="sectionHead">
                <h2>Quick scenes</h2>
                <button className="link" onClick={() => navigate(1)}>
                  View all <ArrowRight />
                </button>
              </div>
              <Cards list={presets.slice(0, 6)} run={apply} />
            </>
          ) : (
            <>
              <header>
                <div>
                  <h1>{page === 0 ? "Find your lights" : nav[page][0]}</h1>
                  <p>
                    {
                      [
                        "Turn on LAN Control in Govee Home to get started.",
                        "Choose a look or design a layered animation.",
                        "Schedules run on the server · " + data.timezone,
                        "Use a screen or microphone to drive your lights.",
                        "Manage lights, rooms and connections.",
                      ][page]
                    }
                  </p>
                </div>
              </header>
              {page === 0 && (
                <div className="panel stack">
                  <Radio size={40} />
                  <h2>
                    {connected
                      ? "Searching for lights…"
                      : "Connecting to DLight…"}
                  </h2>
                  <p>
                    Keep the server on the same network as your lights. Close
                    other controllers using UDP port 4002.
                  </p>
                  <div className="line flex-wrap">
                    <button className="primary" onClick={scan}>
                      Scan again
                    </button>
                    <button
                      className="soft"
                      onClick={() => setSetupOpen(true)}
                    >
                      <Sparkles size={15} /> Open setup guide
                    </button>
                  </div>
                </div>
              )}
              {page > 0 && page < 4 && (
                <div className="line target flex-wrap">
                  <LampFloor />
                  <select
                    aria-label="Target"
                    value={current}
                    onChange={(e) => navigate(page, e.target.value)}
                  >
                    {lights.map((l) => (
                      <option key={l.id} value={idOf(l)}>
                        {l.name}
                      </option>
                    ))}
                    <option value="all">All lights</option>
                    {rooms.map((r) => (
                      <option value={"room:" + r} key={r}>
                        {r}
                      </option>
                    ))}
                    {groups.map((g) => (
                      <option value={g.id} key={g.id}>
                        {g.name}
                      </option>
                    ))}
                  </select>
                  {page === 1 && (
                    <FadeSelect auto value={fade} change={setFade} />
                  )}
                  {page === 1 && (
                    <button
                      disabled={!ready || !advanced}
                      className="primary ml-auto"
                      onClick={() => {
                        setDraft(null);
                        open("mixer");
                      }}
                    >
                      <Plus /> Animation
                    </button>
                  )}
                  {page === 2 && (
                    <button
                      className="primary ml-auto"
                      disabled={!first}
                      onClick={() => open("schedule")}
                    >
                      <Plus /> Schedule
                    </button>
                  )}
                </div>
              )}
              {page === 1 && (
                <>
                  {running && (
                    <div className="line flex-wrap">
                      <button
                        className="soft"
                        onClick={() => send({ mode: "stop" })}
                      >
                        Stop{" "}
                        {lampScenes.find((s) => s.look.mode === light.mode)
                          ?.name ?? light.mode}
                      </button>
                      {light.mode === "animation" &&
                        light.layers &&
                        advanced && (
                          <button
                            className="soft"
                            onClick={() => {
                              setDraft(lookOf(light));
                              open("mixer");
                            }}
                          >
                            <PenLine /> Edit current animation
                          </button>
                        )}
                    </div>
                  )}
                  {saved.length > 0 && (
                    <>
                      <h2 className="sectionHead">Saved</h2>
                      <Cards
                        list={saved}
                        run={apply}
                        edit={(s) => {
                          setDraft(s.look);
                          open(
                            "mixer",
                            items.find((i) => i.id === s.id),
                          );
                        }}
                        remove={remove}
                      />
                    </>
                  )}
                  {advanced && nature.length > 0 && (
                    <section aria-label="Nature animations">
                      <h2 className="sectionHead">Nature animations</h2>
                      <Cards list={nature} run={apply} edit={customize} />
                    </section>
                  )}
                  {advanced && natural.length > 0 && (
                    <section aria-label="Natural">
                      <h2 className="sectionHead">Natural</h2>
                      <p className="mb-4">
                        {cloudScenes
                          ? "These scenes use Govee’s online service for the selected H1630."
                          : "Experimental LAN playback. Some H1630 lamps show solid red. Use Stop to return to the underlying color."}
                      </p>
                      <Cards list={natural} run={apply} />
                    </section>
                  )}
                  <div className="sectionHead flex-wrap">
                    <h2>DLight scenes</h2>
                    <div className="moods" role="tablist" aria-label="Filter scenes by mood">
                      {moods.map((m) => (
                        <button
                          key={m}
                          role="tab"
                          aria-selected={mood === m}
                          className={mood === m ? "active" : ""}
                          onClick={() => setMood(m)}
                        >
                          {m}
                        </button>
                      ))}
                    </div>
                  </div>
                  <Cards
                    list={visibleScenes}
                    run={apply}
                    edit={advanced ? customize : undefined}
                  />
                  {advanced && (
                    <>
                      <h2 className="sectionHead">On the lamp</h2>
                      <p className="mb-4">
                        Firmware scenes run on the H1630. Availability varies by
                        firmware.
                      </p>
                      <Cards list={nativeScenes} run={apply} />
                    </>
                  )}
                </>
              )}
              {page === 2 && (
                <div className="stack">
                  {schedules.length === 0 && (
                    <div className="panel stack">
                      <Timer />
                      <h2>No schedules yet</h2>
                      <p>
                        Automate a scene or set a time for your lights to switch
                        on or off.
                      </p>
                    </div>
                  )}
                  {schedules.map((i) => (
                    <div className="panel line flex-wrap" key={i.id}>
                      <div>
                        <h2>
                          {describe(i, data.sun)} · {i.name}
                        </h2>
                        <p>
                          {repeats(i)} ·{" "}
                          {i.mode === "wake" ? "wake-up light" : i.mode}
                          {i.transition
                            ? " over " + left(i.transition)
                            : ""} ·{" "}
                          {i.ids
                            ?.map(
                              (id) =>
                                lights.find((l) => l.id === id)?.name ||
                                "Offline light",
                            )
                            .join(", ")}
                        </p>
                      </div>
                      <button
                        className="soft ml-auto"
                        onClick={() => save({ ...i, enabled: !i.enabled })}
                      >
                        {i.enabled ? "Enabled" : "Paused"}
                      </button>
                      <button
                        title="Edit schedule"
                        onClick={() => open("schedule", i)}
                      >
                        <PenLine />
                      </button>
                      <button title="Remove" onClick={() => remove(i.id)}>
                        <Trash2 />
                      </button>
                    </div>
                  ))}
                </div>
              )}
              {page === 3 && <Sync ids={ids} enabled={ready && advanced} />}
              {page === 4 && (
                <div className="stack">
                  <div className="panel stack">
                    <div className="line flex-wrap">
                      <h2>Devices</h2>
                      <button
                        className="link ml-auto"
                        onClick={() => setSetupOpen(true)}
                      >
                        <Sparkles size={15} /> Setup wizard
                      </button>
                      <button className="link" onClick={scan}>
                        Discover <RefreshCw />
                      </button>
                    </div>
                    {lights.map((l) => (
                      <div className="device-row" key={l.id}>
                        <button
                          className="line"
                          onClick={() => {
                            cancelDraft();
                            pick(idOf(l));
                            open("device");
                          }}
                        >
                          <LampFloor />
                          <span>
                            {l.name}
                            {!isDefaultName(l) && " · " + l.model}
                            {l.room && " · " + l.room}
                          </span>
                          <PenLine className="ml-auto" />
                        </button>
                        <button
                          className="soft"
                          title="Blink to identify"
                          disabled={!l.online}
                          onClick={() => void identify(l.id)}
                        >
                          <Sparkles size={14} />
                          {l.identifying ? "Blinking…" : "Blink"}
                        </button>
                        {l.model === "WLED" && (
                          <button
                            className="square"
                            title="Remove WLED device"
                            onClick={() => void removeWLED(l.id)}
                          >
                            <Trash2 size={15} />
                          </button>
                        )}
                      </div>
                    ))}
                  </div>
                  <div className="panel stack">
                    <div className="line">
                      <h2>Groups</h2>
                      <button
                        className="link ml-auto"
                        onClick={() => open("group")}
                      >
                        <Plus /> Group
                      </button>
                    </div>
                    {groups.map((g) => (
                      <div className="line" key={g.id}>
                        <span>{g.name}</span>
                        <button
                          className="ml-auto"
                          onClick={() => open("group", g)}
                        >
                          <PenLine />
                        </button>
                        <button title="Delete" onClick={() => remove(g.id)}>
                          <Trash2 />
                        </button>
                      </div>
                    ))}
                  </div>
                  <LocationForm
                    key={JSON.stringify([
                      data.sun?.latitude,
                      data.sun?.longitude,
                    ])}
                    sun={data.sun}
                    save={save}
                  />
                  <InstallPanel />
                  <div className="panel stack">
                    <h2>Server</h2>
                    <p>
                      {data.demo
                        ? "Simulator · No network devices"
                        : "Direct LAN control"}{" "}
                      · {data.timezone}
                    </p>
                    <p>
                      MQTT / Home Assistant ·{" "}
                      {data.mqtt ? "Connected" : "Disconnected"}
                    </p>
                    <p>REST API · /api/state &nbsp; WebSocket · /api/ws</p>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      </main>
      {modal && (
        <div
          className="overlay"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget) dialog("");
          }}
        >
          <div className="modal panel stack" role="dialog" aria-modal="true">
            <div className="line">
              <h2>
                {modal === "device"
                  ? "Device settings"
                  : modal === "mixer"
                    ? "Animation studio"
                    : (editing
                        ? "Edit "
                        : modal === "scene"
                          ? "Save "
                          : "New ") + modal}
              </h2>
              <button
                aria-label="Close"
                className="ml-auto"
                onClick={() => dialog("")}
              >
                <X />
              </button>
            </div>
            {modal === "device" && first ? (
              <DeviceForm light={first} save={save} identify={identify} />
            ) : modal === "mixer" ? (
              <Mixer
                initial={draft?.layers}
                brightness={draft?.brightness}
                transition={draft?.transition}
                run={async (l) => {
                  const ok = await send(l);
                  if (ok) dialog("");
                  return ok;
                }}
                save={(l) => {
                  setDraft(l);
                  dialog("scene");
                }}
              />
            ) : (
              <EntryForm
                kind={modal}
                all={lights}
                targets={ids}
                presets={
                  advanced
                    ? [
                        ...presets,
                        ...natural.map((s) => ({
                          ...s,
                          name: "Natural · " + s.name,
                        })),
                      ]
                    : presets
                }
                look={editing && modal === "schedule" ? editing : sceneLook}
                prev={editing}
                sun={data.sun}
                save={save}
              />
            )}
          </div>
        </div>
      )}
      {toast && (
        <div role="status" className="toast">
          {toast}
        </div>
      )}
    </div>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
