import { describe, expect, it } from 'vitest';
import {
	floorY,
	gaitDuration,
	gaitLength,
	gaitStance,
	groundedShoe,
	point,
	rotate,
	sleeveShape,
	solveLimb,
	walkedDistance,
	walkingShoe,
	welcomeFrame,
	welcomeLoopDuration
} from './welcome-motion';

describe('Welcome character acting', () => {
	it('keeps the knee or elbow at fixed limb lengths while bending', () => {
		const a = point(171, 138);
		const { joint, end } = solveLimb(a, point(196, 189), 27, 30, 1);
		expect(Math.hypot(joint.x - a.x, joint.y - a.y)).toBeCloseTo(27);
		expect(Math.hypot(end.x - joint.x, end.y - joint.y)).toBeCloseTo(30);
		expect(joint.x).toBeGreaterThan(a.x);
	});

	it('lands heel first and rolls over the toe without lifting the loaded contact', () => {
		for (const pitch of [-12, 0, 11, 18]) {
			const shoe = groundedShoe(177, pitch);
			const rotated = rotate(point(pitch < 0 ? -4 : 12, 6), pitch);
			expect(shoe.ankle.y + rotated.y).toBeCloseTo(floorY);
		}
		expect(walkingShoe(0, 171).pitch).toBeLessThan(0);
		expect(walkingShoe(gaitStance - 0.01, 171).pitch).toBeGreaterThan(10);
		expect(walkingShoe(0.82, 171).lift).toBeGreaterThan(8);
	});

	it('connects sleeve fill without a visible cap and keeps the skull above its collar', () => {
		const sleeve = sleeveShape(point(160, 98), point(150, 109), point(138, 106));
		expect(sleeve.fill).toMatch(/Z$/);
		expect(sleeve.outline).not.toContain('Z');
		for (let at = 0; at < welcomeLoopDuration; at += 50) {
			const { pivot, collar } = welcomeFrame(at).head;
			expect(collar.y).toBeGreaterThan(pivot.y + 8);
			expect(Math.hypot(collar.x - pivot.x, collar.y - pivot.y)).toBeLessThan(12);
		}
	});

	it('shares the right walking shoulder curve with the fill and retains the original sleeve below it', () => {
		const shoulder = point(184, 92),
			neckline = point(179, 87);
		for (const target of [point(173, 122), point(180, 123), point(192, 119), point(198, 117)]) {
			const { joint, end } = solveLimb(shoulder, target, 17.5, 15.5, -1);
			const original = sleeveShape(shoulder, joint, end);
			const joined = sleeveShape(shoulder, joint, end, 0.34, neckline);
			expect(joined.outline).toBe(original.outline);
			expect(joined.leftAttach).toEqual(original.leftAttach);
			expect(joined.fill.startsWith(joined.shoulder ?? 'unavailable')).toBe(true);
			const cubic = joined.shoulder?.match(/-?\d+(?:\.\d+)?/g)?.map(Number) ?? [];
			const outer = original.outline.match(/-?\d+(?:\.\d+)?/g)?.map(Number) ?? [];
			const [ax, ay] = [cubic[6] - cubic[4], cubic[7] - cubic[5]];
			const [bx, by] = [outer[2] - outer[0], outer[3] - outer[1]];
			expect((ax * bx + ay * by) / (Math.hypot(ax, ay) * Math.hypot(bx, by))).toBeGreaterThan(
				0.9999
			);
		}
	});

	it('moves without a jump, also where the loop starts again', () => {
		const step = 1000 / 60;
		const limits = { hip: 1.6, near: 5, far: 5, nearHand: 4, farHand: 4 };
		for (let at = 0; at < welcomeLoopDuration; at += step) {
			const now = welcomeFrame(at);
			const next = welcomeFrame(at + step);
			const moved = (a: { x: number; y: number }, b: { x: number; y: number }) =>
				Math.hypot(b.x - a.x, b.y - a.y);
			expect(moved(now.hip, next.hip), `hip at ${at}`).toBeLessThan(limits.hip);
			expect(moved(now.near.ankle, next.near.ankle), `near foot at ${at}`).toBeLessThan(
				limits.near
			);
			expect(moved(now.far.ankle, next.far.ankle), `far foot at ${at}`).toBeLessThan(limits.far);
			expect(moved(now.nearHand, next.nearHand), `near hand at ${at}`).toBeLessThan(
				limits.nearHand
			);
			expect(moved(now.farHand, next.farHand), `far hand at ${at}`).toBeLessThan(limits.farHand);
			expect(Math.abs(next.tilt - now.tilt), `tilt at ${at}`).toBeLessThan(2);
		}
	});

	it('keeps the planted foot still on the ground that goes by', () => {
		expect(walkingShoe(0.26, 171).stance).toBe(true);
		expect(walkingShoe(0.76, 171).stance).toBe(false);
		const onGround = (at: number) => {
			const { near, distance } = welcomeFrame(at);
			return near.bearing.x + distance;
		};
		let checked = 0;
		for (let at = 10_600; at < 13_600; at += 20) {
			const { phase } = welcomeFrame(at);
			const part = phase % 1;
			if (part < 0.2 || part > 0.4) continue;
			expect(Math.abs(onGround(at + 20) - onGround(at))).toBeLessThan(0.25);
			checked += 1;
		}
		expect(checked).toBeGreaterThan(10);
		expect(walkedDistance(12_000 + gaitDuration) - walkedDistance(12_000)).toBeCloseTo(gaitLength);
	});

	it('sits, dances and walks as one character', () => {
		const seated = welcomeFrame(1_000);
		const dancing = welcomeFrame(7_000);
		const walking = welcomeFrame(12_000);
		expect(seated.hip.y - dancing.hip.y).toBeGreaterThan(12);
		expect(seated.home).toBe(1);
		expect(walking.home).toBe(0);
		expect(walking.street).toBe(1);
		expect(welcomeFrame(welcomeLoopDuration).hip).toEqual(welcomeFrame(0).hip);
	});
});
