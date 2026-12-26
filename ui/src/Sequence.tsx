import { useEffect, useState } from "react";
import { Pause, Play, Copy, Trash2 } from "lucide-react";
import { type Layer, type Frame, type Look } from "./model";

const slots = Array.from({ length: 12 }, (_, i) => i + 1);
export function sequenceLayer(): Layer {
  return {
    mode: "sequence",
    seconds: 0,
    colors: [],
    opacity: 100,
    repeat: 0,
    frames: ["#492cd2", "#ff5478", "#ffb944"].map((color) => ({
      colors: [color],
      seconds: 4,
      ease: "smooth",
    })),
  };
}
export function Mask({
  value,
  change,
}: {
  value?: number[];
  change: (mask?: number[]) => void;
}) {
  const selected = value?.length ? value : slots;
  return (
    <details className="layer-mask">
      <summary>
        Active zones ·{" "}
        {selected.length === 12 ? "All 12" : selected.length + " of 12"}
      </summary>
      <div className="zones">
        {slots.map((n) => (
          <button
            key={n}
            aria-pressed={selected.includes(n)}
            disabled={selected.length === 1 && selected[0] === n}
            onClick={() =>
              change(
                selected.includes(n)
                  ? selected.filter((x) => x !== n)
                  : [...selected, n],
              )
            }
          >
            {n}
          </button>
        ))}
      </div>
      <button className="link" onClick={() => change()}>
        Select all
      </button>
    </details>
  );
}

export function Sequence({
  value,
  change,
}: {
  value: Layer;
  change: (l: Partial<Layer>) => void;
}) {
  const [index, select] = useState(0);
  const frames = value.frames!;
  const i = Math.min(index, frames.length - 1);
  const frame = frames[i];
  function update(p: Partial<Frame>) {
    change({ frames: frames.map((f, j) => (i === j ? { ...f, ...p } : f)) });
  }
  return (
    <div className="stack">
      <div className="line flex-wrap">
        <b>
          Frame {i + 1} / {frames.length}
        </b>
        <button
          className="ml-auto"
          title="Duplicate frame"
          disabled={frames.length >= 128}
          onClick={() => {
            change({
              frames: [
                ...frames.slice(0, i + 1),
                frame,
                ...frames.slice(i + 1),
              ],
            });
            select(i + 1);
          }}
        >
          <Copy />
        </button>
        <button
          title="Delete frame"
          disabled={frames.length <= 2}
          onClick={() => {
            change({ frames: frames.filter((_, j) => j !== i) });
            select(Math.max(0, i - 1));
          }}
        >
          <Trash2 />
        </button>
      </div>
      <div className="frame-rail">
        {frames.map((f, j) => (
          <button
            key={j}
            aria-label={"Frame " + (j + 1)}
            aria-pressed={i === j}
            onClick={() => select(j)}
            style={{
              background:
                f.colors.length === 1
                  ? f.colors[0]
                  : "linear-gradient(" + f.colors.join(",") + ")",
            }}
          >
            {j + 1}
          </button>
        ))}
      </div>
      <div className="line flex-wrap">
        <label className="flex-1">
          Color layout
          <select
            value={frame.colors.length}
            onChange={(e) =>
              update({ colors: Array(+e.target.value).fill(frame.colors[0]) })
            }
          >
            <option value={1}>Solid</option>
            <option value={12}>12 zones</option>
          </select>
        </label>
        {frame.colors.length === 1 && (
          <input
            aria-label="Frame color"
            type="color"
            value={frame.colors[0]}
            onChange={(e) => update({ colors: [e.target.value] })}
          />
        )}
      </div>
      {frame.colors.length === 12 && (
        <div className="zones frame-paint">
          {frame.colors.map((c, j) => (
            <input
              key={j}
              type="color"
              aria-label={"Zone " + (j + 1)}
              title={"Zone " + (j + 1)}
              value={c}
              onChange={(e) =>
                update({
                  colors: frame.colors.map((v, k) =>
                    j === k ? e.target.value : v,
                  ),
                })
              }
            />
          ))}
        </div>
      )}
      <div className="frame-settings">
        <label>
          Seconds
          <input
            key={i}
            type="number"
            min={0.1}
            max={86400}
            step="any"
            defaultValue={frame.seconds}
            onChange={(e) => {
              if (e.target.value && e.target.validity.valid)
                update({ seconds: +e.target.value });
            }}
            onBlur={(e) => {
              e.target.value = String(frame.seconds);
            }}
          />
        </label>
        <label>
          To next
          <select
            value={frame.ease || "linear"}
            onChange={(e) => update({ ease: e.target.value })}
          >
            <option value="smooth">Smooth</option>
            <option value="linear">Linear</option>
            <option value="hold">Hold</option>
          </select>
        </label>
        <label>
          Plays
          <input
            type="number"
            min={0}
            max={10000}
            defaultValue={value.repeat || 0}
            onChange={(e) => {
              if (e.target.value && e.target.validity.valid)
                change({ repeat: +e.target.value });
            }}
            onBlur={(e) => {
              e.target.value = String(value.repeat || 0);
            }}
          />
        </label>
      </div>
      <p>
        {value.repeat
          ? "Holds the last frame when finished."
          : "Set plays to 0 to loop continuously."}
      </p>
    </div>
  );
}

