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
 */
export function measure(lm: Point[]): Measurement {
	const height = dist(lm[LM.top], lm[LM.chin]);
	const width = dist(lm[LM.left], lm[LM.right]);
	const jaw = dist(lm[LM.jawL], lm[LM.jawR]);
	const round = (n: number) => Math.round(n * 100) / 100;
	// The forehead ratio needed a hair mask; the server accepts null.
	return { faceRatio: round(width / height), jawRatio: round(jaw / width), foreheadRatio: null };
}
