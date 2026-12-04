<script lang="ts">
	import { onDestroy, onMount } from 'svelte';
	import type { FaceLandmarker } from '@mediapipe/tasks-vision';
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
	import { loadVision, track } from '#lib/vision.ts';
	import Consent from '#lib/Consent.svelte';

	let video = $state<HTMLVideoElement>()!;
	let stream: MediaStream | null = null;
	let landmarker: FaceLandmarker | null = null;
	let raf = 0;
	let lastMeasure: Measurement | null = null;

	let styles = $state<Style[]>([]);
	let filter = $state<'men' | 'women' | 'all'>('all');
	let selected = $state<Style | null>(null);
	let status = $state<'idle' | 'starting' | 'live' | 'error'>('idle');
	let cameraError = $state('');
	let faceFound = $state(false);
	let analysis = $state<Analysis | null>(null);
	let busy = $state<'' | 'analyze' | 'render'>('');
	let message = $state('');
	let needConsent = $state(false);
	let rendersLeft = $state<number | null>(null);
	let original = $state(''); // the photo the render was made from
	let result = $state(''); // the generated photo
	let resultName = $state('');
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
		if (original) URL.revokeObjectURL(original);
		if (result) URL.revokeObjectURL(result);
	});

	async function start() {
		status = 'starting';
		cameraError = '';
		try {
			stream = await startCamera(video);
			landmarker = await loadVision();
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

	// Tracking only reports whether a face is in frame and measures it. Nothing is drawn on the video.
	function loop() {
		let last = 0;
		const tick = (now: number) => {
			if (landmarker && video.readyState >= 2 && now - last > 250) {
				last = now;
				const lm = track(landmarker, video, now);
				if (!!lm !== faceFound) faceFound = !!lm;
				lastMeasure = lm ? measure(lm) : null;
			}
			raf = requestAnimationFrame(tick);
		};
		raf = requestAnimationFrame(tick);
	}

	// Runs an action that sends a photo; asks for consent first if the server says it is missing.
	async function guarded(label: 'analyze' | 'render', fn: () => Promise<void>) {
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
				message = 'The 3 renders are used up.';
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

	// One tap: freeze the frame, save it, ask the image model for the new haircut, show both photos.
	const tryOn = () =>
		guarded('render', async () => {
			if (!selected) return;
			if (!faceFound)
				throw new ApiError(400, 0, 'No face found yet. Face the camera in good light.');
			const frame = await snapshot(video, true);
			const id = await saveLook(frame, selected.id, analysis);
			rendersLeft = await renderLook(id, frame);
			if (original) URL.revokeObjectURL(original);
			if (result) URL.revokeObjectURL(result);
			original = URL.createObjectURL(frame);
			result = await imageUrl(id, 'render');
			resultName = selected.name;
			message = 'Done. It is also saved in My looks.';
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
			See a real haircut on your own face.
		</h1>
		<p class="mt-3 max-w-prose text-muted">
			Sign in with Google, take a photo with your camera, pick a style, and an AI model generates
			your photo with that haircut.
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
		<video
			bind:this={video}
			class="h-full w-full -scale-x-100 object-cover"
			playsinline
			muted
			aria-label="Your live camera"
		></video>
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
					<span class="py-2 text-sm font-semibold">{s.name}</span>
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
			onclick={tryOn}
			disabled={status !== 'live' || !selected || !!busy}
		>
			{busy === 'render'
				? 'Generating your photo, about 10 s…'
				: `Try ${selected?.name ?? 'a style'} on me`}
		</button>
		<button
			type="button"
			class="border-2 border-ink px-4 py-2 disabled:opacity-60"
			onclick={find}
			disabled={status !== 'live' || !!busy}
		>
			{busy === 'analyze' ? 'Matching…' : 'Find my match'}
		</button>
	</div>
	{#if rendersLeft !== null}<p class="mt-1 text-xs text-muted">
			{rendersLeft} of 3 renders left.
		</p>{/if}
	{#if message}<p class="mt-2 text-sm" role="status">{message}</p>{/if}

	{#if needConsent}<div class="mt-4"><Consent onaccept={consented} /></div>{/if}

	{#if result}
		<section class="mt-5 border-t-2 border-ink pt-3" aria-labelledby="render-h">
			<h2 id="render-h" class="font-display text-lg font-bold">{resultName} on you</h2>
			<div class="mt-2 grid grid-cols-2 gap-2">
				<figure>
					<img src={original} alt="You, as you are now" class="w-full border-2 border-line" />
					<figcaption class="mt-1 text-xs text-muted">Before</figcaption>
				</figure>
				<figure>
					<img
						src={result}
						alt={`${resultName} haircut generated on your photo`}
						class="w-full border-2 border-ink"
					/>
					<figcaption class="mt-1 text-xs text-muted">After, generated by AI</figcaption>
				</figure>
			</div>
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
