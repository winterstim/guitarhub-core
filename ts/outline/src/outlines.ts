import type { BodyOutline, Point2 } from "./shape";

// The two shapes that used to be assets, traced from the silhouettes of
// those assets so the switch is invisible. Thickness and top face match
// the meshes they replace (4.5 cm from y 1.3 down to -3.2). The neck
// pocket end sits at x -8.8, z +-2.5, where the neck mesh enters.
const strat: BodyOutline = {
    thickness: 4.5, top: 1.3, edge: 0.6,
    points: [
        [-48.6, -4.7], [-48.1, -8.4], [-46.1, -12.7], [-43.8, -14.9], [-40.6, -16.2], [-36.8, -16.2],
        [-33.3, -15.4], [-23.3, -11.4], [-19.8, -11.4], [-10.3, -14.2], [-6.1, -13.9], [-3.8, -12.9],
        [-2.8, -11.7], [-3.1, -10.2], [-7.6, -9.4], [-8.6, -8.9], [-10.6, -6.4], [-10.6, -4.2],
        [-8.8, -2.7], [-8.8, 2.3], [-14.1, 2.6], [-15.1, 3.8], [-15.3, 6.3], [-14.8, 7.8],
        [-13.3, 9.3], [-10.1, 10.1], [-9.1, 11.1], [-9.1, 11.8], [-10.1, 13.1], [-12.3, 13.8],
        [-16.1, 13.6], [-21.1, 11.6], [-24.3, 11.3], [-32.8, 15.1], [-36.8, 16.1], [-40.8, 16.1],
        [-43.6, 15.1], [-45.8, 13.3], [-47.8, 9.8], [-48.6, 6.3],
    ],
};

const tele: BodyOutline = {
    thickness: 4.45, top: 1.3, edge: 0.4,
    points: [
        [-48.6, -4.6], [-47.9, -9.6], [-46.1, -12.8], [-44.1, -14.6], [-40.4, -16.1], [-37.1, -16.1],
        [-33.9, -15.3], [-24.4, -11.3], [-21.1, -11.6], [-16.1, -13.6], [-12.4, -13.8], [-10.1, -13.1],
        [-8.9, -11.8], [-8.4, -10.3], [-8.6, -7.6], [-10.4, -4.1], [-10.1, -3.1], [-8.6, -2.3],
        [-8.6, 2.4], [-13.6, 2.7], [-15.1, 3.4], [-15.9, 4.7], [-15.4, 6.9], [-13.9, 8.4],
        [-10.1, 9.7], [-9.1, 10.7], [-9.1, 12.2], [-9.6, 12.9], [-12.6, 13.9], [-16.9, 13.4],
        [-21.9, 11.4], [-24.9, 11.4], [-31.4, 14.4], [-35.9, 15.9], [-39.6, 16.2], [-43.6, 14.9],
        [-45.6, 13.4], [-47.9, 9.7], [-48.6, 4.4],
    ],
};

// The shapes drawn from the start as data, in the same frame: the neck
// pocket at x -8.8, z +-2.5, the bridge near x -35, the pickups between
// x -31 and -18, so the hardware sits where it does on the two above.
// Pairs of close points make the sharp tips the spline would otherwise
// round off.
// The drawn shapes, in the same frame as the two above: the neck end at
// x -8.8, the bridge near x -35, the pickups between x -31 and -18. Their
// proportions were measured off front-view plans, then drawn clean: the
// Single Cut as a few smooth points, the X-Style and V-Style as straight
// edges with rounded corners, since a curve through traced points carries
// the trace's ripples onto the edge.
// Sampled from the curves of a 1:1 vector plan of the 1958-60 single-cut
// (John Catto, rev. 10), placed by its pickups: their midpoint at x -24.7,
// which puts the plan's bridge studs at x -34.2 and its neck end at -9.
const lesPaul: BodyOutline = {
    thickness: 5.0, top: 1.3, edge: 0.5,
    points: [
        [-10.5, 2.7], [-12.2, 2.8], [-13.2, 2.9], [-14.4, 3.2], [-15.3, 3.9], [-16.0, 5.0],
        [-16.1, 7.0], [-15.7, 8.0], [-14.3, 9.3], [-13.5, 10.0], [-13.6, 10.8], [-14.6, 11.4],
        [-15.6, 11.6], [-16.8, 11.5], [-17.8, 11.3], [-19.1, 10.8], [-20.0, 10.4], [-21.0, 9.9],
        [-22.6, 9.3], [-24.5, 9.0], [-25.2, 9.2], [-26.3, 9.8], [-27.1, 10.5], [-28.3, 11.5],
        [-29.3, 12.4], [-29.9, 12.9], [-30.9, 13.7], [-32.3, 14.7], [-33.9, 15.5], [-35.3, 16.0],
        [-36.4, 16.3], [-37.5, 16.5], [-38.8, 16.6], [-40.6, 16.5], [-42.1, 16.3], [-43.5, 15.9],
        [-44.7, 15.4], [-45.8, 14.9], [-46.8, 14.2], [-47.9, 13.3], [-49.3, 11.8], [-50.5, 10.2],
        [-51.2, 8.8], [-51.7, 7.7], [-52.1, 6.5], [-52.4, 5.0], [-52.7, 3.5], [-52.8, 2.3],
        [-52.8, 1.3], [-52.8, -0.2], [-52.8, -1.5], [-52.7, -2.7], [-52.6, -3.8], [-52.4, -5.2],
        [-52.2, -6.4], [-51.8, -7.7], [-51.2, -9.0], [-50.5, -10.2], [-49.8, -11.3], [-48.4, -12.9],
        [-47.1, -14.0], [-46.3, -14.6], [-45.6, -14.9], [-44.3, -15.5], [-42.6, -16.1], [-40.6, -16.4],
        [-38.7, -16.5], [-37.2, -16.4], [-35.9, -16.1], [-34.9, -15.9], [-33.3, -15.2], [-31.8, -14.3],
        [-31.0, -13.8], [-30.4, -13.3], [-29.2, -12.4], [-28.3, -11.6], [-27.1, -10.6], [-25.9, -9.8],
        [-24.7, -9.4], [-23.3, -9.5], [-22.2, -9.8], [-20.8, -10.4], [-19.1, -11.2], [-17.8, -11.7],
        [-16.5, -11.9], [-15.3, -11.9], [-14.3, -11.7], [-13.0, -11.2], [-11.9, -10.3], [-10.9, -9.3],
        [-10.0, -7.5], [-9.5, -6.1], [-9.2, -4.5], [-9.1, -3.3], [-9.0, -2.3], [-9.0, -0.3],
        [-9.0, 1.8], [-9.0, 2.7],
    ],
};

