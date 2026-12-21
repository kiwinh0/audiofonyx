export type Point = Readonly<{ x: number; y: number }>;

export const welcomeLoopDuration = 10_400;
export const floorY = 199;
export const gaitStance = 0.62;
export const gaitStride = 38;
export const gaitDuration = 1_280;

const radians = (d: number) => (d * Math.PI) / 180;
const wrap = (n: number) => ((n % 1) + 1) % 1;
const clamp = (n: number) => Math.max(0, Math.min(1, n));
const mix = (a: number, b: number, t: number) => a + (b - a) * t;
const ease = (n: number) => {
	const t = clamp(n);
	return t * t * (3 - 2 * t);
};

export function point(x: number, y: number): Point {
	return { x, y };
}

export function rotate(p: Point, angle: number, origin = point(0, 0)): Point {
	const a = radians(angle);
	const x = p.x - origin.x;
	const y = p.y - origin.y;
	return point(
		origin.x + x * Math.cos(a) - y * Math.sin(a),
		origin.y + x * Math.sin(a) + y * Math.cos(a)
	);
}

export function translated(p: Point, x: number, y: number): Point {
	return point(p.x + x, p.y + y);
}

export function solveLimb(
	root: Point,
	requested: Point,
	upper: number,
	lower: number,
	bend: 1 | -1
) {
	const dx = requested.x - root.x;
	const dy = requested.y - root.y;
	const actual = Math.hypot(dx, dy) || 0.01;
	const d = Math.max(Math.abs(upper - lower) + 0.01, Math.min(upper + lower - 0.01, actual));
	const u = point(dx / actual, dy / actual);
	const along = (upper * upper - lower * lower + d * d) / (2 * d);
	const offset = Math.sqrt(Math.max(0, upper * upper - along * along)) * bend;
	return {
		joint: point(root.x + u.x * along + u.y * offset, root.y + u.y * along - u.x * offset),
		end: point(root.x + u.x * d, root.y + u.y * d)
	};
}

const c = (p: Point) => `${p.x.toFixed(2)} ${p.y.toFixed(2)}`;

export function limbShape(
	a: Point,
	b: Point,
	d: Point,
	widths: readonly [number, number, number]
): string {
	const norm = (p: Point, q: Point) => {
		const length = Math.hypot(q.x - p.x, q.y - p.y) || 1;
		return point((q.y - p.y) / length, (p.x - q.x) / length);
	};
	const n1 = norm(a, b),
		n2 = norm(b, d);
	const length = Math.hypot(n1.x + n2.x, n1.y + n2.y) || 1;
	const joint = point((n1.x + n2.x) / length, (n1.y + n2.y) / length);
	const off = (p: Point, n: Point, w: number) => point(p.x + n.x * w, p.y + n.y * w);
	return `M${c(off(a, n1, widths[0]))} L${c(off(b, joint, widths[1]))} L${c(off(d, n2, widths[2]))} L${c(off(d, n2, -widths[2]))} L${c(off(b, joint, -widths[1]))} L${c(off(a, n1, -widths[0]))}Z`;
}

// Fill beneath the jacket and expose only a continuous outer/cuff contour.
// Deliberately omit a proximal cap: the sleeve is cloth attached to the torso.
export function sleeveShape(
	a: Point,
	b: Point,
	d: Point,
	proximalOutline = 0.34,
	walkingShoulder?: Point,
	shoulderEdge: 'left' | 'right' = 'left'
) {
	const lerp = (p: Point, q: Point, t: number) => point(mix(p.x, q.x, t), mix(p.y, q.y, t));
	const norm = (p: Point, q: Point) => {
		const length = Math.hypot(q.x - p.x, q.y - p.y) || 1;
		return point((q.y - p.y) / length, (p.x - q.x) / length);
	};
	const n1 = norm(a, b),
		n2 = norm(b, d),
		size = Math.hypot(n1.x + n2.x, n1.y + n2.y) || 1;
	const joint = point((n1.x + n2.x) / size, (n1.y + n2.y) / size);
	const offset = (p: Point, n: Point, w: number) => point(p.x + n.x * w, p.y + n.y * w);
	const l0 = offset(a, n1, 5.2),
		l1 = offset(b, joint, 3.8),
		l2 = offset(d, n2, 2.4);
	const r0 = offset(a, n1, -5.2),
		r1 = offset(b, joint, -3.8),
		r2 = offset(d, n2, -2.4);
	const sides = `L${c(lerp(l0, l1, 0.83))} Q${c(l1)} ${c(lerp(l1, l2, 0.22))} L${c(l2)} L${c(r2)} L${c(lerp(r2, r1, 0.78))} Q${c(r1)} ${c(lerp(r1, r0, 0.17))}`;
	const leftAttach = lerp(l0, l1, proximalOutline),
		rightAttach = lerp(r0, r1, proximalOutline + 0.12);
	const outline = `M${c(leftAttach)} ${sides} L${c(rightAttach)}`;
	if (walkingShoulder) {
		// In right-facing quarter profile, the near sleeve flows out of the
		// visible side panel, so its shoulder meets the image-left edge.
		// Use a single cubic for the outer stroke and filled cloth.
		const reversed = shoulderEdge === 'right';
		const base = reversed ? r0 : l0,
			middle = reversed ? r1 : l1;
		const attach = reversed ? rightAttach : leftAttach;
		const tangentLength = Math.hypot(middle.x - base.x, middle.y - base.y) || 1;
		const handle = Math.max(
			1.7,
			Math.min(4.5, Math.hypot(attach.x - walkingShoulder.x, attach.y - walkingShoulder.y) * 0.45)
		);
		const startHandle = point(
			walkingShoulder.x + handle * (reversed ? -0.78 : 0.92),
			walkingShoulder.y + handle * (reversed ? 0.26 : 0.18)
		);
		const endHandle = point(
			attach.x - (handle * (middle.x - base.x)) / tangentLength,
			attach.y - (handle * (middle.y - base.y)) / tangentLength
		);
		const shoulder = `M${c(walkingShoulder)} C${c(startHandle)} ${c(endHandle)} ${c(attach)}`;
		const reversedSides = `L${c(lerp(r0, r1, 0.83))} Q${c(r1)} ${c(lerp(r1, r2, 0.22))} L${c(r2)} L${c(l2)} L${c(lerp(l2, l1, 0.78))} Q${c(l1)} ${c(lerp(l1, l0, 0.17))}`;
		return {
			fill: `${shoulder} ${reversed ? reversedSides : sides} L${c(reversed ? l0 : r0)} L${c(a)}Z`,
			outline,
			leftAttach,
			rightAttach,
			shoulder
		};
	}
	return {
		fill: `M${c(l0)} ${sides} L${c(r0)}Z`,
		outline,
		leftAttach,
		rightAttach,
		shoulder: undefined
	};
}

