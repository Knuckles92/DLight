import { useEffect, useRef, useState } from "react";
import { AudioLines, Monitor, Square } from "lucide-react";
import { hex, fromHSV } from "./model";

export default function Sync({
  ids,
  enabled,
}: {
  ids: string[];
  enabled: boolean;
}) {
  const [mode, set] = useState(""),
    [error, fail] = useState(""),
    [colors, paint] = useState<string[]>([]);
  const active = useRef<null | { stop: () => void }>(null);
  useEffect(() => () => active.current?.stop(), [ids.join(",")]);
  async function start(kind: string) {
    fail("");
    set("Waiting for permission");
    let stream: MediaStream | undefined,
      ctx: AudioContext | undefined,
      clock: Worker | undefined,
      socket: WebSocket | undefined,
      stopped = false;
    const stop = () => {
      if (stopped) return;
      stopped = true;
      clock?.terminate();
      // The server releases the lights when the connection closes.
      socket?.close();
      stream?.getTracks().forEach((t) => t.stop());
      void ctx?.close();
      active.current = null;
      set("");
      paint([]);
    };
    active.current = { stop };
    try {
      if (!navigator.mediaDevices)
        throw Error("Capture needs HTTPS or localhost.");
      let sample: () => string[];
      if (kind === "Screen") {
        stream = await navigator.mediaDevices.getDisplayMedia({
          video: true,
          audio: false,
        });
        const video = document.createElement("video");
        video.srcObject = stream;
        video.muted = true;
        if (stopped) {
          stream.getTracks().forEach((t) => t.stop());
          return;
        }
        await video.play();
        const canvas = document.createElement("canvas");
        canvas.width = 3;
        canvas.height = 4;
        const g = canvas.getContext("2d", { willReadFrequently: true })!;
        g.imageSmoothingQuality = "high";
        sample = () => {
          g.drawImage(video, 0, 0, 3, 4);
          const pix = g.getImageData(0, 0, 3, 4).data;
          return Array.from({ length: 12 }, (_, i) =>
            hex([...pix.slice(i * 4, i * 4 + 3)]),
          );
        };
      } else {
        ctx = new AudioContext();
        await ctx.resume();
        stream = await navigator.mediaDevices.getUserMedia({
          audio: true,
          video: false,
        });
        if (stopped) {
          stream.getTracks().forEach((t) => t.stop());
          return;
        }
        const analyser = ctx.createAnalyser();
        analyser.fftSize = 512;
        ctx.createMediaStreamSource(stream).connect(analyser);
        const data = new Uint8Array(analyser.frequencyBinCount);
        sample = () => {
          analyser.getByteFrequencyData(data);
          return Array.from({ length: 12 }, (_, i) =>
            fromHSV([
              265 - i * 15,
              0.88,
              Math.max(
                0.06,
                Math.max(...data.slice(1 + i * 5, 6 + i * 5)) / 255,
              ),
            ]),
          );
        };
      }
      stream.getTracks().forEach((t) => (t.onended = stop));
      if (stopped) return;
      socket = new WebSocket(
        (location.protocol === "https:" ? "wss://" : "ws://") +
          location.host +
          "/api/live",
      );
      const ws = socket;
      ws.onclose = (e) => {
        if (stopped) return;
        fail(e.reason ? "Sync ended: " + e.reason : "Connection lost.");
        stop();
      };
      clock = new Worker(new URL("./clock.ts", import.meta.url), {
        type: "module",
      });
      clock.onmessage = () => {
        // Skip a frame rather than queue it when the connection is slow.
        if (stopped || ws.readyState !== WebSocket.OPEN || ws.bufferedAmount)
          return;
        const zones = sample();
        paint(zones);
        ws.send(JSON.stringify({ ids, zones }));
      };
      clock.postMessage(100);
      set(kind);
    } catch (e) {
      fail((e as Error).message);
      stop();
    }
  }
  return (
    <div className="panel stack">
      <h2>Sync this browser</h2>
      <p>
        Sample a shared screen or the microphone on this device. Only 12 colors
        per frame go to DLight. Keep this page open. You can switch to another
        tab. Capture requires localhost or HTTPS.
      </p>
      {mode ? (
        <>
          <div className="line">
            <b>{mode}</b>
            <button
              className="soft ml-auto"
              onClick={() => active.current?.stop()}
            >
              <Square /> Stop sync
            </button>
          </div>
          <div className="zones">
            {colors.map((c, i) => (
              <span key={i} style={{ background: c }} />
            ))}
          </div>
        </>
      ) : (
        <div className="line flex-wrap">
          <button
            className="primary"
            disabled={!enabled}
            onClick={() => start("Screen")}
          >
            <Monitor /> Share screen
          </button>
          <button
            className="soft"
            disabled={!enabled}
            onClick={() => start("Microphone")}
          >
            <AudioLines /> Use microphone
          </button>
        </div>
      )}
      {!enabled && <p>Select an online H1630 lamp first.</p>}
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
