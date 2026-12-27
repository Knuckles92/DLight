/** Use the fade saved with a scene. Other changes are instant. */
export const AUTO = -1;
export const fades = [
  [0, "Instant"],
  [2, "2 seconds"],
  [10, "10 seconds"],
  [60, "1 minute"],
  [300, "5 minutes"],
  [600, "10 minutes"],
  [1800, "30 minutes"],
  [3600, "1 hour"],
] as const;
export const left = (s: number) =>
  s < 60 ? s + "s" : Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0");

export function FadeSelect({
  value,
  change,
  label = "Fade",
  auto = false,
}: {
  value: number;
  change: (n: number) => void;
  label?: string;
  auto?: boolean;
}) {
  return (
    <label className="fade">
      {label}
      <select value={value} onChange={(e) => change(+e.target.value)}>
        {auto && <option value={AUTO}>Automatic</option>}
        {value !== AUTO && !fades.some(([n]) => n === value) && (
          <option value={value}>{value} seconds</option>
        )}
        {fades.map(([n, name]) => (
          <option value={n} key={n}>
            {name}
          </option>
        ))}
      </select>
    </label>
  );
}
