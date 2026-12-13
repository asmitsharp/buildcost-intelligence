"use client";

import { useState } from "react";
import { previewTakeoff } from "@/lib/api";
import { useLang } from "@/lib/i18n";
import type { HouseGeometry, TakeoffFloor, TakeoffOpening, TakeoffResult, TakeoffRoom } from "@/lib/types";

// HouseDetailsForm collects what is printed on almost every floor plan (room sizes, wall
// lengths, doors and windows) so BuildCost can measure quantities itself and catch
// overbilled brickwork, plaster, flooring and paint. Customers can type feet or metres.

type Unit = "ft" | "m";
const FT_TO_M = 0.3048;

interface RoomRow {
  name: string;
  length: string;
  breadth: string;
}
interface OpeningRow {
  tag: string;
  count: string;
  width: string;
  height: string;
  wall: "EXTERNAL" | "INTERNAL";
}
interface FloorRow {
  label: string;
  height: string;
  outerWall: string;
  innerWall: string;
  innerThickness: "0.115" | "0.23";
  rooms: RoomRow[];
  doors: OpeningRow[];
  windows: OpeningRow[];
}

const blankFloor = (label: string): FloorRow => ({
  label,
  height: "",
  outerWall: "",
  innerWall: "",
  innerThickness: "0.115",
  rooms: [{ name: "Room 1", length: "", breadth: "" }],
  doors: [{ tag: "Door", count: "1", width: "", height: "", wall: "INTERNAL" }],
  windows: [{ tag: "Window", count: "1", width: "", height: "", wall: "EXTERNAL" }],
});

function toMetres(value: string, unit: Unit): string {
  const n = Number(value);
  if (!value.trim() || Number.isNaN(n) || n <= 0) return "0";
  return (unit === "ft" ? n * FT_TO_M : n).toFixed(4);
}

export function buildGeometry(floors: FloorRow[], parapet: string, unit: Unit): HouseGeometry {
  const opening = (o: OpeningRow): TakeoffOpening => ({
    tag: o.tag || "Opening",
    count: Math.max(0, Math.round(Number(o.count) || 0)),
    width_m: toMetres(o.width, unit),
    height_m: toMetres(o.height, unit),
    wall: o.wall,
  });
  const filled = (o: OpeningRow) => Number(o.count) > 0 && Number(o.width) > 0 && Number(o.height) > 0;
  return {
    parapet_height_m: toMetres(parapet, unit),
    floors: floors.map(
      (f): TakeoffFloor => ({
        label: f.label,
        floor_to_floor_height_m: f.height ? toMetres(f.height, unit) : "0",
        external_wall_centre_line_m: toMetres(f.outerWall, unit),
        internal_wall_length_m: f.innerWall ? toMetres(f.innerWall, unit) : "0",
        internal_wall_thickness_m: f.innerThickness,
        rooms: f.rooms
          .filter((r) => r.length && r.breadth)
          .map((r): TakeoffRoom => ({ name: r.name, length_m: toMetres(r.length, unit), breadth_m: toMetres(r.breadth, unit) })),
        doors: f.doors.filter(filled).map(opening),
        windows: f.windows.filter(filled).map(opening),
      }),
    ),
  };
}

interface Props {
  projectId: string;
  onChange: (geometry: HouseGeometry | null) => void;
  /** The "G+n" floors the customer chose when they started, used to lay out the floors up front. */
  floorsLabel?: string;
}

function startingFloors(floorsLabel?: string): FloorRow[] {
  const upper = Math.min(5, Math.max(0, Number((floorsLabel || "").match(/^G\+(\d+)$/)?.[1] || 0)));
  const floors = [blankFloor("Ground floor")];
  for (let n = 1; n <= upper; n++) floors.push(blankFloor(n === 1 ? "First floor" : n === 2 ? "Second floor" : n === 3 ? "Third floor" : `Floor ${n + 1}`));
  return floors;
}

