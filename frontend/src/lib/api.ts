import { auth } from './auth.svelte.ts';

export type Style = {
	id: string;
	name: string;
	gender: 'men' | 'women';
	faceShapes: string[];
	hairTypes: string[];
	anchors: Record<string, [number, number]>;
};
export type Pick = { styleId: string; reason: string };
export type Analysis = {
	faceShape: string;
	hairType: string;
	hairTexture: string;
	hairDensity: string;
	picks: Pick[];
};
export type Look = {
	id: string;
	styleId: string;
	analysis: string;
	hasRender: boolean;
	createdAt: string;
	expiresAt: string;
};
export type Measure = { faceRatio: number; jawRatio: number; foreheadRatio: number | null };

export class ApiError extends Error {
	constructor(
		public status: number,
		public code: number,
		message: string
	) {
		super(message);
	}
}

async function call(path: string, init: RequestInit = {}, authed = true): Promise<Response> {
	const headers = new Headers(init.headers);
	if (authed) headers.set('Authorization', `Bearer ${await auth.token()}`);
	const res = await fetch(path, { ...init, headers });
	if (!res.ok) {
		let body: { error?: string; code?: number } = {};
		try {
			body = (await res.json()) as typeof body;
		} catch {
			/* body is not JSON */
		}
		throw new ApiError(res.status, body.code ?? 0, body.error ?? 'Request failed');
	}
	return res;
}

export async function getCatalog(): Promise<Style[]> {
	const res = await call('/api/catalog', {}, false);
	return ((await res.json()) as { styles: Style[] }).styles;
}

export async function giveConsent(): Promise<void> {
	await call('/api/consent', { method: 'POST' });
}

export async function analyze(image: Blob, filter: string, measure: Measure): Promise<Analysis> {
	const f = new FormData();
	f.set('image', image, 'frame.jpg');
	f.set('filter', filter);
	f.set('measure', JSON.stringify(measure));
	return (await (await call('/api/analyze', { method: 'POST', body: f })).json()) as Analysis;
}

export async function saveLook(
	snapshot: Blob,
	styleId: string,
	analysis: Analysis | null
): Promise<string> {
	const f = new FormData();
	f.set('snapshot', snapshot, 'snapshot.jpg');
	f.set('styleId', styleId);
	f.set('analysis', JSON.stringify(analysis ?? {}));
	return ((await (await call('/api/looks', { method: 'POST', body: f })).json()) as { id: string })
		.id;
}

export async function listLooks(): Promise<Look[]> {
	return ((await (await call('/api/looks')).json()) as { looks: Look[] }).looks;
}

export async function renderLook(id: string, frame: Blob): Promise<number> {
	const f = new FormData();
	f.set('frame', frame, 'frame.jpg');
	return (
		(await (await call(`/api/looks/${id}/render`, { method: 'POST', body: f })).json()) as {
			rendersLeft: number;
		}
	).rendersLeft;
}

export async function imageUrl(id: string, kind: 'snapshot' | 'render'): Promise<string> {
	const blob = await (await call(`/api/looks/${id}/image/${kind}`)).blob();
	return URL.createObjectURL(blob);
}

export async function deleteLook(id: string): Promise<void> {
	try {
		await call(`/api/looks/${id}`, { method: 'DELETE' });
	} catch (e) {
		if (!(e instanceof ApiError && e.status === 404)) throw e; // a repeat delete means it is already gone
	}
}

export async function deleteAll(): Promise<void> {
	await call('/api/looks', { method: 'DELETE' });
}
