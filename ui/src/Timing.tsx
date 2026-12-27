import { useState } from "react";
import type { Entry, State } from "./model";

export type Timing = Pick<
  Entry,
  "time" | "days" | "event" | "offset" | "at" | "in"
>;
const kinds = [
  ["time", "Every week at a time"],
  ["sunrise", "Every week around sunrise"],
  ["sunset", "Every week around sunset"],
  ["in", "Once, after a countdown"],
  ["at", "Once, at a date and time"],
] as const;
const names = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const pad = (n: number) => String(n).padStart(2, "0");
function local(seconds: number) {
  const d = new Date(seconds * 1000);
  return (
    [d.getFullYear(), pad(d.getMonth() + 1), pad(d.getDate())].join("-") +
    "T" +
    pad(d.getHours()) +
    ":" +
    pad(d.getMinutes())
  );
}

export function describe(e: Entry, sun?: State["sun"]) {
  if (e.at)
    return new Date(e.at * 1000).toLocaleString([], {
      weekday: "short",
      month: "short",
      day: "numeric",
      hour: "numeric",
      minute: "2-digit",
    });
  if (!e.event) return e.time || "";
  const n = e.offset || 0,
    word = e.event === "sunrise" ? "Sunrise" : "Sunset";
  return (
    (n
      ? Math.abs(n) +
        " min " +
        (n < 0 ? "before " : "after ") +
        word.toLowerCase()
      : word) + (sun?.[e.event] ? " (" + sun[e.event] + " today)" : "")
  );
}
export const repeats = (e: Entry) =>
  e.at ? "Once" : (e.days || []).map((d) => names[d]).join(" ");

/** Edits when a schedule runs. The value is undefined while incomplete. */
export function TimingFields({
  prev,
  sun,
  change,
}: {
  prev?: Entry;
  sun: State["sun"];
  change: (t: Timing | undefined) => void;
}) {
  const [kind, setKind] = useState<string>(
      prev?.at ? "at" : prev?.event || "time",
    ),
    [v, set] = useState({
      time: prev?.time || "18:00",
      days: prev?.days || [1, 2, 3, 4, 5, 6, 0],
      offset: prev?.offset || 0,
      minutes: 30,
      at: local(prev?.at || Date.now() / 1000 + 3600),
    });
  function update(next: typeof v, k = kind) {
    set(next);
    setKind(k);
    const at = Math.floor(new Date(next.at).getTime() / 1000);
    if (k === "in")
      change(
        next.minutes >= 1 && next.minutes <= 1440
          ? { in: Math.round(next.minutes) }
          : undefined,
      );
    else if (k === "at") change(at > Date.now() / 1000 ? { at } : undefined);
    else if (!next.days.length) change(undefined);
    else if (k === "time") change({ time: next.time, days: next.days });
    else
      change(
        sun
          ? {
              event: k as "sunrise" | "sunset",
              offset: next.offset,
              days: next.days,
            }
          : undefined,
      );
  }
  const solar = kind === "sunrise" || kind === "sunset",
    weekly = solar || kind === "time";
  return (
    <>
      <label>
        When
        <select value={kind} onChange={(e) => update(v, e.target.value)}>
          {kinds.map(([k, name]) => (
            <option value={k} key={k}>
              {name}
            </option>
          ))}
        </select>
      </label>
      {kind === "time" && (
        <label>
          Server time
          <input
            required
            type="time"
            value={v.time}
            onChange={(e) => update({ ...v, time: e.target.value })}
          />
        </label>
      )}
      {solar &&
        (sun ? (
          <label>
            Minutes from {kind} (negative is before)
            <input
              required
              type="number"
              min={-180}
              max={180}
              value={v.offset}
              onChange={(e) => update({ ...v, offset: +e.target.value })}
            />
          </label>
        ) : (
          <p role="alert">Add your location in Settings first.</p>
        ))}
      {kind === "in" && (
        <label>
          Minutes from now
          <input
            required
            type="number"
            min={1}
            max={1440}
            value={v.minutes}
            onChange={(e) => update({ ...v, minutes: +e.target.value })}
          />
        </label>
      )}
      {kind === "at" && (
        <label>
          Date and time on this device
          <input
            required
            type="datetime-local"
            value={v.at}
            onChange={(e) => update({ ...v, at: e.target.value })}
          />
        </label>
      )}
      {weekly && (
        <div className="line justify-between">
          {["Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"].map((n, i) => {
            const d = (i + 1) % 7,
              on = v.days.includes(d);
            return (
              <button
                key={d}
                type="button"
                aria-pressed={on}
                className={on ? "primary day" : "soft day"}
                onClick={() =>
                  update({
                    ...v,
                    days: on ? v.days.filter((j) => j !== d) : [...v.days, d],
                  })
                }
              >
                {n}
              </button>
            );
          })}
        </div>
      )}
    </>
  );
}
