import { useEffect, useState } from "react";
import {
  ArrowLeft,
  ArrowRight,
  Check,
  ChevronRight,
  LampFloor,
  Lightbulb,
  MapPin,
  Plus,
  Radio,
  RefreshCw,
  Sparkles,
  Trash2,
  Wifi,
  Zap,
} from "lucide-react";
import {
  type Light,
  type Look,
  type State,
  isDefaultName,
  modelLabel,
  preview,
  suggestedRooms,
} from "./model";

type DraftProfile = {
  name: string;
  room: string;
  dirty: boolean;
};

const sparkScenes: {
  name: string;
  subtitle: string;
  gradient: string;
  glow: string;
  color: string;
  kelvin?: number;
  brightness: number;
}[] = [
  {
    name: "Sunset",
    subtitle: "Warm amber glow",
    gradient: "linear-gradient(135deg, #ff6d59 0%, #c84bb8 55%, #2b1846 100%)",
    glow: "#ff8c52",
    color: "#ff8347",
    brightness: 82,
  },
  {
    name: "Aurora",
    subtitle: "Cool emerald shimmer",
    gradient: "linear-gradient(135deg, #2ef0be 0%, #4472ff 60%, #171a42 100%)",
    glow: "#3be3c0",
    color: "#36dfa8",
    brightness: 76,
  },
  {
    name: "Warm White",
    subtitle: "Cozy evening light",
    gradient: "linear-gradient(135deg, #ffe2b3 0%, #ffa959 60%, #3a271a 100%)",
    glow: "#ffcf86",
    color: "#ffd199",
    kelvin: 2700,
    brightness: 85,
  },
  {
    name: "Deep Ocean",
    subtitle: "Calm midnight blue",
    gradient: "linear-gradient(135deg, #20c4ff 0%, #2b47d6 60%, #0d163b 100%)",
    glow: "#35b4ff",
    color: "#2b86ff",
    brightness: 72,
  },
];

// Stable radial node positions around the discovery radar
const radarPositions: [number, number][] = [
  [27, 31],
  [73, 35],
  [68, 72],
  [30, 70],
  [50, 20],
  [81, 54],
  [19, 53],
  [51, 81],
];

function DeviceIcon({ model }: { model: string }) {
  if (model === "H6008" || model === "H6009") return <Lightbulb />;
  if (model === "WLED") return <Zap />;
  return <LampFloor />;
}

