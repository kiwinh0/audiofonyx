import {
	angleForDownward,
	groundedShoe,
	limbShape,
	sleeveShape,
	point,
	pointText,
	rotate,
	solveLimb,
	translated,
	walkingShoe,
	welcomeFrame,
	type Point
} from './welcome-motion';

export function renderWelcomeVignette(svg: SVGSVGElement) {
	const preference = window.matchMedia('(prefers-reduced-motion: reduce)');
	const parts = new Map(
		[...svg.querySelectorAll<SVGElement>('[data-part]')].map((element) => [
			element.dataset.part,
			element
		])
	);
	const clock = svg.querySelector<SVGGElement>('.seated');
	let raf = 0;
	let started = performance.now();

	function write(name: string, key: string, value: string) {
		parts.get(name)?.setAttribute(key, value);
	}
	function place(name: string, at: Point, angle = 0, pivot = point(0, 0)) {
		write(
			name,
			'transform',
			`translate(${pointText(at)}) rotate(${angle.toFixed(2)} ${pointText(pivot)})`
		);
	}
	function leg(
		name: string,
		root: Point,
		shoe: ReturnType<typeof groundedShoe>,
		upper: number,
		lower: number
	) {
		const { joint, end } = solveLimb(root, shoe.ankle, upper, lower, 1);
		write(name + '-limb', 'd', limbShape(root, joint, end, [6.2, 4.85, 3.65]));
		write(
			name + '-seam',
			'd',
			`M${pointText(translated(root, 1.7, 3))} Q${pointText(translated(joint, 1.6, 2))} ${pointText(translated(end, 1.1, -2))}`
		);
		place(name + '-shoe', shoe.ankle, shoe.pitch);
	}
	function arm(
		name: string,
		shoulder: Point,
		target: Point,
		bend: 1 | -1,
		neckline: Point,
		side: 'rear' | 'front'
	) {
		const { joint, end } = solveLimb(shoulder, target, 17.5, 15.5, bend);
		const walkingNear = name === 'walk-front-arm';
		const sleeve = sleeveShape(
			shoulder,
			joint,
			end,
			0.34,
			walkingNear ? neckline : undefined,
			walkingNear ? 'right' : 'left'
		);
		write(name + '-limb', 'd', sleeve.fill);
		write(name + '-contour', 'd', sleeve.outline);
		const sleeveEdge = side === 'rear' ? sleeve.rightAttach : sleeve.leftAttach;
		const slope = point((neckline.x + sleeveEdge.x) / 2, (neckline.y + sleeveEdge.y) / 2 - 0.6);
		write(
			name + '-shoulder',
			'd',
			sleeve.shoulder ?? `M${pointText(neckline)} Q${pointText(slope)} ${pointText(sleeveEdge)}`
		);
		place(name + '-hand', end, angleForDownward(joint, end));
	}

	type Character = keyof ReturnType<typeof welcomeFrame>['heads'];
	function headAndCollar(
		name: Character,
		head: ReturnType<typeof welcomeFrame>['heads'][Character]
	) {
		const modelPivot = point(162, 93);
		const { pivot, collar, angle } = head;
		const dx = pivot.x - modelPivot.x,
			dy = pivot.y - modelPivot.y;
		place(name + '-head', point(dx, dy), angle, modelPivot);
		const attached = (p: Point) => translated(rotate(p, angle, modelPivot), dx, dy);
		const nape = attached(point(155, 92)),
			jaw = attached(point(166, 94));
		const length = Math.hypot(collar.x - pivot.x, collar.y - pivot.y) || 1;
		const nx = (collar.y - pivot.y) / length,
			ny = (pivot.x - collar.x) / length;
		const left = point(collar.x - nx * 4.9, collar.y - ny * 4.9);
		const right = point(collar.x + nx * 4.9, collar.y + ny * 4.9);
		const leftControl = translated(nape, 2.4, 6);
		const rightControl = translated(jaw, -0.6, 4.7);
		write(
			name + '-neck-fill',
			'd',
			`M${pointText(nape)} L${pointText(jaw)} Q${pointText(rightControl)} ${pointText(right)} Q${pointText(translated(collar, 0, 3.5))} ${pointText(left)} Q${pointText(leftControl)} ${pointText(nape)}Z`
		);
		write(
			name + '-neck-outline',
			'd',
			`M${pointText(nape)} Q${pointText(leftControl)} ${pointText(left)} M${pointText(jaw)} Q${pointText(rightControl)} ${pointText(right)}`
		);
	}

	function draw(now: number) {
		const currentTime = clock?.getAnimations()[0]?.currentTime;
		const elapsed = typeof currentTime === 'number' ? currentTime : now - started;
		const f = welcomeFrame(elapsed);
		headAndCollar('seated', f.heads.seated);

		if (f.t > 0.19 && f.t < 0.64) {
			headAndCollar('dance', f.heads.dance);
			const pivot = point(171, 137);
			const to = (p: Point) =>
				translated(rotate(p, f.danceTilt, pivot), f.danceHip.x - pivot.x, f.danceHip.y - pivot.y);
			place('dance-torso', translated(f.danceHip, -pivot.x, -pivot.y), f.danceTilt, pivot);
			place('dance-shadow', point(f.danceHip.x - pivot.x, 0));
			const weight = Math.sin(f.danceBeat);
			leg(
				'dance-rear-leg',
				to(point(165, 135)),
				groundedShoe(151, Math.max(0, weight) * 9),
				32.5,
				32
			);
			leg(
				'dance-front-leg',
				to(point(179, 135)),
				groundedShoe(193, Math.max(0, -weight) * 10),
				32.5,
				32
			);
			// The swing follows the shift through the hips; the hands
			// oppose each other and swing along their own elbow arcs.
			const swing = Math.sin(f.danceBeat - 0.52);
			const lift = Math.cos(f.danceBeat - 0.52);
			arm(
				'dance-rear-arm',
				to(point(156.5, 92)),
				point(137 + 4 * swing, 108 + 7 * lift),
				1,
				to(point(162, 87)),
				'rear'
			);
			arm(
				'dance-front-arm',
				to(point(184, 92)),
				point(201 + 4 * swing, 106 - 7 * lift),
				-1,
				to(point(179, 87)),
				'front'
			);
		}

		if (f.t > 0.51 && f.t < 0.98) {
			headAndCollar('walk', f.heads.walk);
			const pivot = point(171, 140);
			const to = (p: Point) =>
				translated(rotate(p, f.walkTilt, pivot), f.walkHip.x - pivot.x, f.walkHip.y - pivot.y);
			// Depth is constant throughout the gait, not chosen by the leading
			// shoe. The far hip belongs to the plane behind the shirt; the
			// near hip remains under the broad visible side of the jacket.
			const farTrack = walkingShoe(f.phase + 0.5, f.walkHip.x - 3);
			const farFoot = {
				...farTrack,
				ankle: translated(farTrack.ankle, 0, -1.35),
				bearing: translated(farTrack.bearing, 0, -1.35)
			};
			const nearFoot = walkingShoe(f.phase, f.walkHip.x + 3);
			leg('walk-rear-leg', to(point(177.75, 135.5)), farFoot, 31.7, 31.8);
			leg('walk-front-leg', to(point(166.5, 137.5)), nearFoot, 31.7, 31.8);
			place('walk-torso', translated(f.walkHip, -pivot.x, -pivot.y), f.walkTilt, pivot);
			place('walk-shadow', point(f.walkHip.x - pivot.x, 0));

			// Each arm counters the fore/aft position of its own side's leg.
			// Painting the far arm behind the entire torso keeps it out of
			// the exposed white front plane during its backward swing.
			const farShoulder = to(point(181.5, 91)),
				nearShoulder = to(point(161.8, 92));
			arm(
				'walk-rear-arm',
				farShoulder,
				translated(farShoulder, 2 - 0.93 * farFoot.foreAft, 29 - 0.22 * Math.abs(farFoot.foreAft)),
				-1,
				to(point(179, 87)),
				'rear'
			);
			arm(
				'walk-front-arm',
				nearShoulder,
				translated(
					nearShoulder,
					4 - 0.83 * nearFoot.foreAft,
					29 - 0.22 * Math.abs(nearFoot.foreAft)
				),
				-1,
				to(point(165, 87.6)),
				'front'
			);

			// Only the scenery moves; the street foundation is quiet.
			place('tree', point(-37 * f.drift, 0));
			place('lamp', point(-51 * f.drift, 0));
		}
		raf = requestAnimationFrame(draw);
	}

	function refresh() {
		if (raf) cancelAnimationFrame(raf);
		raf = 0;
		if (preference.matches) {
			headAndCollar('seated', welcomeFrame(0).heads.seated);
			return;
		}
		started = performance.now();
		raf = requestAnimationFrame(draw);
	}

	refresh();
	preference.addEventListener('change', refresh);
	return () => {
		if (raf) cancelAnimationFrame(raf);
		preference.removeEventListener('change', refresh);
	};
}
