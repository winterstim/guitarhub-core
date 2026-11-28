import { describe, expect, it } from "vitest";
import { deformOutline, dragOutlineToward, hasSelfIntersection, isNeckPocketPoint, type Point2 } from "./shape";
import { bodyOutlines } from "./outlines";
import { bodyBounds } from "./limits";

describe("isNeckPocketPoint", () => {
    it("identifies points inside the neck pocket area for body", () => {
        expect(isNeckPocketPoint([-8.8, 2.3], "body")).toBe(true);
        expect(isNeckPocketPoint([-15.5, 0], "body")).toBe(true);
        expect(isNeckPocketPoint([-10, -3.5], "body")).toBe(true);
        expect(isNeckPocketPoint([-10, 0])).toBe(true);
    });

    it("rejects points outside the neck pocket boundaries", () => {
        expect(isNeckPocketPoint([-16, 0], "body")).toBe(false);
        expect(isNeckPocketPoint([-10, 4.0], "body")).toBe(false);
        expect(isNeckPocketPoint([-10, -3.8], "body")).toBe(false);
    });

    it("always returns false for headstock target", () => {
        expect(isNeckPocketPoint([-8.8, 2.3], "headstock")).toBe(false);
        expect(isNeckPocketPoint([40, 0], "headstock")).toBe(false);
    });
});

describe("hasSelfIntersection", () => {
    it("returns false for valid non-intersecting polygons", () => {
        const square: Point2[] = [[0, 0], [10, 0], [10, 10], [0, 10]];
        expect(hasSelfIntersection(square)).toBe(false);

        for (const outline of Object.values(bodyOutlines)) {
            expect(hasSelfIntersection(outline.points)).toBe(false);
        }
    });

    it("detects crossing edges (bowtie/figure-8)", () => {
        const bowtie: Point2[] = [[0, 0], [10, 10], [0, 10], [10, 0]];
        expect(hasSelfIntersection(bowtie)).toBe(true);
    });

    it("returns false for less than 4 points", () => {
        const triangle: Point2[] = [[0, 0], [5, 0], [2, 4]];
        expect(hasSelfIntersection(triangle)).toBe(false);
    });
});

describe("deformOutline", () => {
    const boxPolygon: Point2[] = [
        [-30, -10],
        [-25, -10],
        [-20, -10],
        [-15, -10],
        [-10, -10],
        [-10, 0],
        [-10, 10],
        [-15, 10],
        [-20, 10],
        [-25, 10],
        [-30, 10],
        [-30, 0],
    ];

    it("moves the active point and its neighbors with cosine falloff (smooth mode)", () => {
        const activeIdx = 2; // [-20, -10]
        const target: Point2 = [-20, -14];
        const next = deformOutline(boxPolygon, activeIdx, target, {
            bounds: bodyBounds,
            softRadiusCm: 7,
        });

        // Active point gets full delta (-4 on Z)
        expect(next[activeIdx][0]).toBeCloseTo(-20, 1);
        expect(next[activeIdx][1]).toBeCloseTo(-14, 1);

        // Immediate neighbors are 5 cm away along the contour, which is < 7 cm, so they move partially
        expect(next[1][1]).toBeLessThan(-10);
        expect(next[1][1]).toBeGreaterThan(-14);
        expect(next[3][1]).toBeLessThan(-10);
        expect(next[3][1]).toBeGreaterThan(-14);

        // Far points (e.g. index 6: [-10, 10]) stay untouched
        expect(next[6]).toEqual(boxPolygon[6]);
    });

    it("moves only the active point when softRadiusCm is 0 (point mode)", () => {
        const activeIdx = 2;
        const target: Point2 = [-20, -14];
        const next = deformOutline(boxPolygon, activeIdx, target, {
            bounds: bodyBounds,
            softRadiusCm: 0,
        });

        expect(next[activeIdx]).toEqual([-20, -14]);
        expect(next[1]).toEqual(boxPolygon[1]);
        expect(next[3]).toEqual(boxPolygon[3]);
    });

    it("locks neck pocket points when lockNeckPocket is true", () => {
        // Strat points around neck pocket
        const strat = bodyOutlines.st.points;
        const pocketIdx = strat.findIndex((p) => isNeckPocketPoint(p, "body"));
        expect(pocketIdx).toBeGreaterThanOrEqual(0);

        // Attempting to move a locked neck pocket point does nothing
        const lockedAttempt = deformOutline(strat, pocketIdx, [0, 0], {
            bounds: bodyBounds,
            lockNeckPocket: true,
        });
        expect(lockedAttempt).toEqual(strat);

        // Moving an adjacent point does not move points inside the neck pocket
        const nonPocketIdx = (pocketIdx + 3) % strat.length;
        const result = deformOutline(strat, nonPocketIdx, [strat[nonPocketIdx][0] - 2, strat[nonPocketIdx][1] - 2], {
            bounds: bodyBounds,
            softRadiusCm: 15,
            lockNeckPocket: true,
        });
        expect(result[pocketIdx]).toEqual(strat[pocketIdx]);
    });

    it("applies symmetric deformation across Z when mirror is true", () => {
        // Symmetric polygon with points on both -Z and +Z
        const symPolygon: Point2[] = [
            [-30, 0],
            [-25, -10],
            [-20, 0],
            [-25, 10],
        ];
        // Move [-25, -10] (index 1) to [-25, -15] (delta [0, -5])
        const next = deformOutline(symPolygon, 1, [-25, -15], {
            bounds: bodyBounds,
            softRadiusCm: 2,
            mirror: true,
        });
        expect(next[1][1]).toBeCloseTo(-15, 1);
        // The mirror point across Z is index 3 [-25, 10], which should move by [0, +5] to [-25, 15]
        expect(next[3][1]).toBeCloseTo(15, 1);
    });

    it("prevents self-intersection by reverting to original points", () => {
        const square: Point2[] = [[-20, -5], [-10, -5], [-10, 5], [-20, 5]];
        // Dragging [-20, -5] (index 0) all the way across to [-5, 0] causes edges to cross
        const next = deformOutline(square, 0, [-5, 0], {
            bounds: bodyBounds,
            softRadiusCm: 0,
        });
        expect(next).toEqual(square);
    });
});