export function Onboarding({
  data,
  connected,
  scan,
  identify,
  addWLED,
  removeWLED,
  save,
  applyLook,
  finish,
}: {
  data: State;
  connected: boolean;
  scan: () => void;
  identify: (id: string) => Promise<boolean>;
  addWLED: (ip: string, name?: string) => Promise<string>;
  removeWLED: (id: string) => Promise<boolean>;
  save: (item: object) => Promise<boolean>;
  applyLook: (ids: string[], look: Look) => Promise<boolean>;
  finish: () => Promise<void>;
}) {
  const { lights } = data;
  const [step, setStep] = useState<1 | 2 | 3>(1);
  const [drafts, setDrafts] = useState<Record<string, DraftProfile>>({});
  const [customRoomFor, setCustomRoomFor] = useState<string | null>(null);
  const [customRoomVal, setCustomRoomVal] = useState("");
  const [showWled, setShowWled] = useState(false);
  const [wledIp, setWledIp] = useState("");
  const [wledName, setWledName] = useState("");
  const [wledBusy, setWledBusy] = useState(false);
  const [wledErr, setWledErr] = useState("");
  const [saving, setSaving] = useState(false);
  const [activeSpark, setActiveSpark] = useState<number>(0);
  const [sparkApplied, setSparkApplied] = useState(false);
  const [locBusy, setLocBusy] = useState(false);
  const [locErr, setLocErr] = useState("");
  const [locSaved, setLocSaved] = useState(!!data.sun);

  useEffect(() => {
    setDrafts((prev) => {
      const next = { ...prev };
      let changed = false;
      for (const l of lights) {
        if (!next[l.id]) {
          next[l.id] = {
            name: l.name,
            room: l.room || "",
            dirty: false,
          };
          changed = true;
        }
      }
      return changed ? next : prev;
    });
  }, [lights]);

  const knownRooms = [
    ...new Set([
      ...suggestedRooms,
      ...lights.map((l) => l.room).filter(Boolean),
      ...Object.values(drafts)
        .map((d) => d.room)
        .filter(Boolean),
    ]),
  ];

  const updateDraft = (id: string, patch: Partial<DraftProfile>) => {
    setDrafts((prev) => ({
      ...prev,
      [id]: {
        ...(prev[id] ?? { name: "", room: "", dirty: true }),
        ...patch,
        dirty: true,
      },
    }));
  };

  async function handleAddWled(e: React.FormEvent) {
    e.preventDefault();
    if (!wledIp.trim()) return;
    setWledBusy(true);
    setWledErr("");
    const err = await addWLED(wledIp.trim(), wledName.trim() || undefined);
    setWledBusy(false);
    if (err) {
      setWledErr(err);
    } else {
      setWledIp("");
      setWledName("");
      setShowWled(false);
    }
  }

  async function saveProfilesAndContinue() {
    setSaving(true);
    try {
      for (const l of lights) {
        const d = drafts[l.id];
        if (!d) continue;
        const nextName = d.name.trim() || l.name;
        const nextRoom = d.room.trim();
        if (nextName !== l.name || nextRoom !== (l.room || "")) {
          await save({
            id: "device-" + l.id,
            kind: "device",
            name: nextName,
            room: nextRoom,
            ...(l.order ? { order: l.order } : {}),
          });
        }
      }
      setStep(3);
    } finally {
      setSaving(false);
    }
  }

  async function runSpark(idx: number) {
    setActiveSpark(idx);
    const sc = sparkScenes[idx];
    const online = lights.filter((l) => l.online);
    if (!online.length) return;
    const goveeIds = online
      .filter((l) => l.model !== "WLED")
      .map((l) => l.id);
    const wledIds = online.filter((l) => l.model === "WLED").map((l) => l.id);
    let ok = true;
    if (sc.kelvin && goveeIds.length) {
      ok =
        (await applyLook(goveeIds, {
          mode: "white",
          kelvin: sc.kelvin,
          brightness: sc.brightness,
          transition: 0.6,
        })) && ok;
      if (wledIds.length) {
        ok =
          (await applyLook(wledIds, {
            mode: "color",
            color: sc.color,
            brightness: sc.brightness,
            transition: 0.6,
          })) && ok;
      }
    } else {
      ok = await applyLook(
        online.map((l) => l.id),
        {
          mode: "color",
          color: sc.color,
          brightness: sc.brightness,
          transition: 0.6,
        },
      );
    }
    if (ok) setSparkApplied(true);
  }

  function detectLocation() {
    setLocErr("");
    if (!navigator.geolocation || !window.isSecureContext) {
      setLocErr("Device location needs HTTPS or localhost.");
      return;
    }
    setLocBusy(true);
    navigator.geolocation.getCurrentPosition(
      async (p) => {
        const lat = Math.round(p.coords.latitude * 100) / 100;
        const lon = Math.round(p.coords.longitude * 100) / 100;
        const ok = await save({
          id: "location",
          kind: "location",
          name: "Location",
          latitude: lat,
          longitude: lon,
        });
        setLocBusy(false);
        if (ok) setLocSaved(true);
      },
      () => {
        setLocBusy(false);
        setLocErr("Location unavailable — you can set it anytime in Settings.");
      },
    );
  }

  const roomCount = new Set(
    lights.map((l) => (drafts[l.id]?.room ?? l.room).trim()).filter(Boolean),
  ).size;
  const spark = sparkScenes[activeSpark];

  return (
    <div className="onboarding">
      <div className="onboard-top">
        <div className="onboard-brand">
          <img width="32" height="32" src="/logo.svg" alt="" />
          <span>DLight</span>
          <span className="onboard-pill">Setup</span>
        </div>

        <nav className="stepper" aria-label="Setup steps">
          {(
            [
              [1, "Discover"],
              [2, "Name & Rooms"],
              [3, "First Spark"],
            ] as const
          ).map(([n, label], i) => {
            const active = step === n;
            const done = step > n;
            const canClick = n === 1 || (lights.length > 0 && n <= step);
            return (
              <div className="step-item" key={n}>
                {i > 0 && <ChevronRight size={14} className="step-sep" />}
                <button
                  type="button"
                  disabled={!canClick}
                  className={
                    "step-btn " +
                    (active ? "active" : done ? "done" : "")
                  }
                  onClick={() => canClick && setStep(n)}
                >
                  {done ? <Check size={13} /> : <span>{n}.</span>} {label}
                </button>
              </div>
            );
          })}
        </nav>

        <button type="button" className="onboard-skip" onClick={finish}>
          Skip setup
        </button>
      </div>

      <div className="onboard-body">
        {step === 1 && (
          <div className="onboard-grid">
            <section className="panel onboard-radar-card">
              <div className="line flex-wrap">
                <div>
                  <h2>Discovering devices</h2>
                  <p>
                    {connected
                      ? "Multicast scan active on your local network"
                      : "Connecting to DLight server…"}
                  </p>
                </div>
                <span className="radar-status ml-auto">
                  <i className={connected ? "dot" : "dot down"} />
                  {lights.length === 0
                    ? "Listening on LAN"
                    : `${lights.length} light${lights.length === 1 ? "" : "s"} found`}
                </span>
              </div>

              <div className="radar-wrap" aria-hidden={lights.length === 0}>
                <div className="radar">
                  <div className="radar-ring r1" />
                  <div className="radar-ring r2" />
                  <div className="radar-ring r3" />
                  <div className="radar-pulse" />
                  <div className="radar-pulse delay" />
                  <div className="radar-sweep" />
                  <div className="radar-core">
                    <Radio size={18} />
                  </div>
                  {lights.map((l, idx) => {
                    const [x, y] = radarPositions[idx % radarPositions.length];
                    const col = l.on && l.online ? preview(l)[0] : "#b499ff";
                    return (
                      <button
                        key={l.id}
                        type="button"
                        className={
                          "radar-node " + (l.identifying ? "blinking" : "")
                        }
                        style={
                          {
                            left: x + "%",
                            top: y + "%",
                            "--glow": col,
                          } as React.CSSProperties
                        }
                        title={"Blink " + l.name}
                        onClick={() => void identify(l.id)}
                      >
                        <i className="node-halo" />
                        <i className="node-dot" />
                        <span>{l.model}</span>
                      </button>
                    );
                  })}
                </div>
              </div>

              <div className="onboard-list-head">
                <h3>
                  Discovered devices{" "}
                  {lights.length > 0 && <span>({lights.length})</span>}
                </h3>
                <button type="button" className="link" onClick={scan}>
                  <RefreshCw size={14} /> Rescan
                </button>
              </div>

              {lights.length === 0 ? (
                <div className="onboard-empty-hint">
                  <Wifi size={18} />
                  <span>
                    Waiting for lights on UDP 4002… Enable{" "}
                    <strong>LAN Control</strong> in Govee Home and your lights
                    will appear here automatically.
                  </span>
                </div>
              ) : (
                <div className="onboard-found-list">
                  {lights.map((l) => {
                    const col = l.on && l.online ? preview(l)[0] : "#6f6e7c";
                    return (
                      <div
                        key={l.id}
                        className={
                          "found-row " + (l.identifying ? "blinking" : "")
                        }
                      >
                        <span
                          className="found-dot"
                          style={{ background: col, color: col }}
                        />
                        <div className="found-meta">
                          <strong>
                            {isDefaultName(l) ? modelLabel(l.model) : l.name}
                          </strong>
                          <span>
                            {l.model}
                            {isDefaultName(l) ? " · " + l.name.slice(l.model.length + 3) : ""}
                            {!l.online ? " · Offline" : ""}
                          </span>
                        </div>
                        <button
                          type="button"
                          className="soft found-blink"
                          disabled={!l.online}
                          onClick={() => void identify(l.id)}
                        >
                          <Sparkles size={13} />
                          {l.identifying ? "Blinking…" : "Blink"}
                        </button>
                      </div>
                    );
                  })}
                </div>
              )}
            </section>

            <section className="panel onboard-guide-card">
              <div className="stack">
                <div>
                  <h2>Enable LAN Control in Govee Home</h2>
                  <p>
                    DLight talks directly to your lights over local Wi-Fi with
                    zero cloud lag — no Govee account or API key required.
                  </p>
                </div>

                <div className="lan-preview" aria-hidden="true">
                  <div>
                    <small>Govee Home → Device Settings</small>
                    <strong>LAN Control</strong>
                  </div>
                  <div className="lan-toggle">
                    <i />
                  </div>
                </div>

                <ol className="guide-steps">
                  <li>
                    <i>1</i>
                    <div>
                      <strong>Open the Govee Home app</strong>
                      <p>Select a light and tap the gear icon in the corner.</p>
                    </div>
                  </li>
                  <li>
                    <i>2</i>
                    <div>
                      <strong>Switch on LAN Control</strong>
                      <p>
                        Lights answer DLight automatically within a few seconds.
                      </p>
                    </div>
                  </li>
                  <li>
                    <i>3</i>
                    <div>
                      <strong>Keep devices on the same network</strong>
                      <p>
                        Close other local controllers using UDP port 4002 if no
                        lights respond.
                      </p>
                    </div>
                  </li>
                </ol>

                {!data.demo && (
                  <div className="wled-box">
                    <button
                      type="button"
                      className="link"
                      onClick={() => {
                        setShowWled((v) => !v);
                        setWledErr("");
                      }}
                    >
                      <Plus size={15} /> Add WLED controller by IP
                    </button>
                    {showWled && (
                      <form className="wled-form" onSubmit={handleAddWled}>
                        <div className="line">
                          <input
                            required
                            placeholder="192.168.1.80"
                            aria-label="WLED IPv4 address"
                            value={wledIp}
                            onChange={(e) => setWledIp(e.target.value)}
                          />
                          <input
                            placeholder="Optional name"
                            aria-label="Optional WLED name"
                            value={wledName}
                            onChange={(e) => setWledName(e.target.value)}
                          />
                        </div>
                        {wledErr && <p role="alert">{wledErr}</p>}
                        <button
                          className="soft"
                          type="submit"
                          disabled={wledBusy}
                        >
                          {wledBusy ? "Connecting…" : "Connect WLED"}
                        </button>
                      </form>
                    )}
                  </div>
                )}
              </div>

              <div className="guide-cta">
                <button
                  type="button"
                  className="primary"
                  disabled={lights.length === 0}
                  onClick={() => setStep(2)}
                >
                  {lights.length > 0 ? (
                    <>
                      Continue with {lights.length} light
                      {lights.length === 1 ? "" : "s"} <ArrowRight size={16} />
                    </>
                  ) : (
                    "Waiting for first light…"
                  )}
                </button>
              </div>
            </section>
          </div>
        )}

        {step === 2 && (
          <div className="stack">
            <div className="onboard-head">
              <div>
                <h1>Name &amp; organize your lights</h1>
                <p>
                  Tap <strong>Blink to identify</strong> to flash a physical
                  lamp so you know which one is which. Rooms automatically
                  create groups in your sidebar.
                </p>
              </div>
            </div>

            <div className="device-setup-grid">
              {lights.map((l) => {
                const d = drafts[l.id] ?? {
                  name: l.name,
                  room: l.room || "",
                  dirty: false,
                };
                const col = l.on && l.online ? preview(l)[0] : "#b499ff";
                const addingCustom = customRoomFor === l.id;
                return (
                  <article
                    key={l.id}
                    className={
                      "panel setup-card " + (l.identifying ? "blinking" : "")
                    }
                    style={{ "--glow": col } as React.CSSProperties}
                  >
                    <div className="setup-card-top">
                      <div className="setup-icon">
                        <DeviceIcon model={l.model} />
                      </div>
                      <div className="setup-meta">
                        <h3>{modelLabel(l.model)}</h3>
                        <span>
                          {l.model}
                          {l.model !== "WLED" &&
                            " · " + l.id.slice(Math.max(0, l.id.length - 5))}
                        </span>
                      </div>
                      <button
                        type="button"
                        className="soft identify-btn"
                        disabled={!l.online}
                        onClick={() => void identify(l.id)}
                      >
                        <Sparkles size={14} />
                        {l.identifying ? "Blinking…" : "Blink to identify"}
                      </button>
                      {l.model === "WLED" && (
                        <button
                          type="button"
                          className="square"
                          title="Remove WLED device"
                          onClick={() => void removeWLED(l.id)}
                        >
                          <Trash2 size={15} />
                        </button>
                      )}
                    </div>

                    <label>
                      Light name
                      <input
                        maxLength={50}
                        placeholder={modelLabel(l.model)}
                        value={d.name}
                        onChange={(e) =>
                          updateDraft(l.id, { name: e.target.value })
                        }
                      />
                    </label>

                    <div className="room-field">
                      <span className="field-label">Room</span>
                      <div className="room-chips">
                        {knownRooms.map((r) => (
                          <button
                            key={r}
                            type="button"
                            className={d.room === r ? "active" : ""}
                            onClick={() =>
                              updateDraft(l.id, {
                                room: d.room === r ? "" : r,
                              })
                            }
                          >
                            {r}
                          </button>
                        ))}
                        {!addingCustom ? (
                          <button
                            type="button"
                            className="chip-add"
                            onClick={() => {
                              setCustomRoomFor(l.id);
                              setCustomRoomVal("");
                            }}
                          >
                            + Custom
                          </button>
                        ) : (
                          <form
                            className="chip-custom-form"
                            onSubmit={(e) => {
                              e.preventDefault();
                              if (customRoomVal.trim()) {
                                updateDraft(l.id, {
                                  room: customRoomVal.trim(),
                                });
                              }
                              setCustomRoomFor(null);
                            }}
                          >
                            <input
                              autoFocus
                              maxLength={40}
                              placeholder="Room name"
                              value={customRoomVal}
                              onChange={(e) => setCustomRoomVal(e.target.value)}
                              onBlur={() => setCustomRoomFor(null)}
                            />
                          </form>
                        )}
                      </div>
                    </div>
                  </article>
                );
              })}
            </div>

            <div className="onboard-footer">
              <button
                type="button"
                className="soft"
                onClick={() => setStep(1)}
              >
                <ArrowLeft size={16} /> Back to discovery
              </button>
              <button
                type="button"
                className="primary"
                disabled={saving}
                onClick={() => void saveProfilesAndContinue()}
              >
                {saving ? (
                  "Saving…"
                ) : (
                  <>
                    Save &amp; test lights <ArrowRight size={16} />
                  </>
                )}
              </button>
            </div>
          </div>
        )}

        {step === 3 && (
          <div className="stack">
            <section
              className="panel spark-hero"
              style={{ "--glow": spark.glow } as React.CSSProperties}
            >
              <div className="spark-copy">
                <span className="ready-pill">
                  <Check size={14} /> {lights.length} light
                  {lights.length === 1 ? "" : "s"} ready
                  {roomCount > 0 &&
                    ` across ${roomCount} room${roomCount === 1 ? "" : "s"}`}
                </span>
                <h1>Try your first scene</h1>
                <p>
                  Tap any palette below to illuminate all your lights together
                  and confirm everything responds smoothly.
                </p>
              </div>
              <div className="spark-lamps">
                {lights.slice(0, 6).map((l) => {
                  const col = sparkApplied
                    ? spark.glow
                    : l.on && l.online
                      ? preview(l)[0]
                      : "#787689";
                  return (
                    <div className="spark-lamp" key={l.id}>
                      <div
                        className="spark-shade"
                        style={{
                          background: sparkApplied
                            ? spark.gradient
                            : `radial-gradient(circle at 40% 30%, #ffffff99, ${col})`,
                          boxShadow: `0 0 28px ${col}66`,
                        }}
                      />
                      <span title={l.name}>{l.name}</span>
                    </div>
                  );
                })}
              </div>
            </section>

            <div className="spark-grid">
              {sparkScenes.map((s, idx) => (
                <button
                  key={s.name}
                  type="button"
                  className={
                    "spark-card " +
                    (sparkApplied && activeSpark === idx ? "selected" : "")
                  }
                  style={{ background: s.gradient }}
                  onClick={() => void runSpark(idx)}
                >
                  <strong>{s.name}</strong>
                  <span>{s.subtitle}</span>
                </button>
              ))}
            </div>

            <div className="panel spark-location">
              <div>
                <h3>Sunrise &amp; sunset schedules (optional)</h3>
                <p>
                  {locSaved
                    ? "Location saved on this server for automatic sun schedules."
                    : "Save your approximate location locally if you'd like lights to follow sunrise or sunset."}
                </p>
                {locErr && <p role="alert">{locErr}</p>}
              </div>
              {!locSaved ? (
                <button
                  type="button"
                  className="soft"
                  disabled={locBusy}
                  onClick={detectLocation}
                >
                  <MapPin size={15} />
                  {locBusy ? "Locating…" : "Use this device"}
                </button>
              ) : (
                <span className="ready-pill">
                  <Check size={14} /> Saved
                </span>
              )}
            </div>

            <div className="onboard-footer">
              <button
                type="button"
                className="soft"
                onClick={() => setStep(2)}
              >
                <ArrowLeft size={16} /> Back
              </button>
              <button
                type="button"
                className="primary"
                onClick={() => void finish()}
              >
                Open DLight Controller <ArrowRight size={16} />
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
