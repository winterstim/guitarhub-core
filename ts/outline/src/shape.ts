// The body outline in the editor's frame and the editing operations on it.
// Pure 2D maths with no rendering dependency, shared by the web editor.

import { clampPoint, type Bounds } from "./limits";
import { zoneViolation, type KeepoutZone } from "./keepout";

// A body is a closed outline in the guitar's XZ plane (X along the neck,
// Z across the body, units in centimetres, the same frame the hardware
// assets sit in) plus a thickness and an edge radius. Everything else
// about the body's shape is derived from these, so a new shape is data,
// never an asset.
export type Point2 = readonly [x: number, z: number];

export type BodyOutline = {
    // Control points of a closed smooth curve, in order around the outline.
    points: readonly Point2[];
    // Full thickness, and the Y of the top face; the body extends downwards.
    thickness: number;
    top: number;
    // Radius of the rounded edge on both faces.
    edge: number;
};

// Samples per control point: enough that the curve reads as smooth at the

// Checks if a point falls within the neck pocket region where the neck mesh enters the body.
export function isNeckPocketPoint(p: Point2, target?: 'body' | 'headstock' | string): boolean {
    if (target && target !== 'body') return false;
    return p[0] >= -15.5 && Math.abs(p[1]) <= 3.6;
}

function ccw(a: Point2, b: Point2, c: Point2): number {
    return (b[0] - a[0]) * (c[1] - a[1]) - (b[1] - a[1]) * (c[0] - a[0]);
}

function onSegment(p: Point2, a: Point2, b: Point2): boolean {
    const eps = 1e-9;
    return (
        p[0] >= Math.min(a[0], b[0]) - eps &&
        p[0] <= Math.max(a[0], b[0]) + eps &&
        p[1] >= Math.min(a[1], b[1]) - eps &&
        p[1] <= Math.max(a[1], b[1]) + eps
    );
}

function segmentsIntersect(a: Point2, b: Point2, c: Point2, d: Point2): boolean {
    const d1 = ccw(a, b, c);
    const d2 = ccw(a, b, d);
    const d3 = ccw(c, d, a);
    const d4 = ccw(c, d, b);

    const eps = 1e-9;
    if (
        ((d1 > eps && d2 < -eps) || (d1 < -eps && d2 > eps)) &&
        ((d3 > eps && d4 < -eps) || (d3 < -eps && d4 > eps))
    ) {
        return true;
    }

    if (Math.abs(d1) <= eps && onSegment(c, a, b)) return true;
    if (Math.abs(d2) <= eps && onSegment(d, a, b)) return true;
    if (Math.abs(d3) <= eps && onSegment(a, c, d)) return true;
    if (Math.abs(d4) <= eps && onSegment(b, c, d)) return true;

    return false;
}

// Checks if non-adjacent segments of a closed polygon intersect each other.
export function hasSelfIntersection(points: readonly Point2[]): boolean {
    const n = points.length;
    if (n < 4) return false;

    for (let i = 0; i < n; i++) {
        const a = points[i];
        const b = points[(i + 1) % n];
        for (let j = i + 1; j < n; j++) {
            if (j === i + 1 || (i === 0 && j === n - 1)) continue;
            const c = points[j];
            const d = points[(j + 1) % n];
            if (segmentsIntersect(a, b, c, d)) {
                return true;
            }
        }
    }
    return false;
}

export type DeformOptions = {
    bounds: Bounds;
    softRadiusCm?: number;
    mirror?: boolean;
    lockNeckPocket?: boolean;
    // Hardware zones the outline must keep whole (see keepout.ts). A move
    // that leaves any of them uncovered is refused like a self-intersection.
    keepouts?: readonly KeepoutZone[];
};

// Smoothly moves an active point and its neighbors along the contour with soft falloff,
// optional neck-pocket locking, left/right symmetry mirroring, and self-intersection prevention.
// A refused move returns the points unchanged; see dragOutlineToward for drags.
export function deformOutline(
    points: readonly Point2[],
    activeIndex: number,
    targetPoint: Point2,
    opts: DeformOptions
): Point2[] {
    return shapeOutline(points, activeIndex, targetPoint, opts) ?? points.slice();
}

