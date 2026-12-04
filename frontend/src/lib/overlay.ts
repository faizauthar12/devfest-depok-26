import type { Style } from './api';
import { LM, headTransform, type Point } from './measure';
import type { HairMask } from './vision';

const cache = new Map<string, HTMLImageElement>();

export function styleImage(id: string): HTMLImageElement {
	let img = cache.get(id);
	if (!img) {
		img = new Image();
		img.src = `/styles/${id}.svg`;
		cache.set(id, img);
	}
	return img;
}

/**
 * Draws one frame: the video, a patch over the user's own hair when asked, then the style.
 * Everything runs in the browser. Nothing here leaves the device.
 */
export function drawFrame(
	ctx: CanvasRenderingContext2D,
	video: HTMLVideoElement,
	lm: Point[] | null,
	mask: HairMask | null,
	style: Style | null,
	hideHair: boolean
) {
	const { width: W, height: H } = ctx.canvas;
	ctx.drawImage(video, 0, 0, W, H);
	if (!lm || !style) return;

	if (hideHair && mask) paintOverHair(ctx, mask, lm, W, H);

	const img = styleImage(style.id);
	if (!img.complete || img.naturalWidth === 0) return;
	const t = headTransform(lm);
	// Hair is wider than the face: art temples (18% to 82%) land 1.3x outside the cheek line.
	const scale = (t.width * W * 1.3) / (0.64 * 400);
	const foreheadY = lm[LM.top].y * H;
	ctx.save();
	// Never paint below the brow line, so the sticker cannot cover eyes or cheeks.
	const clipY = lm[LM.browMid].y * H - 0.02 * H;
	ctx.beginPath();
	ctx.rect(0, 0, W, Math.max(0, clipY));
	ctx.clip();
	ctx.translate(t.cx * W, foreheadY);
	ctx.rotate(t.angle);
	// Art forehead anchor sits 28% down a 400 high box, so the crown lands above the forehead.
	ctx.drawImage(img, -200 * scale, -112 * scale, 400 * scale, 400 * scale);
	ctx.restore();
}

/** Fills hair pixels with the colour of the skin just under the hairline. */
function paintOverHair(
	ctx: CanvasRenderingContext2D,
	mask: HairMask,
	lm: Point[],
	W: number,
	H: number
) {
	const sample = ctx.getImageData(
		Math.round(lm[LM.browMid].x * W) - 2,
		Math.round(lm[LM.browMid].y * H) - 2,
		4,
		4
	).data;
	let r = 0,
		g = 0,
		b = 0;
	for (let i = 0; i < sample.length; i += 4) {
		r += sample[i];
		g += sample[i + 1];
		b += sample[i + 2];
	}
	const n = sample.length / 4;
	const off = document.createElement('canvas');
	off.width = mask.width;
	off.height = mask.height;
	const octx = off.getContext('2d')!;
	const px = octx.createImageData(mask.width, mask.height);
	for (let i = 0; i < mask.data.length; i++) {
		if (mask.data[i] === 1) {
			px.data[i * 4] = r / n;
			px.data[i * 4 + 1] = g / n;
			px.data[i * 4 + 2] = b / n;
			px.data[i * 4 + 3] = 255;
		}
	}
	octx.putImageData(px, 0, 0);
	ctx.drawImage(off, 0, 0, W, H);
}
