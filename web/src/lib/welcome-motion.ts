export type Point = Readonly<{ x: number; y: number }>;

export const welcomeLoopDuration = 16_000;
export const beatDuration = 800; // twenty beats in each loop
export const floorY = 199;
export const gaitStance = 0.62;
export const gaitStride = 38;
export const gaitDuration = 1_160;
/** How far the ground moves in one full step cycle, so that a planted foot never slides. */
export const gaitLength = gaitStride / gaitStance;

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
	const towards = (p: Point, q: Point, t: number) => point(mix(p.x, q.x, t), mix(p.y, q.y, t));
	// Cloth turns around the knee; it does not fold in a corner.
	const side = (from: Point, corner: Point, to: Point) =>
		`${c(from)} L${c(towards(from, corner, 0.78))} Q${c(corner)} ${c(towards(corner, to, 0.24))} L${c(to)}`;
	const [top, middle, bottom] = widths;
	return `M${side(off(a, n1, top), off(b, joint, middle), off(d, n2, bottom))} L${side(off(d, n2, -bottom), off(b, joint, -middle), off(a, n1, -top))}Z`;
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

/** Goes from 0 to 1 between two moments of the loop. */
const between = (ms: number, from: number, to: number) => ease((ms - from) / (to - from));
/** A push that starts and ends at rest. */
const push = (ms: number, from: number, to: number) =>
	Math.sin(Math.PI * clamp((ms - from) / (to - from))) ** 2;

const walkFrom = 9_300;
const walkTo = 14_700;
const walkRamp = 800;

/** Ground covered so far: it speeds up, keeps its pace and slows down to a stop. */
export function walkedDistance(ms: number): number {
	const speed = gaitLength / gaitDuration;
	const t = Math.max(0, Math.min(ms, walkTo) - walkFrom);
	const length = walkTo - walkFrom;
	const starting = Math.min(t, walkRamp);
	const stopping = Math.max(0, t - (length - walkRamp));
	return (
		speed *
		(starting ** 2 / (2 * walkRamp) + Math.max(0, t - walkRamp) - stopping ** 2 / (2 * walkRamp))
	);
}

type Pose = Readonly<{
	hip: Point;
	tilt: number;
	near: ReturnType<typeof groundedShoe>;
	far: ReturnType<typeof groundedShoe>;
	/** Hands, measured from their shoulder. */
	nearHand: Point;
	farHand: Point;
	nod: number;
}>;

function blend(poses: readonly (readonly [number, Pose])[]): Pose {
	const total = poses.reduce((sum, [weight]) => sum + weight, 0);
	const mean = (read: (pose: Pose) => number) =>
		poses.reduce((sum, [weight, pose]) => sum + weight * read(pose), 0) / total;
	const at = (read: (pose: Pose) => Point) =>
		point(
			mean((pose) => read(pose).x),
			mean((pose) => read(pose).y)
		);
	const shoe = (read: (pose: Pose) => ReturnType<typeof groundedShoe>) => ({
		ankle: at((pose) => read(pose).ankle),
		bearing: at((pose) => read(pose).bearing),
		pitch: mean((pose) => read(pose).pitch),
		lift: mean((pose) => read(pose).lift)
	});
	return {
		hip: at((pose) => pose.hip),
		tilt: mean((pose) => pose.tilt),
		near: shoe((pose) => pose.near),
		far: shoe((pose) => pose.far),
		nearHand: at((pose) => pose.nearHand),
		farHand: at((pose) => pose.farHand),
		nod: mean((pose) => pose.nod)
	};
}

/**
 * One character from beginning to end: listens on the chair, stands up, dances,
 * goes for a walk and sits down again. The poses are blended, never swapped.
 */