// shapeOutline is deformOutline's step: the moved points, or null when the
// move is refused (a locked handle, a result that self-intersects, or one that
// cuts a keep-out zone).
function shapeOutline(
    points: readonly Point2[],
    activeIndex: number,
    targetPoint: Point2,
    opts: DeformOptions
): Point2[] | null {
    const n = points.length;
    if (activeIndex < 0 || activeIndex >= n) return null;

    const lockNeck = opts.lockNeckPocket ?? false;
    if (lockNeck && isNeckPocketPoint(points[activeIndex], 'body')) {
        return null;
    }

    const currentActive = points[activeIndex];
    const dx = targetPoint[0] - currentActive[0];
    const dz = targetPoint[1] - currentActive[1];
    if (Math.abs(dx) < 1e-9 && Math.abs(dz) < 1e-9) {
        return points.slice();
    }

    const softRadius = opts.softRadiusCm ?? 7;

    const computeWeights = (srcIdx: number): number[] => {
        const weights = new Array<number>(n).fill(0);
        if (softRadius <= 0) {
            weights[srcIdx] = 1;
            return weights;
        }

        const distFwd = new Array<number>(n).fill(Infinity);
        distFwd[srcIdx] = 0;
        let accFwd = 0;
        for (let k = 1; k < n; k++) {
            const curr = (srcIdx + k) % n;
            const prev = (srcIdx + k - 1) % n;
            const segLen = Math.hypot(points[curr][0] - points[prev][0], points[curr][1] - points[prev][1]);
            accFwd += segLen;
            distFwd[curr] = accFwd;
        }

        const distBwd = new Array<number>(n).fill(Infinity);
        distBwd[srcIdx] = 0;
        let accBwd = 0;
        for (let k = 1; k < n; k++) {
            const curr = (srcIdx - k + n) % n;
            const prev = (srcIdx - k + 1 + n) % n;
            const segLen = Math.hypot(points[curr][0] - points[prev][0], points[curr][1] - points[prev][1]);
            accBwd += segLen;
            distBwd[curr] = accBwd;
        }

        for (let i = 0; i < n; i++) {
            const d = Math.min(distFwd[i], distBwd[i]);
            if (d <= softRadius) {
                weights[i] = 0.5 * (1 + Math.cos((Math.PI * d) / softRadius));
            }
        }
        return weights;
    };

    const activeWeights = computeWeights(activeIndex);

    let mirrorWeights: number[] | null = null;
    let mirrorIdx = -1;
    if (opts.mirror) {
        const symTarget: Point2 = [currentActive[0], -currentActive[1]];
        let bestDist = Infinity;
        for (let i = 0; i < n; i++) {
            if (i === activeIndex && Math.abs(currentActive[1]) > 0.5) {
                continue;
            }
            const d = Math.hypot(points[i][0] - symTarget[0], points[i][1] - symTarget[1]);
            if (d < bestDist) {
                bestDist = d;
                mirrorIdx = i;
            }
        }
        if (mirrorIdx >= 0 && mirrorIdx !== activeIndex) {
            mirrorWeights = computeWeights(mirrorIdx);
        }
    }

    const next: Point2[] = [];
    for (let i = 0; i < n; i++) {
        if (lockNeck && isNeckPocketPoint(points[i], 'body')) {
            next.push(points[i]);
            continue;
        }

        const wAct = activeWeights[i];
        const wMir = mirrorWeights ? mirrorWeights[i] : 0;

        const totalDx = wAct * dx + wMir * dx;
        const totalDz = wAct * dz + wMir * (-dz);

        const shifted: Point2 = [points[i][0] + totalDx, points[i][1] + totalDz];
        next.push(clampPoint(shifted, opts.bounds));
    }

    if (hasSelfIntersection(next)) {
        return null;
    }
    // A move that cuts across hardware is refused the same way.
    if (zoneViolation(next, opts.keepouts)) {
        return null;
    }

    return next;
}

