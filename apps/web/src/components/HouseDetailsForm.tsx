"use client";

import { useState } from "react";
import { previewTakeoff } from "@/lib/api";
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
}

export function HouseDetailsForm({ projectId, onChange }: Props) {
  const [unit, setUnit] = useState<Unit>("ft");
  const [floors, setFloors] = useState<FloorRow[]>([blankFloor("Ground floor")]);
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
      setError(err instanceof Error ? err.message : "Could not measure these details");
    } finally {
      setChecking(false);
    }
  }

  const u = unit === "ft" ? "ft" : "m";
  const num = (v: string, set: (s: string) => void, label: string) => (
    <input
      aria-label={label}
      inputMode="decimal"
      value={v}
      placeholder={u}
      onChange={(e) => set(e.target.value)}
      style={{ width: 80 }}
    />
  );

  return (
    <div className="card">
      <h3 style={{ marginTop: 0 }}>Your house measurements</h3>
      <p style={{ color: "#4b5563", marginTop: 0 }}>
        Copy these from your floor plan. We use them to work out how much brickwork, plaster, flooring and paint your
        house really needs, so we can tell you if the quote asks for more. It takes about five minutes.
      </p>
      <div style={{ display: "flex", gap: 12, alignItems: "center", marginBottom: 12 }}>
        <span>Measurements in</span>
        <select
          value={unit}
          onChange={(e) => {
            setUnit(e.target.value as Unit);
            invalidate();
          }}
        >
          <option value="ft">feet</option>
          <option value="m">metres</option>
        </select>
        <span>Roof parapet height</span>
        {num(parapet, (v) => {
          setParapet(v);
          invalidate();
        }, "Parapet height")}
      </div>

      {floors.map((f, i) => (
        <div key={i} style={{ borderTop: "1px solid #e5e7eb", paddingTop: 12, marginTop: 12 }}>
          <div style={{ display: "flex", gap: 10, flexWrap: "wrap", alignItems: "center" }}>
            <input value={f.label} onChange={(e) => setFloor(i, { label: e.target.value })} aria-label="Floor name" />
            <label>Floor height {num(f.height, (v) => setFloor(i, { height: v }), "Floor height")}</label>
            <label>Outer wall length {num(f.outerWall, (v) => setFloor(i, { outerWall: v }), "Outer wall length")}</label>
            <label>Inside wall length {num(f.innerWall, (v) => setFloor(i, { innerWall: v }), "Inside wall length")}</label>
            <select
              aria-label="Inside wall type"
              value={f.innerThickness}
              onChange={(e) => setFloor(i, { innerThickness: e.target.value as FloorRow["innerThickness"] })}
            >
              <option value="0.115">4.5 inch partitions</option>
              <option value="0.23">9 inch walls</option>
            </select>
            {floors.length > 1 && (
              <button type="button" className="btn btn-secondary" onClick={() => update(floors.filter((_, idx) => idx !== i))}>
                Remove floor
              </button>
            )}
          </div>

          <h4>Rooms (inside size)</h4>
          {f.rooms.map((r, j) => (
            <div key={j} style={{ display: "flex", gap: 8, marginBottom: 6 }}>
              <input
                aria-label="Room name"
                value={r.name}
                onChange={(e) => setFloor(i, { rooms: f.rooms.map((x, k) => (k === j ? { ...x, name: e.target.value } : x)) })}
              />
              {num(r.length, (v) => setFloor(i, { rooms: f.rooms.map((x, k) => (k === j ? { ...x, length: v } : x)) }), "Room length")}
              <span>×</span>
              {num(r.breadth, (v) => setFloor(i, { rooms: f.rooms.map((x, k) => (k === j ? { ...x, breadth: v } : x)) }), "Room breadth")}
            </div>
          ))}
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => setFloor(i, { rooms: [...f.rooms, { name: `Room ${f.rooms.length + 1}`, length: "", breadth: "" }] })}
          >
            Add room
          </button>

          {(["doors", "windows"] as const).map((kind) => (
            <div key={kind}>
              <h4>{kind === "doors" ? "Doors" : "Windows"} (count, width × height)</h4>
              {f[kind].map((o, j) => {
                const setO = (patch: Partial<OpeningRow>) =>
                  setFloor(i, { [kind]: f[kind].map((x, k) => (k === j ? { ...x, ...patch } : x)) } as Partial<FloorRow>);
                return (
                  <div key={j} style={{ display: "flex", gap: 8, marginBottom: 6, alignItems: "center" }}>
                    <input aria-label="Count" inputMode="numeric" value={o.count} onChange={(e) => setO({ count: e.target.value })} style={{ width: 50 }} />
                    {num(o.width, (v) => setO({ width: v }), "Width")}
                    <span>×</span>
                    {num(o.height, (v) => setO({ height: v }), "Height")}
                    <select aria-label="Which wall" value={o.wall} onChange={(e) => setO({ wall: e.target.value as OpeningRow["wall"] })}>
                      <option value="EXTERNAL">in an outer wall</option>
                      <option value="INTERNAL">in an inside wall</option>
                    </select>
                  </div>
                );
              })}
              <button
                type="button"
                className="btn btn-secondary"
                onClick={() =>
                  setFloor(i, {
                    [kind]: [...f[kind], { tag: kind === "doors" ? "Door" : "Window", count: "1", width: "", height: "", wall: kind === "doors" ? "INTERNAL" : "EXTERNAL" }],
                  } as Partial<FloorRow>)
                }
              >
                Add {kind === "doors" ? "door size" : "window size"}
              </button>
            </div>
          ))}
        </div>
      ))}

      <div style={{ display: "flex", gap: 10, marginTop: 16 }}>
        <button type="button" className="btn btn-secondary" onClick={() => update([...floors, blankFloor(`Floor ${floors.length + 1}`)])}>
          Add floor
        </button>
        <button type="button" className="btn btn-primary" onClick={check} disabled={checking}>
          {checking ? "Measuring..." : "Measure my house"}
        </button>
      </div>

      {error && <p style={{ color: "#991b1b" }}>{error}</p>}

      {preview && (
        <div style={{ marginTop: 16 }}>
          <p>
            Measured {preview.floors_measured} floor(s), about {Number(preview.built_up_sqft).toLocaleString("en-IN")} sq ft.
            These quantities will be compared with your quote.
          </p>
          <table>
            <thead>
              <tr>
                <th>Work</th>
                <th>Our quantity</th>
                <th>How sure</th>
              </tr>
            </thead>
            <tbody>
              {preview.lines.map((l) => (
                <tr key={l.wbs_code}>
                  <td>{l.description}</td>
                  <td className="mono">
                    {Number(l.quantity).toLocaleString("en-IN")} {l.unit}
                  </td>
                  <td>
                    <span className={`badge ${l.provenance === "DRAWING_TAKEOFF" ? "badge-ok" : "badge-warn"}`}>
                      {l.provenance === "DRAWING_TAKEOFF" ? "Measured" : "Typical range"}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <details style={{ marginTop: 8 }}>
            <summary>What we assumed</summary>
            <ul>
              {preview.assumptions.map((a) => (
                <li key={a}>{a}</li>
              ))}
            </ul>
          </details>
        </div>
      )}
    </div>
  );
}