export function welcomeFrame(elapsed: number) {
	const t = wrap(elapsed / welcomeLoopDuration);
	const ms = t * welcomeLoopDuration;
	const beat = (2 * Math.PI * ms) / beatDuration;
	// Falls on the beat and recovers slowly, as a nod or a tapping foot does.
	const accent =
		Math.exp(-3.2 * wrap(ms / beatDuration)) * (1 - Math.exp(-26 * wrap(ms / beatDuration)));

	const sit = 1 - between(ms, 3_500, 4_650) + between(ms, 14_750, 15_850);
	const dance = between(ms, 4_500, 5_400) - between(ms, 8_700, 9_500);
	const walk = between(ms, walkFrom, walkFrom + walkRamp) - between(ms, walkTo - walkRamp, walkTo);
	const stand = Math.max(0, 1 - sit - dance - walk);
	const rising = push(ms, 3_350, 4_700);
	const lowering = push(ms, 14_650, 15_950);

	const breath = Math.sin((2 * Math.PI * ms) / 3_200);
	const seated: Pose = {
		hip: point(148, 157.5),
		tilt: 1.5 + 2 * accent + 0.6 * breath,
		near: groundedShoe(172, -15 * accent),
		far: groundedShoe(184, 0),
		nearHand: point(11, 32 + 0.8 * breath),
		farHand: point(20, 9 + 9 * accent),
		nod: 9 * accent
	};
	const standing: Pose = {
		hip: point(171, 135.5),
		tilt: 0.5 * breath,
		near: groundedShoe(166, 0),
		far: groundedShoe(177, 0),
		nearHand: point(4, 32),
		farHand: point(6, 31),
		nod: 3 * accent
	};

	const danceBeat = (Math.PI * ms) / beatDuration;
	const sway = Math.sin(danceBeat);
	// A short stay at each side makes a held shape instead of a pendulum.
	const held = Math.tanh(1.5 * sway) / Math.tanh(1.5);
	const late = Math.sin(danceBeat - 0.55);
	const dancing: Pose = {
		hip: point(173 + 5 * held, 137.5 + 3.4 * accent),
		tilt: -5.5 * Math.sin(danceBeat - 0.3),
		near: groundedShoe(158, 20 * Math.max(0, sway)),
		far: groundedShoe(188, 20 * Math.max(0, -sway)),
		nearHand: point(15 + 7 * late, 17 - 11 * late),
		farHand: point(17 - 7 * late, 13 + 11 * late),
		nod: 6 * accent - 4 * late
	};

	const distance = walkedDistance(ms);
	const phase = distance / gaitLength;
	const nearStep = walkingShoe(phase, 169);
	const farStep = walkingShoe(phase + 0.5, 173);
	const stride = 2 * Math.PI * phase;
	const armSwing = (foreAft: number) => {
		const forward = -foreAft / (gaitStride / 2);
		// The elbow gives more on the way forward than on the way back.
		return point(5 + 13 * forward, 31 - (forward > 0 ? 7 : 2.5) * forward ** 2);
	};
	const walking: Pose = {
		hip: point(171, 135.2 - 1.7 * Math.sin(stride) ** 2),
		tilt: 2.4 + 0.9 * Math.sin(2 * stride - 0.5),
		near: nearStep,
		far: farStep,
		nearHand: armSwing(nearStep.foreAft),
		farHand: armSwing(farStep.foreAft),
		nod: 1.8 * Math.sin(2 * stride - 1.1)
	};

	const pose = blend([
		[Math.max(0, sit), seated],
		[stand, standing],
		[Math.max(0, dance), dancing],
		[Math.max(0, walk), walking]
	]);
	// The weight goes over the feet before the legs push, and stays there on the way down.
	const lean = 21 * rising + 19 * lowering;
	const stepping = 16 * Math.max(0, dance) * (1 - Math.max(0, dance));
	const reach = 9 * rising + 7 * lowering;
	const shifted = { ...pose, tilt: pose.tilt + lean, hip: translated(pose.hip, 3 * rising, 0) };
	const torso = point(171, 140);
	const onBody = (p: Point) =>
		translated(rotate(p, shifted.tilt, torso), shifted.hip.x - torso.x, shifted.hip.y - torso.y);
	const street = between(ms, 9_050, 9_950) - between(ms, 13_950, 14_750);
	return {
		t,
		beat,
		accent,
		phase,
		distance,
		hip: shifted.hip,
		tilt: shifted.tilt,
		near: { ...pose.near, ankle: translated(pose.near.ankle, 0, -stepping) },
		far: pose.far,
		nearHand: translated(pose.nearHand, reach, -reach * 0.5),
		farHand: translated(pose.farHand, reach, -reach * 0.5),
		onBody,
		street,
		home: 1 - between(ms, 8_950, 9_700) + between(ms, 14_050, 14_850),
		head: {
			pivot: onBody(point(172, 75)),
			collar: onBody(point(171, 86)),
			// The face stays towards what it is looking at while the body leans.
			angle: shifted.tilt * 0.45 + pose.nod
		}
	};
}

export function pointText(p: Point) {
	return c(p);
}
