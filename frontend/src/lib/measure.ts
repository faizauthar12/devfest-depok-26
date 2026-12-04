export type Point = { x: number; y: number };

const dist = (a: Point, b: Point) => Math.hypot(a.x - b.x, a.y - b.y);

// Face Mesh landmark ids: 10 top of forehead, 152 chin, 234 and 454 face sides (cheek), 172 and 397 jaw corners.
export const LM = {
	top: 10,
	chin: 152,
	left: 234,
	right: 454,
	jawL: 172,
	jawR: 397,
	browMid: 9
} as const;

export type Measurement = { faceRatio: number; jawRatio: number; foreheadRatio: number | null };

/**
 * Ratios the model gets as text. They are cheaper and steadier than asking it to read pixels.
 * hairTopY is the highest hair row above the forehead in the same units, or null if no hair mask is known.
 */
export function measure(lm: Point[], hairTopY: number | null): Measurement {
	const height = dist(lm[LM.top], lm[LM.chin]);
	const width = dist(lm[LM.left], lm[LM.right]);
	const jaw = dist(lm[LM.jawL], lm[LM.jawR]);
	const round = (n: number) => Math.round(n * 100) / 100;
	let forehead: number | null = null;
	if (hairTopY !== null && height > 0) {
		const f = (lm[LM.top].y - hairTopY) / height;
		forehead = f > 0 ? round(f) : null;
	}
	return {
		faceRatio: round(width / height),
		jawRatio: round(jaw / width),
		foreheadRatio: forehead
	};
}

/** Head pose from the eye line: where to put the style and how far to turn it. */
export function headTransform(lm: Point[]) {
	const left = lm[LM.left];
	const right = lm[LM.right];
	const angle = Math.atan2(right.y - left.y, right.x - left.x);
	const width = dist(left, right);
	const cx = (left.x + right.x) / 2;
	const cy = (left.y + right.y) / 2;
	return { angle, width, cx, cy, top: lm[LM.top] };
}
