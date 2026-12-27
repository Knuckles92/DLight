import { useEffect, useState } from "react";
import { Check, Download, MapPin } from "lucide-react";
import type { State } from "./model";

export function LocationForm({
  sun,
  save,
}: {
  sun: State["sun"];
  save: (item: object) => void;
}) {
  const [lat, setLat] = useState(sun ? String(sun.latitude) : ""),
    [lon, setLon] = useState(sun ? String(sun.longitude) : ""),
    [error, fail] = useState("");
  // Two decimals is about a kilometer, more than enough for sun times.
  const round = (n: number) => String(Math.round(n * 100) / 100);
  return (
    <form
      className="panel stack"
      onSubmit={(e) => {
        e.preventDefault();
        save({
          id: "location",
          kind: "location",
          name: "Location",
          latitude: +lat,
          longitude: +lon,
        });
      }}
    >
      <h2>Location</h2>
      <p>
        {sun
          ? sun.sunrise
            ? "Today: sunrise " + sun.sunrise + ", sunset " + sun.sunset + "."
            : "The sun does not rise or set here today."
          : "Used for sunrise and sunset schedules. It stays on this server."}
      </p>
      <div className="line flex-wrap">
        <label>
          Latitude
          <input
            required
            type="number"
            step="any"
            min={-90}
            max={90}
            value={lat}
            onChange={(e) => setLat(e.target.value)}
          />
        </label>
        <label>
          Longitude
          <input
            required
            type="number"
            step="any"
            min={-180}
            max={180}
            value={lon}
            onChange={(e) => setLon(e.target.value)}
          />
        </label>
      </div>
      {error && <p role="alert">{error}</p>}
      <div className="line flex-wrap">
        <button
          type="button"
          className="soft"
          onClick={() => {
            fail("");
            if (!navigator.geolocation || !window.isSecureContext) {
              fail("Finding your location needs HTTPS or localhost.");
              return;
            }
            navigator.geolocation.getCurrentPosition(
              (p) => {
                setLat(round(p.coords.latitude));
                setLon(round(p.coords.longitude));
              },
              () => fail("Location unavailable. Enter it instead."),
            );
          }}
        >
          <MapPin /> Use this device
        </button>
        <button className="primary">
          <Check /> Save location
        </button>
      </div>
    </form>
  );
}

type InstallEvent = Event & { prompt: () => Promise<unknown> };
let offer: InstallEvent | undefined;
window.addEventListener("beforeinstallprompt", (e) => {
  e.preventDefault();
  offer = e as InstallEvent;
  window.dispatchEvent(new Event("dlight-install"));
});

export function InstallPanel() {
  const [ready, set] = useState(!!offer);
  useEffect(() => {
    const show = () => set(true);
    window.addEventListener("dlight-install", show);
    return () => window.removeEventListener("dlight-install", show);
  }, []);
  if (matchMedia("(display-mode: standalone)").matches) return null;
  return (
    <div className="panel stack">
      <h2>Install app</h2>
      {ready ? (
        <button
          className="primary self-start"
          onClick={() => {
            void offer?.prompt();
            offer = undefined;
            set(false);
          }}
        >
          <Download /> Install DLight
        </button>
      ) : (
        <p>
          {window.isSecureContext
            ? "On iPhone or iPad, tap Share, then Add to Home Screen. On Android, open the browser menu and choose Install or Add to Home screen."
            : "Open DLight over HTTPS to install it on this device."}
        </p>
      )}
    </div>
  );
}