export function HouseDetailsForm({ projectId, onChange, floorsLabel }: Props) {
  const { t } = useLang();
  const [unit, setUnit] = useState<Unit>("ft");
  const [floors, setFloors] = useState<FloorRow[]>(() => startingFloors(floorsLabel));
  const [parapet, setParapet] = useState("");
  const [preview, setPreview] = useState<TakeoffResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [checking, setChecking] = useState(false);

  // Any change means the details must be measured again before they are used.
  function invalidate() {
    setPreview(null);
    onChange(null);
  }

  function update(next: FloorRow[]) {
    setFloors(next);
    invalidate();
  }

  function setFloor(i: number, patch: Partial<FloorRow>) {
    update(floors.map((f, idx) => (idx === i ? { ...f, ...patch } : f)));
  }

  async function check() {
    setChecking(true);
    setError(null);
    try {
      const geometry = buildGeometry(floors, parapet, unit);
      const res = await previewTakeoff(projectId, geometry);
      setPreview(res);
      onChange(geometry);
    } catch (err) {
      setPreview(null);
      onChange(null);
      setError(
        t("We couldn't measure these details. Check that each floor has its outer wall length and at least one room.", "ये नाप नहीं निकाले जा सके। देखें कि हर मंज़िल में बाहरी दीवार की लंबाई और कम से कम एक कमरा भरा हो।") +
          (err instanceof Error ? ` (${err.message})` : ""),
      );
    } finally {
      setChecking(false);
    }
  }

  const u = unit === "ft" ? t("ft", "फ़ुट") : t("m", "मी");
  const num = (v: string, set: (s: string) => void, label: string, id?: string) => (
    <input
      id={id}
      className="input num"
      aria-label={id ? undefined : label}
      inputMode="decimal"
      value={v}
      placeholder={u}
      onChange={(e) => set(e.target.value)}
    />
  );

  return (
    <section className="panel">
      <h2>{t("Your house measurements", "आपके घर की नाप")}</h2>
      <p className="panel-lead">
        {t(
          "Copy these from your floor plan (naksha). We use them to work out how much brickwork, plaster, flooring and paint your house really needs, so we can tell you if the quote asks for more. It takes about five minutes.",
          "ये अपने नक्शे से भरें। इनसे हम निकालते हैं कि आपके घर में असल में कितनी ईंट, प्लास्टर, फ़र्श और पेंट लगेगा, ताकि बता सकें कि कोटेशन में ज़्यादा तो नहीं माँगा गया। करीब पाँच मिनट लगते हैं।",
        )}
      </p>

      <div className="two-col">
        <div className="field">
          <span className="field-label">{t("I'll type sizes in", "मैं नाप लिखूँगा")}</span>
          <div className="chips" role="group">
            {(["ft", "m"] as const).map((opt) => (
              <button
                key={opt}
                type="button"
                className="chip"
                aria-pressed={unit === opt}
                onClick={() => {
                  setUnit(opt);
                  invalidate();
                }}
              >
                {opt === "ft" ? t("Feet", "फ़ुट में") : t("Metres", "मीटर में")}
              </button>
            ))}
          </div>
        </div>
        <div className="field">
          <label htmlFor="parapet">{t("Roof parapet wall height", "छत की मुंडेर की ऊँचाई")}</label>
          {num(parapet, (v) => {
            setParapet(v);
            invalidate();
          }, "", "parapet")}
          <p className="field-hint">{t("The low wall around the roof. Leave empty if there isn't one.", "छत के चारों ओर की छोटी दीवार। न हो तो खाली छोड़ें।")}</p>
        </div>
      </div>

      {floors.map((f, i) => (
        <div key={i} className="floor-block">
          <div className="row-between">
            <input
              className="input"
              value={f.label}
              onChange={(e) => setFloor(i, { label: e.target.value })}
              aria-label={t("Floor name", "मंज़िल का नाम")}
              style={{ fontWeight: 700, maxWidth: 260 }}
            />
            {floors.length > 1 && (
              <button type="button" className="btn btn-quiet btn-small" onClick={() => update(floors.filter((_, idx) => idx !== i))}>
                {t("Remove this floor", "यह मंज़िल हटाएँ")}
              </button>
            )}
          </div>

          <div className="two-col" style={{ marginTop: 12 }}>
            <div className="field">
              <label htmlFor={`outer-${i}`}>{t("Outer wall length, all round", "बाहरी दीवार की कुल लंबाई (चारों ओर)")}</label>
              {num(f.outerWall, (v) => setFloor(i, { outerWall: v }), "", `outer-${i}`)}
              <p className="field-hint">{t("Add up all four (or more) sides of the house.", "घर की चारों (या ज़्यादा) तरफ़ की लंबाई जोड़ें।")}</p>
            </div>
            <div className="field">
              <label htmlFor={`height-${i}`}>{t("Floor height", "मंज़िल की ऊँचाई")}</label>
              {num(f.height, (v) => setFloor(i, { height: v }), "", `height-${i}`)}
              <p className="field-hint">{t("Floor to floor. Usually about 10 ft. Leave empty if you don't know.", "फ़र्श से अगले फ़र्श तक। आमतौर पर करीब 10 फ़ुट। पता न हो तो खाली छोड़ें।")}</p>
            </div>
            <div className="field">
              <label htmlFor={`inner-${i}`}>{t("Inside walls, total length", "अंदर की दीवारें, कुल लंबाई")}</label>
              {num(f.innerWall, (v) => setFloor(i, { innerWall: v }), "", `inner-${i}`)}
            </div>
            <div className="field">
              <span className="field-label">{t("Inside walls are", "अंदर की दीवारें हैं")}</span>
              <div className="chips" role="group">
                <button type="button" className="chip" aria-pressed={f.innerThickness === "0.115"} onClick={() => setFloor(i, { innerThickness: "0.115" })}>
                  {t("4½ inch", "4½ इंच")}
                </button>
                <button type="button" className="chip" aria-pressed={f.innerThickness === "0.23"} onClick={() => setFloor(i, { innerThickness: "0.23" })}>
                  {t("9 inch", "9 इंच")}
                </button>
              </div>
            </div>
          </div>

          <h4>{t("Rooms (inside size, length × width)", "कमरे (अंदर का नाप, लंबाई × चौड़ाई)")}</h4>
          {f.rooms.map((r, j) => (
            <div key={j} className="measure-row">
              <input
                className="input"
                aria-label={t("Room name", "कमरे का नाम")}
                value={r.name}
                onChange={(e) => setFloor(i, { rooms: f.rooms.map((x, k) => (k === j ? { ...x, name: e.target.value } : x)) })}
              />
              <div className="size">
                {num(r.length, (v) => setFloor(i, { rooms: f.rooms.map((x, k) => (k === j ? { ...x, length: v } : x)) }), t("Length", "लंबाई"))}
                <span className="unit-tag">×</span>
                {num(r.breadth, (v) => setFloor(i, { rooms: f.rooms.map((x, k) => (k === j ? { ...x, breadth: v } : x)) }), t("Width", "चौड़ाई"))}
                {f.rooms.length > 1 && (
                  <button
                    type="button"
                    className="btn btn-quiet btn-small"
                    aria-label={t("Remove room", "कमरा हटाएँ")}
                    onClick={() => setFloor(i, { rooms: f.rooms.filter((_, k) => k !== j) })}
                  >
                    ✕
                  </button>
                )}
              </div>
            </div>
          ))}
          <button
            type="button"
            className="btn btn-small"
            style={{ marginTop: 10 }}
            onClick={() => setFloor(i, { rooms: [...f.rooms, { name: `Room ${f.rooms.length + 1}`, length: "", breadth: "" }] })}
          >
            {t("Add a room", "कमरा जोड़ें")}
          </button>

          {(["doors", "windows"] as const).map((kind) => (
            <div key={kind}>
              <h4>
                {kind === "doors"
                  ? t("Doors (how many, width × height)", "दरवाज़े (कितने, चौड़ाई × ऊँचाई)")
                  : t("Windows (how many, width × height)", "खिड़कियाँ (कितनी, चौड़ाई × ऊँचाई)")}
              </h4>
              {f[kind].map((o, j) => {
                const setO = (patch: Partial<OpeningRow>) =>
                  setFloor(i, { [kind]: f[kind].map((x, k) => (k === j ? { ...x, ...patch } : x)) } as Partial<FloorRow>);
                return (
                  <div key={j} className="measure-row">
                    <div className="size">
                      <input
                        className="input num"
                        aria-label={t("How many", "कितने")}
                        inputMode="numeric"
                        value={o.count}
                        onChange={(e) => setO({ count: e.target.value })}
                        style={{ maxWidth: 70 }}
                      />
                      <span className="unit-tag">{t("of size", "नाप")}</span>
                    </div>
                    <div className="size">
                      {num(o.width, (v) => setO({ width: v }), t("Width", "चौड़ाई"))}
                      <span className="unit-tag">×</span>
                      {num(o.height, (v) => setO({ height: v }), t("Height", "ऊँचाई"))}
                      <select
                        className="input"
                        aria-label={t("Which wall", "कौन सी दीवार")}
                        value={o.wall}
                        onChange={(e) => setO({ wall: e.target.value as OpeningRow["wall"] })}
                      >
                        <option value="EXTERNAL">{t("outer wall", "बाहरी दीवार")}</option>
                        <option value="INTERNAL">{t("inside wall", "अंदर की दीवार")}</option>
                      </select>
                    </div>
                  </div>
                );
              })}
              <button
                type="button"
                className="btn btn-small"
                style={{ marginTop: 10 }}
                onClick={() =>
                  setFloor(i, {
                    [kind]: [...f[kind], { tag: kind === "doors" ? "Door" : "Window", count: "1", width: "", height: "", wall: kind === "doors" ? "INTERNAL" : "EXTERNAL" }],
                  } as Partial<FloorRow>)
                }
              >
                {kind === "doors" ? t("Add another door size", "दूसरे नाप का दरवाज़ा जोड़ें") : t("Add another window size", "दूसरे नाप की खिड़की जोड़ें")}
              </button>
            </div>
          ))}
        </div>
      ))}

      <div className="row" style={{ marginTop: 20, gap: 10 }}>
        <button type="button" className="btn" onClick={() => update([...floors, blankFloor(`Floor ${floors.length + 1}`)])}>
          {t("Add a floor", "मंज़िल जोड़ें")}
        </button>
        <button type="button" className="btn btn-ink" onClick={check} disabled={checking}>
          {checking ? t("Measuring…", "नाप निकाल रहे हैं…") : preview ? t("Measure again", "फिर से नापें") : t("Measure my house", "मेरा घर नापें")}
        </button>
      </div>

      {error && (
        <div className="notice notice-error" role="alert" style={{ marginTop: 12 }}>
          {error}
        </div>
      )}

      {preview && (
        <div style={{ marginTop: 18 }}>
          <div className="notice notice-ok">
            {t(
              `Measured ${preview.floors_measured} floor(s), about ${Number(preview.built_up_sqft).toLocaleString("en-IN")} sq ft. We'll compare these amounts with your quote.`,
              `${preview.floors_measured} मंज़िल नापी गई, करीब ${Number(preview.built_up_sqft).toLocaleString("en-IN")} वर्ग फ़ुट। इन मात्राओं को हम आपके कोटेशन से मिलाएँगे।`,
            )}
          </div>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>{t("Work", "काम")}</th>
                  <th>{t("Our amount", "हमारी मात्रा")}</th>
                  <th>{t("How we got it", "कैसे निकाला")}</th>
                </tr>
              </thead>
              <tbody>
                {preview.lines.map((l) => (
                  <tr key={l.wbs_code}>
                    <td>{l.description}</td>
                    <td className="num">
                      {Number(l.quantity).toLocaleString("en-IN")} {l.unit}
                    </td>
                    <td>
                      <span className={`badge ${l.provenance === "DRAWING_TAKEOFF" ? "badge-ok" : "badge-warn"}`}>
                        {l.provenance === "DRAWING_TAKEOFF" ? t("From your sizes", "आपकी नाप से") : t("Typical range", "आम दायरा")}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {preview.assumptions.length > 0 && (
            <details className="fold">
              <summary>{t("What we assumed", "हमने क्या माना")}</summary>
              <ul className="fold-body">
                {preview.assumptions.map((a) => (
                  <li key={a}>{a}</li>
                ))}
              </ul>
            </details>
          )}
        </div>
      )}
    </section>
  );
}