// A corner of a polygon and the radius it is rounded to.
type Corner = readonly [x: number, z: number, radius: number];

// rounded turns a polygon into points for the body spline: every edge
// sampled evenly, so the spline through collinear points stays straight,
// and every corner replaced by a short curve of the given radius.
function rounded(corners: readonly Corner[], step = 1.5): Point2[] {
    const n = corners.length;
    const out: Point2[] = [];
    const at = (i: number) => corners[(i + n) % n];
    // Where the rounding of corner i starts on the edge towards j.
    const cut = (i: number, j: number): Point2 => {
        const [x, z, r] = at(i), [jx, jz] = at(j);
        const len = Math.hypot(jx - x, jz - z);
        const d = Math.min(r, len / 2.5);
        return [x + ((jx - x) * d) / len, z + ((jz - z) * d) / len];
    };
    for (let i = 0; i < n; i++) {
        const [x, z] = at(i);
        const a = cut(i, i - 1), b = cut(i, i + 1);
        // The corner as a quadratic curve from one cut to the other; a sharp
        // corner is the point itself, once, as repeated points knot the spline.
        for (const t of at(i)[2] > 0 ? [0, 0.25, 0.5, 0.75] : [0]) {
            const u = 1 - t;
            out.push([u * u * a[0] + 2 * u * t * x + t * t * b[0], u * u * a[1] + 2 * u * t * z + t * t * b[1]]);
        }
        // The straight run to the next corner's cut.
        const e = cut(i + 1, i);
        const k = Math.max(1, Math.round(Math.hypot(e[0] - b[0], e[1] - b[1]) / step));
        for (let s = 1; s < k; s++) out.push([b[0] + ((e[0] - b[0]) * s) / k, b[1] + ((e[1] - b[1]) * s) / k]);
    }
    return out;
}

const explorer: BodyOutline = {
    thickness: 4.4, top: 1.3, edge: 0.3,
    // Corners measured off a top view of an EET FUK model, placed so the
    // fretboard ends where the model's does; the long bottom edge is a
    // gentle arc, so its corners carry wide radii.
    points: rounded([
        [-12.05, 3.2, 0], [-12.95, 4.4, 0.8], [-11.65, 6.6, 1.6], [-2.65, 18.0, 1.0], [-27.35, 10.6, 1.0],
        [-40.75, 16.4, 0.8], [-44.65, 10.9, 6], [-48.35, 3.0, 6], [-51.55, -5.8, 6], [-53.55, -14.0, 4],
        [-54.25, -19.8, 0.9], [-26.35, -6.6, 1.2], [-14.95, -8.4, 1.0], [-12.05, -3.2, 0],
    ]),
};

const flyingV: BodyOutline = {
    thickness: 4.4, top: 1.3, edge: 0.3,
    // Corners measured off a top view of a V model; the shoulders curve
    // into the neck.
    points: rounded([
        [-12.3, 2.9, 0], [-13.4, 4.2, 1.5], [-14.4, 6.1, 0.6], [-58.1, 21.9, 1.4], [-60.6, 19.4, 1.4],
        [-41.4, 0, 2.2], [-60.6, -19.4, 1.4], [-58.1, -21.9, 1.4], [-14.4, -6.1, 0.6], [-13.4, -4.2, 1.5],
        [-12.3, -2.9, 0],
    ]),
};

// Keyed by the same ids the catalogue uses.
export const bodyOutlines: Record<string, BodyOutline> = { st: strat, te: tele, lp: lesPaul, ex: explorer, v: flyingV };
