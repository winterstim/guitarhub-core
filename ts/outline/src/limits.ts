import type { Point2 } from "./shape";

// Where a dragged point may go, in the guitar's frame. The boxes are
// generous, a body twice as wide as a Strat still fits, but a point
// cannot be thrown to the far side of the scene or into the neck.
export type Bounds = { minX: number; maxX: number; minZ: number; maxZ: number };

// The body ends before the neck pocket's mouth and never reaches past
// where a long-scale bridge would hang.
export const bodyBounds: Bounds = { minX: -60, maxX: -1, minZ: -26, maxZ: 26 };

// The headstock lives beyond the nut; its points are stored relative to
// the default nut position, which is what these numbers are in.
export const headstockBounds: Bounds = { minX: 30.5, maxX: 56, minZ: -10, maxZ: 10 };

export function clampPoint([x, z]: Point2, b: Bounds): Point2 {
    return [Math.min(b.maxX, Math.max(b.minX, x)), Math.min(b.maxZ, Math.max(b.minZ, z))];
}

export function clampPoints(points: readonly Point2[], b: Bounds): Point2[] {
    return points.map((p) => clampPoint(p, b));
}
