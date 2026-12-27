import { memo, useId } from "react";
import { preview, type Look } from "./model";

const many = (n: number) => Array.from({ length: n }, (_, i) => i);
const rnd = (n: number) =>
  Math.abs(Math.sin(n * 18.299 + 91.123) * 1372.24) % 1;

export function Lamp({
  look,
  on,
  brightness,
}: {
  look: Look;
  on: boolean;
  brightness: number;
}) {
  const colors = preview(look),
    top = colors[0],
    low = colors.at(-1)!,
    intensity = on ? 0.38 + 0.0062 * brightness : 0;
  return (
    <svg
      className="lamp"
      viewBox="0 0 460 420"
      preserveAspectRatio="xMidYMid slice"
      aria-label="Lamp preview"
      role="img"
    >
      <defs>
        <radialGradient id="wall" cx=".5" cy=".4" r=".66">
          <stop stopColor="#453f4a" />
          <stop offset="1" stopColor="#111016" />
        </radialGradient>
        <radialGradient id="shine">
          <stop stopColor={top} />
          <stop offset=".46" stopColor={top} stopOpacity=".48" />
          <stop offset="1" stopColor={low} stopOpacity="0" />
        </radialGradient>
        <linearGradient id="shade" x2="0" y2="1">
          {colors.map((c, i) => (
            <stop
              key={i}
              offset={i / Math.max(1, colors.length - 1)}
              stopColor={c}
            />
          ))}
        </linearGradient>
        <linearGradient id="glass">
          <stop stopColor="#000" stopOpacity=".14" />
          <stop offset=".11" stopColor="#fff" stopOpacity=".18" />
          <stop offset=".42" stopColor="#fff" stopOpacity=".54" />
          <stop offset=".76" stopColor="#fff" stopOpacity=".27" />
          <stop offset="1" stopColor="#000" stopOpacity=".13" />
        </linearGradient>
        <linearGradient id="metal">
          <stop stopColor="#151215" />
          <stop offset=".34" stopColor="#998184" />
          <stop offset=".48" stopColor="#4c4545" />
          <stop offset=".84" stopColor="#211c24" />
          <stop offset="1" stopColor="#110e12" />
        </linearGradient>
        <linearGradient id="fade" x2="0" y2="1">
          <stop stopColor="#070609" stopOpacity="0" />
          <stop offset="1" stopColor="#0c0a10" />
        </linearGradient>
        <filter id="glow" x="-90%" y="-90%" width="280%" height="280%">
          <feGaussianBlur stdDeviation="21" />
        </filter>
        <filter id="texture">
          <feTurbulence
            type="fractalNoise"
            baseFrequency=".62"
            numOctaves="3"
            stitchTiles="stitch"
          />
        </filter>
        <path
          id="diffuser"
          d="M155 209 Q151 197 159 153 C165 114 181 98 229 98 C278 98 295 114 301 153 Q309 197 305 209 C300 227 159 227 155 209Z"
        />
      </defs>
      <path fill="url(#wall)" d="M0 0h460v420H0z" />
      <g opacity={intensity}>
        <ellipse
          fill="url(#shine)"
          cx="229"
          cy="158"
          rx="290"
          ry="260"
          opacity=".86"
        />
        <path
          d="M178 198L112 410H359L282 198Z"
          fill={low}
          opacity=".24"
          filter="url(#glow)"
        />
      </g>
      <g>
        {many(11).map((i) => (
          <g key={i} transform={"translate(" + (i * 10 - 30) + ",0)"}>
            <path d="M0 0h9v390H0z" fill="#101015" opacity=".87" />
            <path d="M6 0h2v390H6z" fill={top} opacity={intensity * 0.19} />
          </g>
        ))}
      </g>
      <path d="M363 0v420h97V0Z" fill="#090910" opacity=".2" />
      <path
        d="M372 39L475 20v166l-103 -7Z"
        fill="#121017"
        stroke="#17131b"
        strokeWidth="5"
      />
      <path d="M378 46l96-17v149l-96 -6Z" fill="#a39991" opacity=".29" />
      <path
        d="M391 158v-28a35 45 0 1 1 70 0v31Z"
        fill="#18151b"
        opacity=".74"
      />
      <circle cx="406" cy="85" r="12" fill={top} opacity={intensity * 0.44} />
      <path fill="#18151b" d="M352 300l108 -8v128H352z" />
      <path d="M352 300l108 -8v6l-108 10" fill="#575050" />
      {[0, 1, 2].map((i) => (
        <rect
          key={i}
          x={363 + i * 5}
          y={290 - i * 9}
          width="92"
          height="8"
          fill={["#4c3c37", "#85776d", "#2a2328"][i]}
        />
      ))}
      <path
        d="M399 221h24v14q0 6 8 13q12 11 2 24h-44q-10-13 2-24q8-7 8-13Z"
        fill="url(#metal)"
      />
      <g fill="#0e1016">
        {many(24).map((i) => (
          <g
            key={i}
            transform={
              "translate(36 344) rotate(" +
              (-43 + rnd(i) * 88) +
              ") scale(" +
              (0.38 + rnd(i + 30) * 0.65) +
              ")"
            }
          >
            <path
              d="M0 0Q-7-94 4-156"
              stroke="#101217"
              strokeWidth="3"
              fill="none"
            />
            <path d="M1-106Q-30-151 7-204Q24-156 1-106M-2-60Q-35-72-32-126Q-3-100-2-60M0-68Q38-89 28-140Q4-119 0-68" />
          </g>
        ))}
      </g>
      <rect x="225.5" y="211" width="9" height="209" fill="url(#metal)" />
      <rect
        x="225"
        y="218"
        width="2"
        height="175"
        fill={low}
        opacity={intensity * 0.7}
      />
      <ellipse cx="230" cy="222" rx="14" ry="4" fill="#483638" />
      <use
        href="#diffuser"
        fill="url(#shade)"
        opacity={intensity}
        filter="url(#glow)"
      />
      <use href="#diffuser" fill="#565059" />
      <use href="#diffuser" fill="url(#shade)" opacity={intensity} />
      {on && colors.length === 12 && (
        <g clipPath="url(#clipShade)" opacity={intensity}>
          <clipPath id="clipShade">
            <use href="#diffuser" />
          </clipPath>
          <g filter="url(#glow)">
            {colors.map((c, i) => (
              <rect
                key={i}
                x={[250, 195, 120][i % 3]}
                y={85 + Math.floor(i / 3) * 38}
                width={78}
                height={40}
                fill={c}
              />
            ))}
          </g>
        </g>
      )}
      <use href="#diffuser" fill="url(#glass)" opacity={on ? 0.98 : 0.34} />
      <path
        d="M156 210C168 223 291 225 304 210C296 227 165 228 156 210"
        fill="#fff"
        opacity=".36"
      />
      <rect width="460" height="420" opacity=".065" filter="url(#texture)" />
      <rect width="460" height="140" y="280" fill="url(#fade)" />
    </svg>
  );
}
const palettes = [
  ["#592898", "#fa6082", "#ffb052", "#532053", "#271938"],
  ["#071f42", "#08647a", "#55f8c6", "#13425e", "#0e1c34"],
  ["#1741ac", "#0077d8", "#60dce1", "#1449a3", "#072061"],
  ["#471128", "#ad2c23", "#ff982c", "#8e2417", "#2f111b"],
  ["#483398", "#a45fdb", "#f7abec", "#572a8b", "#2a1957"],
  ["#12454a", "#449976", "#ffd581", "#196052", "#0b2c2a"],
  ["#653acc", "#fd5692", "#fdc158", "#512760", "#271537"],
  ["#776456", "#dc9758", "#fedb89", "#704546", "#321c2c"],
  ["#10142e", "#29345f", "#4b5a8c", "#1a2242", "#0a0d1e"],
  ["#006d88", "#00c8c0", "#ff9058", "#d83858", "#3a1028"],
  ["#080c3a", "#3a1278", "#e82898", "#1c0e4c", "#080620"],
  ["#3898c8", "#8c78d8", "#f4b0c8", "#684c88", "#2a1e44"],
  ["#7a0004", "#b80008", "#e8b430", "#8c0006", "#3d0002"],
  ["#22060a", "#781408", "#ff6810", "#4a0808", "#1a0406"], // 13 Ember hearth
  ["#8c3420", "#e87a30", "#ffe28a", "#a83820", "#481814"], // 14 Golden hour
  ["#2c0614", "#8c1018", "#ff9828", "#580c12", "#20040a"], // 15 Kyoto lantern
  ["#062658", "#0e78b8", "#a8f8ff", "#08488c", "#041840"], // 16 Glacier
  ["#241054", "#882470", "#ff9ec4", "#4a1654", "#1e0c36"], // 17 Sakura breeze
  ["#102078", "#782c78", "#f08040", "#b84028", "#481818"], // 18 Desert dusk
  ["#020a24", "#041e44", "#00ffd8", "#042c54", "#010c24"], // 19 Bioluminescence
  ["#5c1408", "#c83c0c", "#ffc024", "#8c2408", "#381006"], // 20 Autumn leaves
  ["#14040a", "#4a080c", "#ff5808", "#781004", "#240406"], // 21 Volcano
  ["#0c0626", "#2c0c48", "#ff9820", "#1c0834", "#0a041c"], // 22 Solar eclipse
  ["#060e2e", "#183478", "#b8dcff", "#0c1c4c", "#050b24"], // 23 Moonlight
  ["#120434", "#5c0878", "#ff0084", "#08245c", "#080424"], // 24 Cyberpunk
  ["#1a0448", "#981078", "#ff8c18", "#280658", "#0e042c"], // 25 Synthwave
  ["#06142a", "#0e2444", "#00d8f0", "#101c3a", "#050c1e"], // 26 Tokyo rain
  ["#001208", "#002c10", "#00ff58", "#00220c", "#000c04"], // 27 Matrix
  ["#00b8b0", "#7878e8", "#ff70b8", "#603898", "#26124c"], // 28 Vaporwave
  ["#24041c", "#680a34", "#e88c28", "#3c0620", "#180210"], // 29 Velvet lounge
  ["#ff8800", "#ff2068", "#00e0b0", "#b81058", "#340830"], // 30 Tropical punch
  ["#101440", "#282878", "#60d8ff", "#1c1448", "#0a0a24"], // 31 Prism
  ["#1c0044", "#440678", "#ff3858", "#2a0454", "#12002c"], // 32 Lava lamp
  ["#987800", "#d89008", "#fff030", "#c84808", "#541804"], // 33 Citrus burst
  ["#3890c8", "#80d4c8", "#ffd8a8", "#8c6878", "#3a2c44"], // 34 Morning mist
  ["#144838", "#308860", "#d8c890", "#5c583c", "#242820"], // 35 Zen garden
];
const noTerrain = new Set([15, 22, 24, 25, 26, 27, 29, 31, 32, 33]);
const noSun = new Set([
  1, 2, 3, 8, 9, 10, 11, 12, 13, 15, 16, 17, 19, 20, 21, 22, 24, 25, 26, 27,
  29, 30, 31, 32, 33, 35,
]);
// Lights report frames many times a second. The artwork never changes.
export const Art = memo(function Art({ n }: { n: number }) {
  const id = useId(),
    [a, b, c, d, e] = palettes[n % palettes.length],
    url = (s: string) => "url(#" + id + s + ")";
  const waves = n === 2 || n === 9 || n === 19;
  return (
    <svg
      viewBox="0 0 200 145"
      preserveAspectRatio="xMidYMid slice"
      aria-hidden="true"
    >
      <defs>
        <linearGradient id={id + "s"} x2="0" y2="1">
          <stop stopColor={a} />
          <stop offset=".48" stopColor={b} />
          <stop offset=".72" stopColor={c} />
          <stop offset="1" stopColor={d} />
        </linearGradient>
        <linearGradient id={id + "a"} x2="0" y2="1">
          <stop stopColor="#33ffd6" stopOpacity="0" />
          <stop offset="1" stopColor="#68ffbe" />
        </linearGradient>
        <filter id={id + "g"}>
          <feGaussianBlur stdDeviation="4" />
        </filter>
      </defs>
      <path fill={url("s")} d="M0 0h200v145H0z" />
      {many(54).map((i) => (
        <circle
          key={i}
          cx={rnd(i + 1) * 200}
          cy={rnd(i + 100) * 67}
          r={rnd(i) * 0.85}
          fill="white"
          opacity={n === 27 ? ".2" : ".55"}
        />
      ))}
      {n === 1 ? (
        <g filter={"url(#" + id + "g)"}>
          <path d="M0 5 Q50 108 126 32 T230 60 V-20H0Z" fill={url("a")} />
          <path d="M13 0Q61 82 130 20T223 24V0Z" fill={url("a")} />
        </g>
      ) : n === 10 ? (
        <g filter={"url(#" + id + "g)"}>
          <ellipse cx="62" cy="48" rx="68" ry="30" fill="#00e8ff" opacity=".46" />
          <ellipse cx="144" cy="68" rx="66" ry="34" fill="#ff2098" opacity=".48" />
          <ellipse cx="104" cy="36" rx="44" ry="20" fill="#7040ff" opacity=".42" />
        </g>
      ) : n === 11 ? (
        <g filter={"url(#" + id + "g)"}>
          <ellipse cx="76" cy="52" rx="56" ry="34" fill="#48ffe8" opacity=".42" />
          <ellipse cx="130" cy="64" rx="54" ry="30" fill="#ff88c8" opacity=".44" />
          <circle cx="102" cy="56" r="24" fill="#fff0d0" opacity=".62" />
        </g>
      ) : n === 12 ? (
        <g>
          <path d="M-10 92 L210 18 L210 46 L-10 120 Z" fill="#ffd438" opacity=".88" />
          <path d="M-10 78 L210 4 L210 14 L-10 88 Z" fill="#fff4c8" opacity=".65" />
          <path d="M-10 124 L210 50 L210 60 L-10 134 Z" fill="#fff4c8" opacity=".65" />
        </g>
      ) : n === 15 ? (
        <g>
          <line x1="100" y1="0" x2="100" y2="24" stroke="#20040a" strokeWidth="3" />
          <ellipse cx="100" cy="64" rx="44" ry="42" fill="#ff6810" opacity=".36" filter={"url(#" + id + "g)"} />
          <rect x="74" y="26" width="52" height="72" rx="24" fill="#ff9428" stroke="#c81818" strokeWidth="3" />
          <ellipse cx="100" cy="62" rx="22" ry="26" fill="#ffe288" opacity=".6" filter={"url(#" + id + "g)"} />
          {[42, 56, 70, 84].map((y) => (
            <path key={y} d={`M75 ${y} Q100 ${y + 5} 125 ${y}`} fill="none" stroke="#981014" strokeWidth="1.5" opacity=".7" />
          ))}
          <rect x="86" y="21" width="28" height="7" rx="2" fill="#20040a" />
          <rect x="86" y="96" width="28" height="7" rx="2" fill="#20040a" />
          <path d="M100 103v24" stroke="#d82818" strokeWidth="2.5" />
        </g>
      ) : n === 22 ? (
        <g>
          <circle cx="100" cy="62" r="42" fill="#ff9010" opacity=".4" filter={"url(#" + id + "g)"} />
          <circle cx="100" cy="62" r="30" fill="none" stroke="#ffd860" strokeWidth="5" opacity=".9" filter={"url(#" + id + "g)"} />
          <circle cx="100" cy="62" r="26" fill="#0c041c" stroke="#ffb838" strokeWidth="1.8" />
          <circle cx="122" cy="48" r="6" fill="#fff8d8" filter={"url(#" + id + "g)"} />
          <circle cx="122" cy="48" r="3" fill="#ffffff" />
        </g>
      ) : n === 24 ? (
        <g>
          <g fill="#08041c">
            <rect x="8" y="42" width="24" height="103" />
            <rect x="36" y="22" width="28" height="123" />
            <rect x="70" y="54" width="24" height="91" />
            <rect x="98" y="16" width="32" height="129" />
            <rect x="136" y="38" width="26" height="107" />
            <rect x="166" y="58" width="28" height="87" />
          </g>
          <g opacity=".85">
            <rect x="42" y="32" width="16" height="3" fill="#00f5ff" />
            <rect x="42" y="46" width="16" height="3" fill="#00f5ff" />
            <rect x="104" y="28" width="20" height="4" fill="#ff0088" />
            <rect x="104" y="44" width="14" height="3" fill="#00f5ff" />
            <rect x="104" y="62" width="20" height="3" fill="#ff0088" />
            <rect x="142" y="48" width="14" height="3" fill="#00f5ff" />
            <rect x="14" y="56" width="12" height="3" fill="#ff0088" />
            <rect x="74" y="66" width="14" height="3" fill="#00f5ff" />
          </g>
        </g>
      ) : n === 25 ? (
        <g>
          <circle cx="100" cy="56" r="34" fill="#ff9818" />
          <circle cx="100" cy="56" r="34" fill="#ff1878" opacity=".4" />
          {[54, 62, 70, 78, 84].map((y, idx) => (
            <rect key={y} x="62" y={y} width="76" height={2 + idx * 0.8} fill="#4a0864" />
          ))}
          <rect x="0" y="88" width="200" height="57" fill="#160438" />
          <g stroke="#ff20a8" strokeWidth="1" opacity=".75">
            <line x1="0" y1="88" x2="200" y2="88" stroke="#00e8ff" strokeWidth="1.5" />
            {[96, 106, 118, 132].map((y) => (
              <line key={y} x1="0" y1={y} x2="200" y2={y} />
            ))}
            {[-60, -20, 20, 60, 100, 140, 180, 220, 260].map((x) => (
              <line key={x} x1="100" y1="88" x2={x} y2="145" />
            ))}
          </g>
        </g>
      ) : n === 26 ? (
        <g>
          <g filter={"url(#" + id + "g)"} opacity=".68">
            <circle cx="42" cy="56" r="18" fill="#ff1838" />
            <circle cx="110" cy="44" r="22" fill="#00e8ff" />
            <circle cx="160" cy="64" r="16" fill="#ffb020" />
            <circle cx="76" cy="94" r="15" fill="#ff2060" />
            <circle cx="144" cy="108" r="18" fill="#00d8f0" />
          </g>
          <g stroke="#90e8ff" strokeWidth="1" opacity=".45">
            {many(24).map((i) => {
              const x = rnd(i + 5) * 210,
                y = rnd(i + 35) * 125;
              return <line key={i} x1={x} y1={y} x2={x - 8} y2={y + 22} />;
            })}
          </g>
        </g>
      ) : n === 27 ? (
        <g>
          {many(22).map((i) => {
            const x = 6 + i * 9,
              h = 26 + rnd(i + 7) * 86,
              y = rnd(i + 41) * 55;
            return (
              <g key={i}>
                <line x1={x} y1={y} x2={x} y2={y + h} stroke="#00ff48" strokeWidth="2.5" opacity={0.25 + rnd(i) * 0.6} />
                <circle cx={x} cy={y + h} r="2" fill="#c0ffd0" opacity=".9" />
              </g>
            );
          })}
        </g>
      ) : n === 29 ? (
        <g filter={"url(#" + id + "g)"}>
          <circle cx="52" cy="54" r="28" fill="#d81860" opacity=".48" />
          <circle cx="144" cy="46" r="24" fill="#ff9028" opacity=".52" />
          <circle cx="104" cy="88" r="32" fill="#ff6820" opacity=".36" />
          <circle cx="152" cy="96" r="18" fill="#ffb848" opacity=".45" />
        </g>
      ) : n === 31 ? (
        <g>
          <line x1="0" y1="78" x2="78" y2="68" stroke="#ffffff" strokeWidth="4" opacity=".85" />
          {["#ff2048", "#ff9800", "#ffe020", "#20e868", "#00d0ff", "#7838ff"].map((col, idx) => (
            <polygon
              key={col}
              points={`112,${58 + idx * 4} 200,${24 + idx * 18} 200,${42 + idx * 18} 112,${64 + idx * 4}`}
              fill={col}
              opacity=".82"
            />
          ))}
          <polygon points="96,26 62,102 130,102" fill="#ffffff22" stroke="#d8f4ff" strokeWidth="2.2" />
        </g>
      ) : n === 32 ? (
        <g filter={"url(#" + id + "g)"}>
          <ellipse cx="64" cy="98" rx="34" ry="26" fill="#ff4810" opacity=".82" />
          <ellipse cx="128" cy="54" rx="28" ry="34" fill="#ff1868" opacity=".78" />
          <ellipse cx="82" cy="40" rx="20" ry="16" fill="#ff8810" opacity=".84" />
          <ellipse cx="146" cy="108" rx="24" ry="20" fill="#ff2878" opacity=".72" />
        </g>
      ) : n === 33 ? (
        <g>
          <g filter={"url(#" + id + "g)"} opacity=".55">
            <circle cx="62" cy="48" r="36" fill="#fff030" />
            <circle cx="142" cy="64" r="32" fill="#70ff20" />
            <circle cx="104" cy="104" r="36" fill="#ff6810" />
          </g>
          <circle cx="66" cy="52" r="24" fill="none" stroke="#fff8a8" strokeWidth="2.5" opacity=".75" />
          <circle cx="138" cy="66" r="19" fill="none" stroke="#d8ff80" strokeWidth="2.5" opacity=".75" />
        </g>
      ) : noSun.has(n) ? null : (
        <g>
          <circle
            cx={n === 4 || n === 23 ? 130 : 94}
            cy={n === 4 || n === 23 ? 44 : 63}
            r={n === 23 ? 28 : 23}
            fill={c}
            filter={"url(#" + id + "g)"}
          />
          <circle
            cx={n === 4 || n === 23 ? 130 : 94}
            cy={n === 4 || n === 23 ? 44 : 63}
            r={n === 4 ? 12 : n === 23 ? 18 : 19}
            fill={n === 23 ? "#eef6ff" : "#fff2cf"}
          />
        </g>
      )}
      {n === 8 && (
        <path
          d="M118 0L96 42H112L88 92L134 34H116L136 0Z"
          fill="#e6ecff"
          stroke="#9db4ff"
          strokeWidth="2"
          strokeLinejoin="round"
        />
      )}
      {!noTerrain.has(n) &&
        many(waves ? 8 : 4).map((i) => {
          const points = many(56)
            .map((j) =>
              [
                j * 4 - 8,
                65 +
                  i * (waves ? 7 : 12) +
                  (n === 16
                    ? Math.abs(((j + i * 7) % 14) - 7) * 5 - 12
                    : n === 18
                      ? (Math.sin(j / 7 + i * 2) > 0.2 ? -10 : 8)
                      : Math.sin(j / 8 + i * 2 + n) * 11) +
                  (waves
                    ? Math.cos(j / 6 + i) * 11
                    : rnd(i * 70 + j) * 6 + Math.sin(j / 2 + i * 6) * 3),
              ]
                .map(Math.round)
                .join(","),
            )
            .join(" ");
          return (
            <polygon
              key={i}
              points={points + " 220,160 -10,160"}
              fill={i < 2 ? d : e}
              opacity={waves ? 0.33 : 0.32 + i * 0.2}
              stroke={
                waves
                  ? n === 9
                    ? "#ff8c60"
                    : n === 19
                      ? "#00ffd8"
                      : "#69eaff"
                  : "none"
              }
              strokeWidth=".8"
            />
          );
        })}
      {n === 9 && (
        <g fill="#ff6238" opacity=".78">
          <path d="M22 145v-34q-8-14-12-26q7 4 12 14v-18q5 8 5 22q7-10 13-15q-2 14-11 26v31Z" />
          <path d="M158 145v-30q-9-12-14-22q8 3 14 12v-16q6 8 6 20q7-9 14-14q-3 14-12 24v26Z" />
        </g>
      )}
      {n === 13 && (
        <g>
          <ellipse cx="100" cy="128" rx="88" ry="26" fill="#ff4808" opacity=".55" filter={"url(#" + id + "g)"} />
          {many(28).map((i) => (
            <circle
              key={i}
              cx={rnd(i + 3) * 196}
              cy={28 + rnd(i + 29) * 104}
              r={1 + rnd(i + 7) * 2.2}
              fill={["#ff5008", "#ff9018", "#ffd048"][i % 3]}
              opacity=".85"
            />
          ))}
        </g>
      )}
      {n === 17 && (
        <g>
          {many(24).map((i) => (
            <ellipse
              key={i}
              cx={rnd(i + 13) * 196}
              cy={14 + rnd(i + 47) * 96}
              rx={3.5 + rnd(i) * 3}
              ry={2 + rnd(i + 5) * 1.5}
              transform={`rotate(${Math.round(rnd(i + 19) * 180)} ${Math.round(rnd(i + 13) * 196)} ${Math.round(14 + rnd(i + 47) * 96)})`}
              fill={["#ffc8e0", "#ff78b8", "#ffa4cc"][i % 3]}
              opacity=".85"
            />
          ))}
        </g>
      )}
      {n === 19 && (
        <g>
          {many(26).map((i) => (
            <circle
              key={i}
              cx={rnd(i + 17) * 196}
              cy={62 + rnd(i + 53) * 76}
              r={1.2 + rnd(i + 3) * 2}
              fill={i % 2 ? "#00ffd8" : "#60f8ff"}
              opacity=".85"
            />
          ))}
        </g>
      )}
      {n === 20 && (
        <g>
          {many(22).map((i) => {
            const x = rnd(i + 11) * 192,
              y = 16 + rnd(i + 61) * 96;
            return (
              <path
                key={i}
                transform={`translate(${x} ${y}) rotate(${Math.round(rnd(i + 23) * 360)}) scale(${0.5 + rnd(i) * 0.55})`}
                fill={["#ffb818", "#ff6010", "#d81810", "#ffd440"][i % 4]}
                opacity=".88"
                d="M0-9L3-3L9-4L5 1L8 6L0 4L-8 6L-5 1L-9-4L-3-3Z"
              />
            );
          })}
        </g>
      )}
      {n === 21 && (
        <g>
          <polygon points="24,145 84,56 116,56 176,145" fill="#1c0408" />
          <ellipse cx="100" cy="56" rx="22" ry="8" fill="#ff7810" filter={"url(#" + id + "g)"} />
          <path d="M92 58 Q96 90 80 124 M106 58 Q112 86 126 118" stroke="#ff5808" strokeWidth="3.5" fill="none" strokeLinecap="round" />
        </g>
      )}
      {n === 30 && (
        <g fill="#260622" opacity=".88">
          <path d="M22 145 Q30 96 42 52 Q16 58 2 76 Q22 44 44 46 Q24 28 8 24 Q34 26 52 44 Q64 24 88 22 Q68 38 56 50 Q80 48 96 64 Q70 58 50 56 Q38 98 32 145Z" />
          <path d="M174 145 Q168 106 160 68 Q138 72 126 84 Q142 62 158 62 Q144 46 130 42 Q152 44 166 58 Q178 44 198 46 Q180 56 170 66 Q188 68 198 80 Q180 74 168 72 Q176 108 184 145Z" />
        </g>
      )}
      {n === 34 && (
        <g filter={"url(#" + id + "g)"} opacity=".42">
          <ellipse cx="70" cy="82" rx="88" ry="12" fill="#e8fff8" />
          <ellipse cx="136" cy="98" rx="86" ry="12" fill="#fff0d8" />
        </g>
      )}
      {n === 35 && (
        <g>
          <g fill="none" stroke="#e4d6a8" strokeWidth="1.2" opacity=".42">
            {[94, 104, 114, 124, 134].map((y) => (
              <path key={y} d={`M-10 ${y} Q50 ${y - 6} 100 ${y} T210 ${y}`} />
            ))}
          </g>
          <g stroke="#103828" strokeWidth="4" opacity=".82">
            <line x1="28" y1="0" x2="24" y2="145" />
            <line x1="42" y1="0" x2="40" y2="145" strokeWidth="3" />
            <line x1="168" y1="0" x2="172" y2="145" strokeWidth="3.5" />
          </g>
        </g>
      )}
      {n === 5 || n === 1 ? (
        <g fill={e}>
          {many(38).map((i) => (
            <path
              key={i}
              transform={
                "translate(" +
                i * 6 +
                ",120) scale(" +
                (0.18 + rnd(i + 9) * 0.7) +
                ")"
              }
              d="M0-92L-8-60H-5L-13-40H-9L-16-20H-12L-20 0H20L12-20H16L9-40H13L5-60H8Z"
            />
          ))}
        </g>
      ) : null}
      {n === 3 && (
        <g>
          {many(26).map((i) => (
            <path
              key={i}
              transform={
                "translate(" +
                rnd(i + 11) * 196 +
                " 120) scale(" +
                (0.25 + 0.84 * rnd(i + 2)) +
                ")"
              }
              fill={["#cc3911", "#fe720d", "#ffb624", "#ffe078"][i % 4]}
              opacity=".8"
              d="M0 0Q-26-25 0-56 Q11-72 3-99C37-68 8-56 23-30Q30-8 0 0"
            />
          ))}
        </g>
      )}
      {n === 6 &&
        many(7).map((i) => (
          <circle
            key={i}
            fill="none"
            cx="100"
            cy="133"
            r={90 - i * 7}
            stroke={
              [
                "#ff5860",
                "#ff9832",
                "#ffe66d",
                "#54dfa8",
                "#41cfff",
                "#8276ff",
                "#e84bf5",
              ][i]
            }
            strokeWidth="7"
          />
        ))}
    </svg>
  );
});
