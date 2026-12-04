import { FaceLandmarker, FilesetResolver } from '@mediapipe/tasks-vision';
import type { Point } from './measure';

/**
 * The model and WASM are served by the web container, not a CDN, so phones need no third party.
 * Tracking only decides "face found" and the ratios sent with Find my match. It draws nothing.
 */
export async function loadVision(): Promise<FaceLandmarker> {
	const fileset = await FilesetResolver.forVisionTasks('/mediapipe/wasm');
	return FaceLandmarker.createFromOptions(fileset, {
		baseOptions: { modelAssetPath: '/mediapipe/face_landmarker.task', delegate: 'GPU' },
		runningMode: 'VIDEO',
		numFaces: 1
	});
}

export function track(v: FaceLandmarker, video: HTMLVideoElement, ts: number): Point[] | null {
	return v.detectForVideo(video, ts).faceLandmarks[0] ?? null;
}
