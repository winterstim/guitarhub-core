import { describe, expect, it } from "vitest";
import { keepoutZones, zoneCovered, zoneViolation, type KeepoutZone, type Shape } from "./keepout";
import { dragOutlineToward, hasSelfIntersection, deformOutline, type Point2 } from "./shape";
import { bodyOutlines } from "./outlines";
import { bodyBounds } from "./limits";
import vectors from "../../../spec/keepout-vectors.json";

const BODIES = ["st", "te", "lp", "ex", "v"];

// Distance from a point to a shape: 0 on its edge, negative inside it.
function signedGap(p: Point2, shape: Shape): number {
    if ("circle" in shape) {
        const [cx, cz, r] = shape.circle;
        return Math.hypot(p[0] - cx, p[1] - cz) - r;
    }
    const [x0, z0, x1, z1] = shape;
    const outside = Math.hypot(Math.max(x0 - p[0], 0, p[0] - x1), Math.max(z0 - p[1], 0, p[1] - z1));
    if (outside > 0) return outside;
    return -Math.min(p[0] - x0, x1 - p[0], p[1] - z0, z1 - p[1]);
}

const centreOf = (shape: Shape): Point2 =>
    "circle" in shape ? [shape.circle[0], shape.circle[1]] : [(shape[0] + shape[2]) / 2, (shape[1] + shape[3]) / 2];

describe("hardware keep-out zones", () => {
    // The factory bodies must already hold their hardware, or the editor
    // would start every drag from an illegal shape.
    it.each(BODIES)("the %s preset outline covers every zone", (body) => {
        const zones = keepoutZones(body);
        expect(zones.length).toBeGreaterThan(0);
        expect(zoneViolation(bodyOutlines[body].points, zones)).toBeNull();
    });

    it("gives every body its pickups, bridge, knobs, switch and neck pocket", () => {
        for (const body of BODIES) {
            const ids = keepoutZones(body).map((z) => z.id);
            expect(ids).toEqual(expect.arrayContaining(["pickup-1", "pickup-2", "pickup-3", "bridge", "switch", "neck-pocket"]));
            expect(ids.filter((id) => id.startsWith("knob-")).length).toBeGreaterThanOrEqual(3);
        }
    });

    it("has no zones for a body without a layout", () => {
        expect(keepoutZones("nope")).toEqual([]);
    });

    // Each zone in turn: a point brush moves one handle of a square straight
    // at the zone's centre, in small steps. Every step must leave the zone
    // covered, the handle must stop short of the zone (never inside it), and
    // it must end nearer the zone than it began.
    it.each(keepoutZones("st").map((z) => [z.id, z] as const))("a handle dragged into the %s zone stops at its edge", (_, zone: KeepoutZone) => {
        const square: Point2[] = [[-60, -20], [-2, -20], [-2, 20], [-60, 20]];
        const handle = 2;
        const opts = { bounds: bodyBounds, softRadiusCm: 0, lockNeckPocket: false, keepouts: [zone] };
        const start = square[handle];
        const target = centreOf(zone.shape);
        let current: Point2[] = square.slice();
        const steps = 60;
        for (let k = 1; k <= steps; k++) {
            const p: Point2 = [start[0] + ((target[0] - start[0]) * k) / steps, start[1] + ((target[1] - start[1]) * k) / steps];
            current = dragOutlineToward(current, handle, p, opts);
            expect(zoneViolation(current, [zone]), `${zone.id} at step ${k}`).toBeNull();
            expect(hasSelfIntersection(current)).toBe(false);
        }
        const end = current[handle];
        expect(signedGap(end, zone.shape), `${zone.id}: handle must not end inside the zone`).toBeGreaterThanOrEqual(-1e-6);
        expect(signedGap(end, zone.shape), `${zone.id}: handle stops at the zone edge`).toBeLessThan(signedGap(start, zone.shape));
    });

    it("refuses a single move into a zone and keeps the outline unchanged", () => {
        const zone = keepoutZones("st").find((z) => z.id === "pickup-1")!;
        const square: Point2[] = [[-60, -20], [-2, -20], [-2, 20], [-60, 20]];
        const moved = deformOutline(square, 2, centreOf(zone.shape), {
            bounds: bodyBounds, softRadiusCm: 0, keepouts: [zone],
        });
        expect(moved).toEqual(square);
    });

    it.each(vectors.cases)("$name", (c) => {
        const zones = keepoutZones(c.body);
        const points = c.points as unknown as Point2[];
        const legal = !hasSelfIntersection(points) && zoneViolation(points, zones) === null;
        expect(legal).toBe(c.legal);
        const violated = zones.filter((z) => !zoneCovered(points, z.shape)).map((z) => z.id);
        for (const id of c.zones) expect(violated).toContain(id);
    });
});