export function angleForDownward(a: Point, b: Point): number {
	return (Math.atan2(b.y - a.y, b.x - a.x) * 180) / Math.PI - 90;
}

// Rotates around the heel at landing and the inside toe at push-off. Keep
// that bearing near the floor; change pivot when pitch is zero so it cannot snap.
export function groundedShoe(baseX: number, pitch: number, lift = 0) {
	const bearing = point(pitch < 0 ? -4 : 12, 6);
	const rotatedBearing = rotate(bearing, pitch);
	return {
		ankle: point(baseX + bearing.x - rotatedBearing.x, floorY - rotatedBearing.y - lift),
		bearing: point(baseX + bearing.x, floorY - lift),
		pitch,
		lift
	};
}

export function walkingShoe(phase: number, center: number) {
	const p = wrap(phase);
	const stance = p < gaitStance;
	const swing = clamp((p - gaitStance) / (1 - gaitStance));
	const x = stance
		? mix(gaitStride / 2, -gaitStride / 2, p / gaitStance)
		: mix(-gaitStride / 2, gaitStride / 2, ease(swing));
	const pitch = stance
		? p < 0.13
			? mix(-11, 0, ease(p / 0.13))
			: mix(0, 16, ease((p - 0.43) / (gaitStance - 0.43)))
		: mix(16, -11, ease(swing));
	const lift = stance ? 0 : 11 * Math.sin(Math.PI * swing) ** 2;
	return { ...groundedShoe(center + x, pitch, lift), foreAft: x, stance };
}

export function welcomeFrame(elapsed: number) {
	const t = wrap(elapsed / welcomeLoopDuration);
	const activeMs = t * welcomeLoopDuration;
	const beat = (2 * Math.PI * activeMs) / 800; // exactly thirteen beats per loop
	const phase = (activeMs - 5400) / gaitDuration;
	const drift = ease((t - 0.53) / 0.38);
	const swing = Math.sin(2 * Math.PI * phase);
	const walkX = 171 + 11 * drift;
	const walkY = 140 - 2.4 * Math.abs(Math.sin(2 * Math.PI * phase));
	const centered = point(walkX, walkY);
	const twist = -4.4 * swing;
	const danceBeat = (2 * Math.PI * (activeMs - 2350)) / 1760;
	const sway = Math.sin(danceBeat);
	// The longer period and slight dwell at each end make a held shape,
	// rather than swapping the whole figure on every music beat.
	const held = Math.tanh(1.35 * sway) / Math.tanh(1.35);
	const danceHip = point(171 + 4.7 * held, 137 + 1.15 * Math.cos(danceBeat * 2 - 0.55));
	const danceTilt = -4.5 * Math.sin(danceBeat - 0.32);
	const torsoPoint = (value: Point, hip: Point, origin: Point, angle: number) =>
		translated(rotate(value, angle, origin), hip.x - origin.x, hip.y - origin.y);
	const seatPivot = point(162, 93);
	const seatCollar = point(161, 103.5);
	const dancePivot = torsoPoint(point(171, 75), danceHip, point(171, 137), danceTilt);
	const danceCollar = torsoPoint(point(171, 85), danceHip, point(171, 137), danceTilt);
	const walkPivot = torsoPoint(point(172, 75), centered, point(171, 140), twist);
	const walkCollar = torsoPoint(point(171, 86), centered, point(171, 140), twist);
	return {
		t,
		beat,
		phase,
		drift,
		danceBeat,
		danceHip,
		danceTilt,
		walkHip: centered,
		walkTilt: twist,
		// Each complete character has its own anatomical pivot. The stage
		// crossfades whole figures rather than moving a shared head between them.
		heads: {
			seated: { pivot: seatPivot, collar: seatCollar, angle: (5.2 * (1 - Math.cos(beat))) / 2 },
			dance: {
				pivot: dancePivot,
				collar: danceCollar,
				angle: danceTilt * 0.8 + 1.6 * Math.sin(danceBeat - 0.55)
			},
			walk: {
				pivot: walkPivot,
				collar: walkCollar,
				angle: twist * 0.78 + 1.1 * Math.sin(2 * Math.PI * phase - 0.36)
			}
		}
	};
}

export function pointText(p: Point) {
	return c(p);
}