export function FramePreview({ look }: { look: Look }) {
  const [frames, set] = useState<string[][]>([]);
  const [pos, seek] = useState(0),
    [playing, play] = useState(true);
  const [error, fail] = useState(false);
  const duration = Math.max(
    ...look.layers!.map(
      (l) => l.frames?.reduce((t, f) => t + f.seconds, 0) || l.seconds,
    ),
  );
  const count = Math.min(200, Math.max(2, Math.ceil(duration * 10)));
  const data = JSON.stringify({
    ...look,
    times: Array.from({ length: count }, (_, i) => (duration * i) / count),
  });
  useEffect(() => {
    const abort = new AbortController();
    const id = setTimeout(async () => {
      try {
        const res = await fetch("/api/preview", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: data,
          signal: abort.signal,
        });
        if (!res.ok) throw new Error();
        const result = await res.json();
        set(result.frames);
        fail(false);
        seek(0);
      } catch {
        if (!abort.signal.aborted) fail(true);
      }
    }, 150);
    return () => {
      clearTimeout(id);
      abort.abort();
    };
  }, [data]);
  useEffect(() => {
    if (!playing || !frames.length) return;
    const timer = setInterval(
      () => seek((t) => (t + 1) % frames.length),
      (duration * 1000) / frames.length,
    );
    return () => clearInterval(timer);
  }, [playing, duration, frames]);
  return (
    <div className="studio-preview">
      <div className="mini-lamp">
        {(frames[pos] || []).map((color, i) => (
          <i
            key={i}
            style={{ background: color, boxShadow: "0 0 15px " + color + "80" }}
          />
        ))}
      </div>
      <div className="flex-1 min-w-0">
        <div className="line justify-between">
          <b>Preview</b>
          <span>
            {((duration * pos) / count).toFixed(1)} / {+duration.toFixed(1)}s
          </span>
        </div>
        <div className="line">
          <button
            aria-label={playing ? "Pause preview" : "Play preview"}
            onClick={() => play(!playing)}
          >
            {playing ? <Pause /> : <Play />}
          </button>
          <input
            type="range"
            aria-label="Preview time"
            min={0}
            max={count - 1}
            value={pos}
            onChange={(e) => {
              play(false);
              seek(+e.target.value);
            }}
          />
        </div>
        <p>
          {error
            ? "Check your layers or reduce the scene size."
            : "Preview loops here. Lights stay unchanged."}
        </p>
      </div>
    </div>
  );
}
