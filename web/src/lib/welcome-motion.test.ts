import { describe, expect, it } from 'vitest';
import {
	floorY,
	gaitStance,
	groundedShoe,
	point,
	rotate,
	sleeveShape,
	solveLimb,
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
		for (const at of [0, 800, 2300, 3700, 4550, 5900, 7300, 8400, 9900]) {
			for (const { pivot, collar } of Object.values(welcomeFrame(at).heads)) {
				expect(collar.y).toBeGreaterThan(pivot.y + 8);
				expect(Math.hypot(collar.x - pivot.x, collar.y - pivot.y)).toBeLessThan(12);
			}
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

	it('alternates opposite gait phases and exactly joins the seated loop', () => {
		expect(walkingShoe(0.26, 171).stance).toBe(true);
		expect(walkingShoe(0.76, 171).stance).toBe(false);
		expect(welcomeFrame(0).heads.seated).toEqual(welcomeFrame(welcomeLoopDuration).heads.seated);
		expect(welcomeFrame(200).heads.seated.angle).toBeGreaterThan(2);
		expect(welcomeFrame(4_200).danceHip.x).not.toBe(welcomeFrame(4_400).danceHip.x);
		expect(welcomeFrame(7_500).walkHip.y).not.toBe(welcomeFrame(7_690).walkHip.y);
		expect(welcomeFrame(8_500).drift).toBeGreaterThan(welcomeFrame(6_900).drift);
	});
});
