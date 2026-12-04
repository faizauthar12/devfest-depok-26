import { describe, expect, it } from 'vitest';
import { LM, headTransform, measure, type Point } from './measure';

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
		expect(measure(face(), 0.14)).toEqual({ faceRatio: 1, jawRatio: 0.67, foreheadRatio: 0.1 });
	});
	it('has no forehead ratio when no hair is found', () => {
		expect(measure(face(), null).foreheadRatio).toBeNull();
	});
	it('has no forehead ratio when the hair line is below the forehead top', () => {
		expect(measure(face(), 0.3).foreheadRatio).toBeNull();
	});
});

describe('headTransform', () => {
	it('is level for a level face', () => {
		const t = headTransform(face());
		expect(t.angle).toBeCloseTo(0);
		expect(t.width).toBeCloseTo(0.6);
	});
	it('turns with a tilted head', () => {
		const lm = face();
		lm[LM.right] = { x: 0.8, y: 0.6 };
		expect(headTransform(lm).angle).toBeGreaterThan(0);
	});
});
