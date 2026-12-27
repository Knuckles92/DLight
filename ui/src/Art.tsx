import { useId } from "react";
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
];
export function Art({ n }: { n: number }) {
  const id = useId(),
    [a, b, c, d, e] = palettes[n % palettes.length],
    url = (s: string) => "url(#" + id + s + ")";
  const waves = n === 2;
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
          opacity=".55"
        />
      ))}
      {n === 1 ? (
        <g filter={"url(#" + id + "g)"}>
          <path d="M0 5 Q50 108 126 32 T230 60 V-20H0Z" fill={url("a")} />
          <path d="M13 0Q61 82 130 20T223 24V0Z" fill={url("a")} />
        </g>
      ) : n === 3 || n === 8 || waves ? null : (
        <g>
          <circle
            cx={n === 4 ? 130 : 94}
            cy={n === 4 ? 47 : 63}
            r="23"
            fill={c}
            filter={"url(#" + id + "g)"}
          />
          <circle
            cx={n === 4 ? 130 : 94}
            cy={n === 4 ? 47 : 63}
            r={n === 4 ? 12 : 19}
            fill="#fff2cf"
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
      {many(waves ? 8 : 4).map((i) => {
        const points = many(56)
          .map((j) =>
            [
              j * 4 - 8,
              65 +
                i * (waves ? 7 : 12) +
                Math.sin(j / 8 + i * 2 + n) * 11 +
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
            stroke={waves ? "#69eaff" : "none"}
            strokeWidth=".8"
          />
        );
      })}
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
}
