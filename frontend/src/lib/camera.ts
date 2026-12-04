export type CameraError = 'denied' | 'no-camera' | 'insecure' | 'failed';

export class CameraFailure extends Error {
	constructor(public kind: CameraError) {
		super(kind);
	}
}

/** Opens the front camera. HTTPS is required by browsers; localhost is allowed. */
export async function startCamera(video: HTMLVideoElement): Promise<MediaStream> {
	if (!window.isSecureContext || !navigator.mediaDevices?.getUserMedia)
		throw new CameraFailure('insecure');
	try {
		const stream = await navigator.mediaDevices.getUserMedia({
			video: { facingMode: 'user', width: { ideal: 1280 }, height: { ideal: 720 } },
			audio: false
		});
		video.srcObject = stream;
		await video.play();
		return stream;
	} catch (e) {
		const name = (e as DOMException).name;
		if (name === 'NotAllowedError' || name === 'SecurityError') throw new CameraFailure('denied');
		if (name === 'NotFoundError' || name === 'OverconstrainedError')
			throw new CameraFailure('no-camera');
		throw new CameraFailure('failed');
	}
}

export function stopCamera(stream: MediaStream | null) {
	stream?.getTracks().forEach((t) => t.stop());
}

export const cameraMessage: Record<CameraError, string> = {
	denied:
		'Camera access is blocked. Allow the camera for this site in your browser settings, then reload.',
	'no-camera': 'No camera was found on this device.',
	insecure: 'The camera needs a secure (https) address.',
	failed: 'The camera could not start. Close other apps that use it and reload.'
};

/** A 768 px JPEG of what the canvas shows, or of the raw video when raw is true. */
export function snapshot(source: HTMLCanvasElement | HTMLVideoElement, raw = false): Promise<Blob> {
	const w = source instanceof HTMLVideoElement ? source.videoWidth : source.width;
	const h = source instanceof HTMLVideoElement ? source.videoHeight : source.height;
	const scale = Math.min(1, 768 / Math.max(w, h));
	const c = document.createElement('canvas');
	c.width = Math.round(w * scale);
	c.height = Math.round(h * scale);
	const ctx = c.getContext('2d')!;
	if (raw && source instanceof HTMLVideoElement) {
		// The preview is mirrored by CSS only, so the raw frame is already the true image.
		ctx.drawImage(source, 0, 0, c.width, c.height);
	} else {
		ctx.drawImage(source, 0, 0, c.width, c.height);
	}
	return new Promise((resolve, reject) =>
		c.toBlob((b) => (b ? resolve(b) : reject(new Error('snapshot failed'))), 'image/jpeg', 0.85)
	);
}
