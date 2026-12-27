import { useEffect, useState } from "react";
import { FadeSelect } from "./Fade";
import { Sequence, FramePreview, sequenceLayer, Mask } from "./Sequence";
import {
  Check,
  Plus,
  Trash2,
  Sun,
  Paintbrush,
  Copy,
  Grid2x2,
  MoveUp,
  MoveDown,
} from "lucide-react";
import {
  type Light,
  type Look,
  type Layer,
  layer,
  hsv,
  fromHSV,
  swatches,
  preview,
} from "./model";
export type Send = (look: Look) => Promise<boolean>;
export function Range({
  value,
  min,
  max,
  step = 1,
  change,
  label,
  cls = "",
}: {
  value: number;
  min: number;
  max: number;
  step?: number;
  change: (n: number) => void;
  label: string;
  cls?: string;
}) {
  return (
    <input
      type="range"
      className={cls}
      aria-label={label}
      min={min}
      max={max}
      step={step}
      value={value}
      style={
        {
          "--p": ((value - min) / (max - min)) * 100 + "%",
        } as React.CSSProperties
      }
      onChange={(e) => change(+e.target.value)}
    />
  );
}
export function Brightness({
  value,
  send,
}: {
  value: number;
  send: (v: number) => void;
}) {
  return (
    <div className="brightness">
      <div className="line">
        <Sun size={19} /> Brightness <b className="ml-auto">{value}%</b>
      </div>
      <Range label="Brightness" min={1} max={100} value={value} change={send} />
    </div>
  );
}
export function Picker({
  color,
  onChange,
}: {
  color: string;
  onChange: (v: string) => void;
}) {
  const [v, set] = useState(hsv(color)),
    [str, input] = useState(color);
  const [h, s, b] = v;
  useEffect(() => {
    if (fromHSV(v) !== color.toLowerCase()) {
      set(hsv(color));
      input(color);
    }
  }, [color]);
  function change(next: number[]) {
    set(next);
    input(fromHSV(next));
    onChange(fromHSV(next));
  }
  function point(e: React.PointerEvent<HTMLDivElement>) {
    const r = e.currentTarget.getBoundingClientRect(),
      clamp = (n: number) => Math.min(1, Math.max(0, n));
    change([
      h,
      clamp((e.clientX - r.x) / r.width),
      clamp(1 - (e.clientY - r.y) / r.height),
    ]);
  }
  return (
    <>
      <div
        className="sv"
        style={{ backgroundColor: "hsl(" + h + " 100% 50%)" }}
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId);
          point(e);
        }}
        onPointerMove={(e) => {
          if (e.currentTarget.hasPointerCapture(e.pointerId)) point(e);
        }}
      >
        <i
          style={{
            left: s * 100 + "%",
            top: (1 - b) * 100 + "%",
            background: color,
          }}
        />
      </div>
      <Range
        label="Hue"
        cls="hue"
        value={Math.round(h)}
        min={0}
        max={360}
        change={(x) => change([x, s, b])}
      />
      <div className="swatches">
        {swatches.map((c) => (
          <button
            key={c}
            title={c}
            style={{ background: c }}
            onClick={() => {
              set(hsv(c));
              input(c);
              onChange(c);
            }}
          >
            {c === color.toLowerCase() && <Check size={16} />}
          </button>
        ))}
      </div>
      <div className="hex">
        <i style={{ background: color }} />
        <input
          aria-label="Hex color"
          value={str.toUpperCase()}
          maxLength={7}
          spellCheck={false}
          onChange={(e) => {
            input(e.target.value);
            if (/^#[0-9a-f]{6}$/i.test(e.target.value))
              onChange(e.target.value);
          }}
          onBlur={() => input(color)}
        />
        <span>HEX</span>
        <button
          title="Copy hex"
          onClick={async (e) => {
            const b = e.currentTarget;
            try {
              await navigator.clipboard.writeText(color);
              b.dataset.ok = "yes";
              setTimeout(() => delete b.dataset.ok, 1500);
            } catch {
              b.parentNode?.querySelector("input")?.select();
            }
          }}
        >
          <Copy size={15} />
          <Check size={15} />
        </button>
      </div>
    </>
  );
}
export function Controls({
  light,
  change,
  send,
  save,
  select,
  advanced,
  fade,
  setFade,
}: {
  light: Light;
  change: (l: Look) => void;
  send: Send;
  save: () => void;
  select: (l: Look | null) => void;
  advanced: boolean;
  fade: number;
  setFade: (n: number) => void;
}) {
  const [tab, setTab] = useState(
    light.mode === "white"
      ? "White"
      : light.mode === "zones"
        ? "Zones"
        : "Color",
  );
  const [brush, paint] = useState("#ff9448");
  const [zones, setZones] = useState(
    light.zones || Array(12).fill(light.color || "#a274ff"),
  );
  useEffect(() => {
    if (light.zones && light.mode === "zones") setZones(light.zones);
  }, [JSON.stringify(light.zones)]);
  const color = light.color || "#b496ff",
    k = light.kelvin || 3500;
  const govee = light.model !== "WLED";
  function edit(next: string[]) {
    setZones(next);
    select({ mode: "zones", zones: next });
  }
  return (
    <div className="panel controls">
      <div className="line justify-between">
        <h2>Light control</h2>
        <button className="link" onClick={save}>
          <Plus /> Save scene
        </button>
      </div>
      <div className="tabs">
        {[
          "Color",
          ...(govee ? ["White"] : []),
          ...(advanced ? ["Zones"] : []),
        ].map((t) => (
          <button
            key={t}
            className={tab === t ? "active" : ""}
            onClick={() => {
              setTab(t);
              select(null);
            }}
          >
            {t}
          </button>
        ))}
      </div>
      {tab === "Color" || (!advanced && tab === "Zones") ? (
        <Picker
          color={color}
          onChange={(color) => change({ mode: "color", color })}
        />
      ) : tab === "White" ? (
        <>
          <div
            className="kelvin"
            style={{ background: preview({ mode: "white", kelvin: k })[0] }}
          >
            {k} K
          </div>
          <Range
            label="White temperature"
            min={advanced ? 1000 : 2000}
            max={advanced ? 10000 : 9000}
            step={100}
            value={k}
            cls="temperature"
            change={(kelvin) => change({ mode: "white", kelvin })}
          />
          <div className="line justify-between small">
            <span>Warm</span>
            <span>Cool</span>
          </div>
          <div className="flex gap-2">
            {[2200, 3000, 4500, 6500].map((k) => (
              <button
                className="soft flex-1"
                key={k}
                onClick={() => change({ mode: "white", kelvin: k })}
              >
                {k}K
              </button>
            ))}
          </div>
        </>
      ) : (
        <>
          <div className="line zoneBody">
            <div className="zones">
              {zones.map((c, i) => (
                <button
                  key={i}
                  style={{ background: c }}
                  onClick={() =>
                    edit(zones.map((v, j) => (j === i ? brush : v)))
                  }
                >
                  {i + 1}
                </button>
              ))}
            </div>
            <div className="stack">
              <label>
                Paint color
                <input
                  type="color"
                  value={brush}
                  onChange={(e) => paint(e.target.value)}
                />
              </label>
              <button
                className="soft"
                onClick={() => edit(Array(12).fill(brush))}
              >
                <Paintbrush /> Fill all
              </button>
              <button
                className="primary"
                onClick={() => send({ mode: "zones", zones })}
              >
                <Grid2x2 /> Apply
              </button>
            </div>
          </div>
          <div className="swatches">
            {swatches.map((c) => (
              <button
                title={c}
                style={{ background: c }}
                key={c}
                onClick={() => paint(c)}
              >
                {c === brush && <Check size={16} />}
              </button>
            ))}
          </div>
        </>
      )}
      <FadeSelect
        auto
        label="Fade changes over"
        value={fade}
        change={setFade}
      />
    </div>
  );
}
export function Mixer({
  initial,
  brightness,
  transition,
  run,
  save,
}: {
  initial?: Layer[];
  brightness?: number;
  transition?: number;
  run: Send;
  save: (v: Look) => void;
}) {
  const [layers, set] = useState(initial || [layer()]);
  const [level, setLevel] = useState(brightness);
  const look = { mode: "animation", layers, brightness: level, transition };
  const update = (i: number, p: Partial<Layer>) =>
    set(layers.map((l, j) => (i === j ? { ...l, ...p } : l)));
  const move = (i: number, j: number) => {
    const a = [...layers];
    a.splice(j, 0, ...a.splice(i, 1));
    set(a);
  };
  return (
    <div className="stack">
      <FramePreview look={look} />
      <label className="line">
        <input
          type="checkbox"
          checked={level !== undefined}
          onChange={(e) => setLevel(e.target.checked ? 50 : undefined)}
        />
        {level !== undefined
          ? "Scene brightness · " + level + "%"
          : "Set scene brightness"}
      </label>
      {level !== undefined && (
        <Range
          label="Scene brightness"
          min={1}
          max={100}
          value={level}
          change={setLevel}
        />
      )}
      {layers.map((l, i) => (
        <div className="box stack" key={i}>
          <div className="line flex-wrap">
            <b>Layer {i + 1}</b>
            <select
              value={l.mode}
              className="ml-auto"
              aria-label={"Layer " + (i + 1) + " effect"}
              onChange={(e) => {
                const mode = e.target.value;
                if (mode === "sequence" || l.mode === "sequence") {
                  const next =
                    mode === "sequence" ? sequenceLayer() : layer(mode);
                  set(
                    layers.map((v, j) =>
                      j === i
                        ? { ...next, mask: l.mask, opacity: l.opacity }
                        : v,
                    ),
                  );
                } else update(i, { mode });
              }}
            >
              {[
                "flow",
                "orbit",
                "fire",
                "pulse",
                "timeline",
                "gradient",
                "sequence",
              ].map((m) => (
                <option value={m} key={m}>
                  {m}
                </option>
              ))}
            </select>
            <button
              disabled={!i}
              title="Move up"
              onClick={() => move(i, i - 1)}
            >
              <MoveUp />
            </button>
            <button
              title="Move down"
              disabled={i === layers.length - 1}
              onClick={() => move(i, i + 1)}
            >
              <MoveDown />
            </button>
            <button
              title="Remove layer"
              disabled={layers.length === 1}
              onClick={() => set(layers.filter((_, j) => i !== j))}
            >
              <Trash2 />
            </button>
          </div>
          {l.mode === "sequence" ? (
            <Sequence value={l} change={(v) => update(i, v)} />
          ) : (
            <>
              <div
                className="palette"
                style={{
                  background:
                    "linear-gradient(90deg," + l.colors.join(",") + ")",
                }}
              />
              <div className="line flex-wrap">
                {l.colors.map((c, j) => (
                  <input
                    key={j}
                    type="color"
                    aria-label={"Keyframe " + (j + 1)}
                    value={c}
                    onChange={(e) =>
                      update(i, {
                        colors: l.colors.map((v, k) =>
                          j === k ? e.target.value : v,
                        ),
                      })
                    }
                  />
                ))}
                <button
                  className="soft"
                  disabled={l.colors.length === 12}
                  onClick={() =>
                    update(i, { colors: [...l.colors, "#ff5a42"] })
                  }
                >
                  +
                </button>
                <button
                  className="soft"
                  disabled={l.colors.length <= 2}
                  onClick={() => update(i, { colors: l.colors.slice(0, -1) })}
                >
                  −
                </button>
              </div>
              {l.mode !== "gradient" && (
                <label>
                  Cycle · {l.seconds}s
                  <Range
                    label="Cycle"
                    min={1}
                    max={120}
                    value={l.seconds}
                    change={(seconds) => update(i, { seconds })}
                  />
                </label>
              )}
            </>
          )}
          <Mask value={l.mask} change={(mask) => update(i, { mask })} />
          <label>
            Opacity · {l.opacity}%
            <Range
              label="Opacity"
              min={0}
              max={100}
              value={l.opacity}
              change={(opacity) => update(i, { opacity })}
            />
          </label>
        </div>
      ))}
      <div className="line flex-wrap">
        <button
          disabled={layers.length === 4}
          className="soft"
          onClick={() =>
            set([...layers, layer("pulse", ["#331177", "#00ffdd"], 8, 40)])
          }
        >
          + Layer
        </button>
        <button
          className="soft"
          disabled={layers.length === 4}
          onClick={() => set([...layers, sequenceLayer()])}
        >
          + Sequence
        </button>
        <button className="soft ml-auto" onClick={() => save(look)}>
          Save scene
        </button>
        <button className="primary" onClick={() => run(look)}>
          Play on lights
        </button>
      </div>
    </div>
  );
}
