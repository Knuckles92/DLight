export type Layer = {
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
};
export type Light = Look & {
  id: string;
  name: string;
  on: boolean;
  online: boolean;
  room: string;
  model: string;
  error?: string;
  order?: number[];
  frame?: string[];
};
export type Entry = Look & {
  id: string;
  name: string;
  kind: string;
  ids?: string[];
  time?: string;
  days?: number[];
  enabled?: boolean;
};
export type State = {
  lights: Light[];
  items: Entry[];
  demo: boolean;
  timezone: string;
  mqtt: boolean;
};
export type Scene = { name: string; look: Look; art: number; id?: string };
export const lookOf = ({
  mode,
  color,
  kelvin,
  brightness,
  zones,
  layers,
}: Look): Look => ({ mode, color, kelvin, brightness, zones, layers });
export const layer = (
  mode = "flow",
  colors = ["#5530ff", "#d230ff", "#ff7553"],
  seconds = 12,
  opacity = 100,
): Layer => ({ mode, colors, seconds, opacity });
const effect = (...layers: Layer[]): Look => ({ mode: "animation", layers });
export const scenes: Scene[] = [
  {
    name: "Sunset",
    art: 0,
    look: effect(
      layer("gradient", ["#7223f7", "#ef4187", "#ff8527"]),
      layer("pulse", ["#ff3588", "#ff8123"], 12, 18),
    ),
  },
  {
    name: "Aurora",
    art: 1,
    look: effect(layer("flow", ["#1557ff", "#00ffd0", "#7339ee"], 10)),
  },
  {
    name: "Deep ocean",
    art: 2,
    look: effect(layer("flow", ["#0619af", "#0393ff", "#54eeee"], 15)),
  },
  {
    name: "Firelight",
    art: 3,
    look: effect(layer("fire", ["#620800", "#ff4605", "#ffad22"], 5)),
  },
  {
    name: "Lavender",
    art: 4,
    look: effect(layer("pulse", ["#7639ff", "#de84ff"], 9)),
  },
  {
    name: "Forest",
    art: 5,
    look: effect(layer("gradient", ["#96e76f", "#15ad75", "#056c66"])),
  },
  {
    name: "Candle",
    art: 3,
    look: {
      ...effect(layer("fire", ["#652000", "#ff6f00", "#ffcb65"], 12)),
      brightness: 40,
    },
  },
  { name: "Rainbow", art: 6, look: { mode: "rainbow" } },
  {
    name: "Reading",
    art: 7,
    look: { mode: "white", kelvin: 4000, brightness: 95 },
  },
  {
    name: "Cozy",
    art: 0,
    look: { mode: "white", kelvin: 2400, brightness: 45 },
  },
  {
    name: "Daylight",
    art: 2,
    look: { mode: "white", kelvin: 6500, brightness: 100 },
  },
  { name: "Violet", art: 4, look: { mode: "color", color: "#954dff" } },
];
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
  return l.zones ?? l.layers?.[0].colors ?? [l.color || "#a576ff"];
}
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
