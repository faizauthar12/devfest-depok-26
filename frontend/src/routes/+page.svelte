<script lang="ts">
	import { onDestroy, onMount } from 'svelte';
	import { auth } from '#lib/auth.svelte.ts';
	import {
		analyze,
		ApiError,
		getCatalog,
		imageUrl,
		renderLook,
		saveLook,
		type Analysis,
		type Style
	} from '#lib/api.ts';
	import { CameraFailure, cameraMessage, snapshot, startCamera, stopCamera } from '#lib/camera.ts';
	import { measure, type Measurement } from '#lib/measure.ts';
	import { drawFrame } from '#lib/overlay.ts';
	import { hairTop, loadVision, segment, track, type Vision } from '#lib/vision.ts';
	import Consent from '#lib/Consent.svelte';

	let video = $state<HTMLVideoElement>()!;
	let canvas = $state<HTMLCanvasElement>()!;
	let stream: MediaStream | null = null;
	let vision: Vision | null = null;
	let raf = 0;
	let lastMeasure: Measurement | null = null;
	let lastSeen = 0;

	let styles = $state<Style[]>([]);
	let filter = $state<'men' | 'women' | 'all'>('all');
	let selected = $state<Style | null>(null);
	let hideHair = $state(false);
	let status = $state<'idle' | 'starting' | 'live' | 'error'>('idle');
	let cameraError = $state('');
	let faceFound = $state(false);
	let analysis = $state<Analysis | null>(null);
	let busy = $state<'' | 'analyze' | 'save' | 'render'>('');
	let message = $state('');
	let needConsent = $state(false);
	let rendersLeft = $state<number | null>(null);
	let renderUrl = $state('');
	let pending: (() => Promise<void>) | null = null;

	const shown = $derived(styles.filter((s) => filter === 'all' || s.gender === filter));
	const picks = $derived(analysis?.picks ?? []);

	onMount(async () => {
		try {
			styles = await getCatalog();
			selected = styles[0] ?? null;
		} catch {
			message = 'Could not load the style list. Reload the page.';
		}
	});
	onDestroy(() => {
		cancelAnimationFrame(raf);
		stopCamera(stream);
	});

	async function start() {
		status = 'starting';
		cameraError = '';
		try {
			stream = await startCamera(video);
			vision = await loadVision();
			canvas.width = video.videoWidth;
			canvas.height = video.videoHeight;
			status = 'live';
			loop();
		} catch (e) {
			stopCamera(stream);
			cameraError =
				e instanceof CameraFailure
					? cameraMessage[e.kind]
					: 'Could not load face tracking. Check your connection and reload.';
			status = 'error';
		}
	}

	function loop() {
		const ctx = canvas.getContext('2d', { willReadFrequently: true })!;
		const tick = (now: number) => {
			if (vision && video.readyState >= 2) {
				const lm = track(vision, video, now);
				const mask = hideHair && lm ? segment(vision, video, now) : null;
				drawFrame(ctx, video, lm, mask, selected, hideHair);
				if (!!lm !== faceFound) faceFound = !!lm;
				if (lm && now - lastSeen > 500) {
					lastMeasure = measure(lm, hairTop(mask));
					lastSeen = now;
				}
			}
			raf = requestAnimationFrame(tick);
		};
		raf = requestAnimationFrame(tick);
	}

	// Runs an action that sends a photo; asks for consent first if the server says it is missing.
	async function guarded(label: 'analyze' | 'save' | 'render', fn: () => Promise<void>) {
		if (!auth.user) return;
		busy = label;
		message = '';
		try {
			await fn();
		} catch (e) {
			if (e instanceof ApiError && e.status === 403) {
				pending = () => guarded(label, fn);
				needConsent = true;
			} else if (e instanceof ApiError && e.status === 429 && e.code === 429002) {
				message = 'Live preview only: the 3 renders are used up.';
			} else if (e instanceof ApiError) {
				message = e.message;
			} else {
				message = 'Network problem. Check your connection and try again.';
			}
		} finally {
			busy = '';
		}
	}

	const find = () =>
		guarded('analyze', async () => {
			if (!lastMeasure)
				throw new ApiError(400, 0, 'No face found yet. Face the camera in good light.');
			analysis = await analyze(await snapshot(video, true), filter, lastMeasure);
			const first = styles.find((s) => s.id === analysis!.picks[0]?.styleId);
			if (first) selected = first;
		});

	let savedId = $state('');
	const save = () =>
		guarded('save', async () => {
			if (!selected) return;
			savedId = await saveLook(await snapshot(canvas), selected.id, analysis);
			message = 'Saved to My looks.';
		});

	const render = () =>
		guarded('render', async () => {
			if (!savedId) await save();
			if (!savedId) return;
			rendersLeft = await renderLook(savedId, await snapshot(video, true));
			if (renderUrl) URL.revokeObjectURL(renderUrl);
			renderUrl = await imageUrl(savedId, 'render');
			savedId = '';
			message = 'Render ready below. It is also saved in My looks.';
		});

	async function consented() {
		needConsent = false;
		const p = pending;
		pending = null;
		await p?.();
	}
	const reason = (id: string) => picks.find((p) => p.styleId === id)?.reason ?? '';
</script>

