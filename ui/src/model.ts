import presets from "./presets.json";
export type Frame = { colors: string[]; seconds: number; ease?: string };
export type Layer = {
  mask?: number[];
  frames?: Frame[];
  repeat?: number;
  mode: string;
  colors: string[];
  seconds: number;
  opacity: number;
};
export type Look = {
  mode: string;
  color?: string;
  kelvin?: number;
  brightness?: number;
  zones?: string[];
  layers?: Layer[];
  transition?: number;
};
export type Light = Look & {
  id: string;
  name: string;
  on: boolean;
  online: boolean;
  identifying?: boolean;
  room: string;
  model: string;
  error?: string;
  order?: number[];
  frame?: string[];
  fade?: { mode: string; seconds: number; remaining: number };
};
export type Entry = Look & {
  id: string;
  name: string;
  kind: string;
  ids?: string[];
  time?: string;
  days?: number[];
  event?: "sunrise" | "sunset";
  offset?: number;
  at?: number;
  in?: number;
  enabled?: boolean;
};
export type State = {
  lights: Light[];
  items: Entry[];
  demo: boolean;
  timezone: string;
  mqtt: boolean;
  undo?: number;
  onboarded?: boolean;
  sun?: {
    latitude: number;
    longitude: number;
    sunrise?: string;
    sunset?: string;
  };
};
export const suggestedRooms = [
  "Living room",
  "Office",
  "Bedroom",
  "Studio",
  "Kitchen",
  "Hallway",
];
const modelNames: Record<string, string> = {
  H1630: "Govee Lantern Floor Lamp",
  H6072: "Govee Lyra Floor Lamp",
  H6076: "Govee Floor Lamp Basic",
  H6079: "Govee Floor Lamp Pro",
  H61A0: "Govee Neon Rope Light",
  H61A1: "Govee Neon Rope Light",
  H61A2: "Govee Neon Rope Light",
  H619A: "Govee RGBIC Light Strip",
  H619C: "Govee RGBIC Light Strip",
  H618A: "Govee RGBIC Light Strip",
  H618C: "Govee RGBIC Light Strip",
  H6008: "Govee Smart RGBWW Bulb",
  H6009: "Govee Smart RGBWW Bulb",
  H6056: "Govee Flow Plus Light Bars",
  H6061: "Govee Glide Wall Light",
  H6062: "Govee Glide Wall Light",
  H6066: "Govee Glide Hexa Panels",
  WLED: "WLED Controller",
};
export function modelLabel(model: string): string {
  if (modelNames[model]) return modelNames[model];
  if (model.startsWith("H") && model.length === 5) return "Govee Smart Light";
  return model;
}
export function isDefaultName(l: Light): boolean {
  return l.name.startsWith(l.model + " · ");
}
export type Scene = {
  name: string;
  mood?: string;
  look: Look;
  art: number;
  id?: string;
  /** Library filter this scene is listed under. */
  group?: string;
};
export const lookOf = ({
  mode,
  color,
  kelvin,
  brightness,
  zones,
  layers,
  transition,
}: Look): Look => ({
  mode,
  color,
  kelvin,
  brightness,
  zones,
  layers,
  transition,
});
export const layer = (
  mode = "flow",
  colors = ["#5530ff", "#d230ff", "#ff7553"],
  seconds = 12,
  opacity = 100,
): Layer => ({ mode, colors, seconds, opacity });
// Sequence layers carry frames in place of a palette, which JSON types cannot tell.
export const scenes = presets as unknown as Scene[];
export const nativeModes = [
  "rainbow",
  "night_light",
  "white_light",
  "work",
  "reading",
];
export const nativeScenes: Scene[] = nativeModes.map((mode, i) => ({
  name: ["Rainbow", "Night light", "White light", "Work", "Reading"][i],
  art: [6, 4, 2, 5, 7][i],
  look: { mode },
}));
export const swatches = [
  "#ff464b",
  "#ff9343",
  "#ffe177",
  "#4deb92",
  "#26d9ec",
  "#417bff",
  "#9954ff",
  "#ff56c7",
];
export const hex = (values: number[]) =>
  "#" + values.map((v) => Math.round(v).toString(16).padStart(2, "0")).join("");
export const toRGB = (c: string) =>
  [1, 3, 5].map((n) => parseInt(c.slice(n, n + 2), 16));
export function hsv(c: string) {
  const [r, g, b] = toRGB(c).map((n) => n / 255),
    m = Math.max(r, g, b),
    d = m - Math.min(r, g, b);
  const h =
    d === 0
      ? 0
      : m === r
        ? (g - b) / d
        : m === g
          ? (b - r) / d + 2
          : (r - g) / d + 4;
  return [(h * 60 + 360) % 360, m ? d / m : 0, m];
}
export function fromHSV([h, s, v]: number[]) {
  return hex(
    [5, 3, 1].map((n) => {
      const k = (n + h / 60) % 6;
      return 255 * v * (1 - s * Math.max(0, Math.min(k, 4 - k, 1)));
    }),
  );
}
export function preview(l: Look) {
  if (l.mode === "rainbow") return swatches;
  if (nativeModes.includes(l.mode))
    return [l.mode === "night_light" ? "#ff9448" : "#ffeacf"];
  if (l.mode === "white") {
    const k = l.kelvin || 4000;
    return [
      k < 2000
        ? "#ff8a29"
        : k < 3500
          ? "#ffbc76"
          : k < 5000
            ? "#ffe6bd"
            : k < 6500
              ? "#fff8ee"
              : k < 8000
                ? "#d1edff"
                : "#9abeff",
    ];
  }
  return (
    l.zones ??
    l.layers?.[0]?.frames?.map((f) => f.colors[0]) ??
    l.layers?.[0]?.colors ?? [l.color || "#a576ff"]
  );
}
/** The brightest preview color, so a dark first stop still reads as a dot. */
export const accent = (l: Look) =>
  preview(l).reduce((a, b) => (hsv(b)[2] > hsv(a)[2] ? b : a));
// Key order differs between the server and presets, so sort before comparing.
const canonical = (v: unknown): string =>
  JSON.stringify(v, (_, x) =>
    x && typeof x === "object" && !Array.isArray(x)
      ? Object.fromEntries(
          Object.entries(x).sort(([a], [b]) => (a < b ? -1 : 1)),
        )
      : x,
  );
const signatures = new WeakMap<Look, string>();
/** Identifies what a look shows, ignoring its brightness and fade. */
export function signature(l: Look): string {
  let s = signatures.get(l);
  if (!s) {
    s =
      l.mode +
      ":" +
      (l.mode === "animation"
        ? canonical(l.layers)
        : l.mode === "zones"
          ? canonical(l.zones)
          : l.mode === "color"
            ? l.color?.toLowerCase()
            : l.mode === "white"
              ? l.kelvin
              : "");
    signatures.set(l, s);
  }
  return s;
}
export const sceneKey = (s: Scene) => s.id || (s.group ?? "") + "/" + s.name;
export function key() {
  return Date.now().toString(36) + Math.random().toString(36).slice(2);
}
export async function post(op: string, payload: unknown): Promise<State> {
  const r = await fetch("/api/" + op, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!r.ok) throw new Error((await r.text()).trim() || "Request failed");
  return r.json();
}
