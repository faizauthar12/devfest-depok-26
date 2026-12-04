import { FaceLandmarker, FilesetResolver, ImageSegmenter } from '@mediapipe/tasks-vision';
import type { Point } from './measure';

export type Vision = {
	landmarker: FaceLandmarker;
	segmenter: ImageSegmenter | null;
};

const isIOS = () =>
	/iPad|iPhone|iPod/.test(navigator.userAgent) ||
	(navigator.userAgent.includes('Mac') && navigator.maxTouchPoints > 1);

/**
 * Models and WASM are served by the web container, not a CDN, so phones need no third party.
 * iOS Safari scrambles segmentation categories on the GPU delegate, so iOS uses the CPU.
 */
export async function loadVision(): Promise<Vision> {
	const fileset = await FilesetResolver.forVisionTasks('/mediapipe/wasm');
	const landmarker = await FaceLandmarker.createFromOptions(fileset, {
		baseOptions: { modelAssetPath: '/mediapipe/face_landmarker.task', delegate: 'GPU' },
		runningMode: 'VIDEO',
		numFaces: 1
	});
	let segmenter: ImageSegmenter | null = null;
	try {
		segmenter = await ImageSegmenter.createFromOptions(fileset, {
			baseOptions: {
				modelAssetPath: '/mediapipe/hair_segmenter.tflite',
				delegate: isIOS() ? 'CPU' : 'GPU'
			},
			runningMode: 'VIDEO',
			outputCategoryMask: true,
			outputConfidenceMasks: false
		});
	} catch (e) {
		console.warn('hair segmenter unavailable, hair hiding is off', e);
	}
	return { landmarker, segmenter };
}

export function track(v: Vision, video: HTMLVideoElement, ts: number): Point[] | null {
	const res = v.landmarker.detectForVideo(video, ts);
	return res.faceLandmarks[0] ?? null;
}

export type HairMask = { data: Uint8Array; width: number; height: number };

/** Runs the segmenter and copies the mask, because MediaPipe frees its buffer after the callback. */
export function segment(v: Vision, video: HTMLVideoElement, ts: number): HairMask | null {
	if (!v.segmenter) return null;
	let out: HairMask | null = null;
	v.segmenter.segmentForVideo(video, ts, (r) => {
		const m = r.categoryMask;
		if (m) out = { data: new Uint8Array(m.getAsUint8Array()), width: m.width, height: m.height };
	});
	return out;
}

/** Highest row (0 to 1) that holds hair, or null when none. */
export function hairTop(mask: HairMask | null): number | null {
	if (!mask) return null;
	for (let y = 0; y < mask.height; y++) {
		const row = y * mask.width;
		for (let x = 0; x < mask.width; x += 4) if (mask.data[row + x] === 1) return y / mask.height;
	}
	return null;
}