{#if !auth.ready}
	<p>Loading…</p>
{:else if !auth.user}
	<section class="py-8">
		<h1 class="font-display text-4xl leading-tight font-bold text-balance">
			See a new haircut on your own face, live.
		</h1>
		<p class="mt-3 max-w-prose text-muted">
			Sign in with Google to open your camera, get matched styles for your face shape and hair, and
			save looks.
		</p>
		<button
			type="button"
			class="mt-5 bg-stripe px-5 py-3 font-semibold text-white"
			onclick={() => void auth.signIn()}
		>
			Sign in with Google
		</button>
		{#if auth.error}<p role="alert" class="mt-3 text-sm text-stripe">{auth.error}</p>{/if}
	</section>
{:else}
	<div class="relative aspect-[4/3] w-full overflow-hidden border-2 border-ink bg-ink">
		<!-- The preview is mirrored by CSS only; snapshots stay true to life. -->
		<video bind:this={video} class="hidden" playsinline muted></video>
		<canvas
			bind:this={canvas}
			class="h-full w-full -scale-x-100 object-cover"
			aria-label="Live camera with the chosen hairstyle"
		></canvas>
		{#if status !== 'live'}
			<div
				class="absolute inset-0 flex flex-col items-center justify-center gap-3 p-4 text-center text-paper"
			>
				{#if status === 'error'}
					<p role="alert">{cameraError}</p>
				{/if}
				<button
					type="button"
					class="bg-stripe px-5 py-3 font-semibold text-white disabled:opacity-60"
					onclick={start}
					disabled={status === 'starting'}
				>
					{status === 'starting'
						? 'Starting camera…'
						: status === 'error'
							? 'Try again'
							: 'Start camera'}
				</button>
			</div>
		{:else if !faceFound}
			<p class="absolute bottom-2 left-2 bg-paper px-2 py-1 text-sm text-ink" role="status">
				Face not found. Face the camera in good light.
			</p>
		{/if}
	</div>

	<fieldset class="mt-4 flex gap-2">
		<legend class="sr-only">Style filter</legend>
		{#each ['all', 'men', 'women'] as f (f)}
			<label
				class="cursor-pointer border-2 border-ink px-3 py-1 text-sm has-[:checked]:bg-ink has-[:checked]:text-paper has-[:focus-visible]:outline-3"
			>
				<input class="sr-only" type="radio" name="filter" value={f} bind:group={filter} />
				{f === 'all' ? 'All' : f === 'men' ? 'Men' : 'Women'}
			</label>
		{/each}
		<label class="ml-auto flex items-center gap-2 text-sm">
			<input type="checkbox" bind:checked={hideHair} /> Hide my hair
		</label>
	</fieldset>

	<ul class="mt-3 grid grid-cols-3 gap-2 sm:grid-cols-4" aria-label="Hairstyles">
		{#each shown as s (s.id)}
			<li>
				<button
					type="button"
					class="relative flex w-full flex-col items-center border-2 p-1 text-xs aria-pressed:border-stripe aria-pressed:bg-white"
					class:border-line={selected?.id !== s.id}
					aria-pressed={selected?.id === s.id}
					onclick={() => (selected = s)}
				>
					<img src={`/styles/${s.id}.svg`} alt="" class="h-14 w-14" />
					<span>{s.name}</span>
					{#if picks.some((p) => p.styleId === s.id)}<span
							class="absolute top-0 right-0 bg-stripe px-1 text-[10px] text-white"
						>
							Match
						</span>{/if}
				</button>
			</li>
		{/each}
	</ul>

	<div class="mt-4 flex flex-wrap gap-2">
		<button
			type="button"
			class="bg-stripe px-4 py-2 font-semibold text-white disabled:opacity-60"
			onclick={find}
			disabled={status !== 'live' || !!busy}
		>
			{busy === 'analyze' ? 'Matching…' : 'Find my match'}
		</button>
		<button
			type="button"
			class="border-2 border-ink px-4 py-2 disabled:opacity-60"
			onclick={save}
			disabled={status !== 'live' || !selected || !!busy}
		>
			{busy === 'save' ? 'Saving…' : 'Save look'}
		</button>
		<button
			type="button"
			class="border-2 border-ink px-4 py-2 disabled:opacity-60"
			onclick={render}
			disabled={status !== 'live' || !selected || !!busy}
		>
			{busy === 'render' ? 'Rendering, about 15 s…' : 'Render realistic'}
		</button>
	</div>
	{#if rendersLeft !== null}<p class="mt-1 text-xs text-muted">
			{rendersLeft} of 3 renders left.
		</p>{/if}
	{#if message}<p class="mt-2 text-sm" role="status">{message}</p>{/if}

	{#if needConsent}<div class="mt-4"><Consent onaccept={consented} /></div>{/if}

	{#if renderUrl}
		<section class="mt-5 border-t-2 border-ink pt-3" aria-labelledby="render-h">
			<h2 id="render-h" class="font-display text-lg font-bold">Realistic render</h2>
			<img
				src={renderUrl}
				alt={`${selected?.name ?? 'Chosen'} haircut rendered on your photo`}
				class="mt-2 w-full border-2 border-ink"
			/>
		</section>
	{/if}

	{#if analysis}
		<section class="mt-5 border-t-2 border-ink pt-3" aria-labelledby="res-h">
			<h2 id="res-h" class="font-display text-lg font-bold">What the model sees</h2>
			<p class="text-sm text-muted">
				Face shape {analysis.faceShape}. Hair {analysis.hairType}, {analysis.hairTexture}, {analysis.hairDensity}.
			</p>
			<ol class="mt-2 space-y-1 text-sm">
				{#each picks as p (p.styleId)}
					<li>
						<strong>{styles.find((s) => s.id === p.styleId)?.name}</strong>: {reason(p.styleId)}
					</li>
				{/each}
			</ol>
		</section>
	{/if}
{/if}
