import { describe, expect, it } from 'vitest';
import { LM, measure, type Point } from './measure';

function face(): Point[] {
	const lm: Point[] = Array.from({ length: 478 }, () => ({ x: 0, y: 0 }));
	lm[LM.top] = { x: 0.5, y: 0.2 };
	lm[LM.chin] = { x: 0.5, y: 0.8 }; // height 0.6
	lm[LM.left] = { x: 0.2, y: 0.5 };
	lm[LM.right] = { x: 0.8, y: 0.5 }; // width 0.6
	lm[LM.jawL] = { x: 0.3, y: 0.7 };
	lm[LM.jawR] = { x: 0.7, y: 0.7 }; // jaw 0.4
	return lm;
}

describe('measure', () => {
	it('returns known ratios for a fixed face', () => {
		expect(measure(face())).toEqual({ faceRatio: 1, jawRatio: 0.67, foreheadRatio: null });
	});
	it('is wider than tall for a wide face', () => {
		const lm = face();
		lm[LM.left] = { x: 0.1, y: 0.5 };
		lm[LM.right] = { x: 0.9, y: 0.5 };
		expect(measure(lm).faceRatio).toBeGreaterThan(1);
	});
});
