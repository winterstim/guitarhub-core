// Hardware keep-out zones: shapes on the body's top face that the body
// outline must always contain in full. A knob, a pickup or the neck pocket
// that the outline cut across would leave hardware hanging off the body, so
// a move that would do that is refused, exactly as a self-intersection is.
//
// The zone numbers live in keepout-zones.json, derived from the hardware the
// renderer places (see the file's own note). The API keeps a byte-identical
// copy and validates the same rule, so the two cannot drift: both test suites
// read the same file and the same test vectors.

import zones from "../../../spec/keepout-zones.json";
import type { Point2 } from "./shape";

// [minX, minZ, maxX, maxZ], in cm, already grown by the margin.
export type Rect = readonly [minX: number, minZ: number, maxX: number, maxZ: number];
// [centreX, centreZ, radius], in cm, already grown by the margin.
export type Circle = { circle: readonly [cx: number, cz: number, r: number] };
export type Shape = Rect | Circle;

// A zone is one part of the hardware: a pickup slot, the bridge, a knob, the
// switch or the neck pocket. Its shape is the smallest that holds the part.
export type KeepoutZone = { id: string; shape: Shape };

type ZoneFile = {
    version: number;
    margin_cm: number;
    pickups_bridge: Rect[];
    bodies: Record<string, { knobs: Shape[]; switch: Shape; neck: Rect }>;
};

const file = zones as unknown as ZoneFile;

export const KEEPOUT_MARGIN_CM = file.margin_cm;

// The zones of one body, in a fixed order. Every zone must be covered in
// full by the outline. Empty for a body with no layout.
const cache = new Map<string, readonly KeepoutZone[]>();
export function keepoutZones(body: string): readonly KeepoutZone[] {
    const cached = cache.get(body);
    if (cached) return cached;
    const b = file.bodies[body];
    const hardware: KeepoutZone[] = b
        ? [
            ...file.pickups_bridge.map((rect, i) => ({
                id: i < file.pickups_bridge.length - 1 ? `pickup-${i + 1}` : "bridge",
                shape: rect,
            })),
            ...b.knobs.map((shape, i) => ({ id: `knob-${i + 1}`, shape })),
            { id: "switch", shape: b.switch },
            { id: "neck-pocket", shape: b.neck },
        ]
        : [];
    cache.set(body, hardware);
    return hardware;
}

// Does the segment a-b pass through the rectangle's interior? A segment that
// only touches an edge (the neck wall lying on the pocket's side) does not.
function segmentCrossesInterior(a: Point2, b: Point2, r: Rect): boolean {
    const eps = 1e-6;
    const x0 = r[0] + eps, z0 = r[1] + eps, x1 = r[2] - eps, z1 = r[3] - eps;
    const dx = b[0] - a[0], dz = b[1] - a[1];
    let t0 = 0, t1 = 1;
    // Liang-Barsky: keep the parameters where p * t <= q holds.
    const clip = (p: number, q: number): boolean => {
        if (p === 0) return q >= 0;
        const t = q / p;
        if (p < 0) {
            if (t > t1) return false;
            if (t > t0) t0 = t;
        } else {
            if (t < t0) return false;
            if (t < t1) t1 = t;
        }
        return true;
    };
    return clip(-dx, a[0] - x0) && clip(dx, x1 - a[0]) && clip(-dz, a[1] - z0) && clip(dz, z1 - a[1]) && t1 - t0 > 1e-9;
}

// Ray casting on the closed polygon through the control points.
function insidePolygon(p: Point2, pts: readonly Point2[]): boolean {
    let inside = false;
    for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
        const a = pts[i], b = pts[j];
        if ((a[1] > p[1]) !== (b[1] > p[1]) && p[0] < ((b[0] - a[0]) * (p[1] - a[1])) / (b[1] - a[1]) + a[0]) inside = !inside;
    }
    return inside;
}

// Distance from a point to the segment a-b.
function distanceToSegment(p: Point2, a: Point2, b: Point2): number {
    const dx = b[0] - a[0], dz = b[1] - a[1];
    const len2 = dx * dx + dz * dz;
    const t = len2 > 0 ? Math.max(0, Math.min(1, ((p[0] - a[0]) * dx + (p[1] - a[1]) * dz) / len2)) : 0;
    return Math.hypot(a[0] + dx * t - p[0], a[1] + dz * t - p[1]);
}

// zoneCovered says whether the closed outline contains the shape in full.
// For a rectangle, no outline edge may pass through its interior; for a circle,
// no edge may come within its radius. Either way the shape then lies wholly
// inside or wholly outside, and its centre decides which.
export function zoneCovered(points: readonly Point2[], shape: Shape): boolean {
    const n = points.length;
    if (n < 3) return false;
    if ("circle" in shape) {
        const [cx, cz, r] = shape.circle;
        for (let i = 0; i < n; i++) {
            if (distanceToSegment([cx, cz], points[i], points[(i + 1) % n]) < r) return false;
        }
        return insidePolygon([cx, cz], points);
    }
    for (let i = 0; i < n; i++) {
        if (segmentCrossesInterior(points[i], points[(i + 1) % n], shape)) return false;
    }
    const centre: Point2 = [(shape[0] + shape[2]) / 2, (shape[1] + shape[3]) / 2];
    return insidePolygon(centre, points);
}

// zoneViolation is the first zone the outline does not contain, or null when
// the outline holds every zone. `points` are the outline's control points,
// the same polygon the self-intersection check reads.
export function zoneViolation(points: readonly Point2[], zs: readonly KeepoutZone[] | undefined): KeepoutZone | null {
    if (!zs) return null;
    for (const z of zs) {
        if (!zoneCovered(points, z.shape)) return z;
    }
    return null;
}