// A drag as the editor runs it: every frame's target is applied to the last
// legal outline, and the handle is only ever where a legal outline put it.
describe("dragOutlineToward", () => {
    const explorer = bodyOutlines.ex.points.map(([x, z]) => [x, z] as Point2);
    const opts = { bounds: bodyBounds, lockNeckPocket: true, softRadiusCm: 7 };
    // The handle nearest the repro's (-12.76, 4.45), on the Explorer outline.
    const handle = explorer.reduce((best, p, i) => (Math.hypot(p[0] + 12.76, p[1] - 4.45) < Math.hypot(explorer[best][0] + 12.76, explorer[best][1] - 4.45) ? i : best), 0);
    const steps = 60;
    const pathTo = (from: Point2, to: Point2, k: number): Point2 => [from[0] + ((to[0] - from[0]) * k) / steps, from[1] + ((to[1] - from[1]) * k) / steps];
    const handleOf = (p: readonly Point2[]) => p[handle];
    const dist = (a: Point2, b: Point2) => Math.hypot(a[0] - b[0], a[1] - b[1]);

    it("moves the Explorer handle closer to the target than the freezing drag did", () => {
        // The target lies across the body from the handle; the old drag froze
        // partway, the repro's symptom.
        const target: Point2 = [-12, -12];
        const start = handleOf(explorer);
        let frozen = explorer;
        let moved = explorer;
        for (let k = 1; k <= steps; k++) {
            const t = pathTo(start, target, k);
            frozen = deformOutline(frozen, handle, t, opts);
            moved = dragOutlineToward(moved, handle, t, opts);
            expect(hasSelfIntersection(moved), `step ${k}`).toBe(false);
        }
        expect(dist(handleOf(moved), target)).toBeLessThan(dist(handleOf(frozen), target) - 5);
        // The new drag keeps going: it ends well away from where the old one froze.
        expect(dist(handleOf(moved), handleOf(frozen))).toBeGreaterThan(5);
    });

    it("never yields a self-intersecting outline on a sweep of targets", () => {
        const start = handleOf(explorer);
        for (let x = -12; x >= -40; x -= 4) {
            for (let z = -12; z <= 12; z += 4) {
                let current = explorer;
                for (let k = 1; k <= steps; k++) {
                    current = dragOutlineToward(current, handle, pathTo(start, [x, z], k), opts);
                    expect(hasSelfIntersection(current), `target ${x},${z} step ${k}`).toBe(false);
                }
            }
        }
    });

    it("stops the handle at the neck pocket's edge instead of letting it into the pocket", () => {
        let current = explorer;
        const start = handleOf(explorer);
        for (let k = 1; k <= steps; k++) current = dragOutlineToward(current, handle, pathTo(start, [-12.76, 0], k), opts);
        const end = handleOf(current);
        expect(isNeckPocketPoint(end, "body")).toBe(false);
        expect(Math.abs(end[1])).toBeGreaterThan(3.5);
    });

    it("is the same as deformOutline when the target is legal", () => {
        const target: Point2 = [explorer[handle][0] - 1, explorer[handle][1] - 0.5];
        expect(dragOutlineToward(explorer, handle, target, opts)).toEqual(deformOutline(explorer, handle, target, opts));
    });

    it("is deterministic for the same inputs", () => {
        const target: Point2 = [-12, -12];
        expect(dragOutlineToward(explorer, handle, target, opts)).toEqual(dragOutlineToward(explorer, handle, target, opts));
    });
});
