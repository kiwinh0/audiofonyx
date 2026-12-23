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
	let raf = 0;
	let started = 0;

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
		const { joint, end } = solveLimb(shoulder, target, 19, 17, bend);
		const walkingNear = side === 'front';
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

	function headAndCollar(name: string, head: ReturnType<typeof welcomeFrame>['head']) {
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

	function show(elapsed: number) {
		const f = welcomeFrame(elapsed);
		place('hero-shadow', point(f.hip.x - 171, 0));
		leg('far-leg', f.onBody(point(175.5, 136)), f.far, 31.7, 31.8);
		leg('near-leg', f.onBody(point(167.5, 137)), f.near, 31.7, 31.8);
		place('hero-torso', translated(f.hip, -171, -140), f.tilt, point(171, 140));
		const farShoulder = f.onBody(point(181, 91.5));
		const nearShoulder = f.onBody(point(161.8, 92));
		// The far arm is painted behind the body, the near one over it.
		arm(
			'far-arm',
			farShoulder,
			translated(farShoulder, f.farHand.x, f.farHand.y),
			-1,
			f.onBody(point(179, 87)),
			'rear'
		);
		arm(
			'near-arm',
			nearShoulder,
			translated(nearShoulder, f.nearHand.x, f.nearHand.y),
			-1,
			f.onBody(point(165, 87.6)),
			'front'
		);
		headAndCollar('hero', f.head);

		write('home', 'opacity', f.home.toFixed(3));
		write('street', 'opacity', f.street.toFixed(3));
		write('headphones', 'opacity', f.street.toFixed(3));
		// The street goes by at the pace of the feet, and what is far away more slowly.
		place('near-plane', point(-f.distance, 0));
		place('far-plane', point(-f.distance * 0.28, 0));

		// The speaker moves with the same beat as the character.
		write('speaker-glow', 'opacity', (0.28 + 0.6 * f.accent).toFixed(3));
		const cone = 1 + 0.09 * f.accent;
		write(
			'speaker-cone',
			'transform',
			`translate(271 168) scale(${cone.toFixed(3)}) translate(-271 -168)`
		);
		const since = (f.beat / (2 * Math.PI)) % 1;
		for (const [index, name] of ['wave-near', 'wave-far'].entries()) {
			const age = (since - index * 0.16 + 1) % 1;
			write(name, 'opacity', (0.75 * Math.sin(Math.PI * age) * (1 - age)).toFixed(3));
			place(name, point(-7 * age, 0));
		}
	}

	function draw(now: number) {
		started ||= now;
		show(now - started);
		raf = requestAnimationFrame(draw);
	}

	function refresh() {
		if (raf) cancelAnimationFrame(raf);
		raf = 0;
		if (preference.matches) {
			show(0);
			return;
		}
		started = 0;
		raf = requestAnimationFrame(draw);
	}

	refresh();
	preference.addEventListener('change', refresh);
	return () => {
		if (raf) cancelAnimationFrame(raf);
		preference.removeEventListener('change', refresh);
	};
}