// Bisection steps for the search for the furthest legal point along a drag.
const DRAG_SEARCH_STEPS = 8;

// dragOutlineToward is one drag frame. When the target is legal it is
// deformOutline. When it is not (a self-intersection, or a cut through a
// keep-out zone), the handle moves to
// the closest legal position instead of freezing: a bisection along the
// segment from the handle to the target finds the furthest legal point, then
// the remaining delta is slid along each axis and along the outline's tangent
// at the handle, each slide bisected the same way. The result that ends
// nearest the target wins. Work is bounded (at most ~33 outline checks) and
// deterministic, and every result is itself a legal outline. `points` must be
// the last legal outline of this drag.
export function dragOutlineToward(
    points: readonly Point2[],
    activeIndex: number,
    targetPoint: Point2,
    opts: DeformOptions
): Point2[] {
    // A move is legal when the outline holds and the handle lands outside the
    // neck pocket. The pocket is checked on where the handle goes, not only
    // where it starts: a handle that stepped into the pocket would be locked
    // there and the drag would freeze.
    const legalStep = (base: readonly Point2[], target: Point2): Point2[] | null => {
        const r = shapeOutline(base, activeIndex, target, opts);
        if (!r) return null;
        if (opts.lockNeckPocket && isNeckPocketPoint(r[activeIndex], 'body')) return null;
        return r;
    };

    const direct = legalStep(points, targetPoint);
    if (direct) return direct;
    if (activeIndex < 0 || activeIndex >= points.length) return points.slice();

    const distToTarget = (p: readonly Point2[]) => Math.hypot(p[activeIndex][0] - targetPoint[0], p[activeIndex][1] - targetPoint[1]);

    // Furthest legal point from `base` along `dir`, as a legal outline
    // (or null when even the first step is illegal).
    const furthestAlong = (base: readonly Point2[], dir: Point2): Point2[] | null => {
        const from = base[activeIndex];
        let lo = 0, hi = 1;
        let found: Point2[] | null = null;
        for (let k = 0; k < DRAG_SEARCH_STEPS; k++) {
            const mid = (lo + hi) / 2;
            const r = legalStep(base, [from[0] + dir[0] * mid, from[1] + dir[1] * mid]);
            if (r) { lo = mid; found = r; } else { hi = mid; }
        }
        return found;
    };

    // Stage 1: along the segment from the last legal position to the target.
    const from = points[activeIndex];
    const segment: Point2 = [targetPoint[0] - from[0], targetPoint[1] - from[1]];
    let best = furthestAlong(points, segment) ?? points.slice();
    let bestDist = distToTarget(best);

    // Stage 2: slide the remaining delta. The outline's tangent at the handle
    // (from its neighbours) is the edge the handle is pressed against.
    const n = points.length;
    const prev = points[(activeIndex - 1 + n) % n];
    const next = points[(activeIndex + 1) % n];
    let tx = next[0] - prev[0], tz = next[1] - prev[1];
    const tLen = Math.hypot(tx, tz);
    if (tLen > 1e-9) { tx /= tLen; tz /= tLen; }
    const remX = targetPoint[0] - best[activeIndex][0];
    const remZ = targetPoint[1] - best[activeIndex][1];
    const along = tLen > 1e-9 ? remX * tx + remZ * tz : 0;
    const slides: Point2[] = [
        [remX, 0],
        [0, remZ],
        [along * tx, along * tz],
    ];
    for (const slide of slides) {
        if (Math.hypot(slide[0], slide[1]) < 1e-9) continue;
        const r = furthestAlong(best, slide);
        if (!r) continue;
        const d = distToTarget(r);
        if (d < bestDist - 1e-9) {
            best = r;
            bestDist = d;
        }
    }

    return best;
}
