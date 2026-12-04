<script lang="ts">
	import { resolve } from '$app/paths';
	import { onDestroy } from 'svelte';
	import { auth } from '#lib/auth.svelte.ts';
	import {
		deleteAll,
		deleteLook,
		getCatalog,
		imageUrl,
		listLooks,
		type Look,
		type Style
	} from '#lib/api.ts';

	type Item = Look & { snap: string; render: string };
	let items = $state<Item[]>([]);
	let styles = $state<Style[]>([]);
	let phase = $state<'loading' | 'ready' | 'error'>('loading');
	let confirmAll = $state(false);
	let message = $state('');

	const name = (id: string) => styles.find((s) => s.id === id)?.name ?? id;

	async function load() {
		phase = 'loading';
		try {
			styles = await getCatalog();
			const looks = await listLooks();
			items = await Promise.all(
				looks.map(async (l) => ({
					...l,
					snap: await imageUrl(l.id, 'snapshot'),
					render: l.hasRender ? await imageUrl(l.id, 'render') : ''
				}))
			);
			phase = 'ready';
		} catch {
			phase = 'error';
		}
	}
	$effect(() => {
		if (auth.user) void load();
	});
	onDestroy(() =>
		items.forEach((i) => [i.snap, i.render].filter(Boolean).forEach((u) => URL.revokeObjectURL(u)))
	);

	async function remove(id: string) {
		try {
			await deleteLook(id);
			items = items.filter((i) => i.id !== id);
		} catch {
			message = 'Could not delete. Try again.';
		}
	}
	async function removeAll() {
		try {
			await deleteAll();
			items = [];
			confirmAll = false;
		} catch {
			message = 'Could not delete everything. Try again.';
		}
	}
</script>

<h1 class="font-display text-3xl font-bold">My looks</h1>
{#if !auth.ready}
	<p class="mt-3">Loading…</p>
{:else if !auth.user}
	<p class="mt-3">
		Sign in on the <a class="underline" href={resolve('/')}>home page</a> to see your looks.
	</p>
{:else if phase === 'loading'}
	<p class="mt-3">Loading your looks…</p>
{:else if phase === 'error'}
	<p class="mt-3" role="alert">
		Could not load your looks. <button type="button" class="underline" onclick={load}>
			Try again
		</button>
	</p>
{:else if items.length === 0}
	<p class="mt-3 text-muted">
		Nothing saved yet. Try a style on the <a class="underline" href={resolve('/')}>home page</a> and tap
		Save look.
	</p>
{:else}
	<ul class="mt-4 grid gap-4 sm:grid-cols-2">
		{#each items as i (i.id)}
			<li class="border-2 border-ink bg-white p-2">
				<div class="grid gap-1" class:grid-cols-2={!!i.render}>
					<img src={i.snap} alt={`${name(i.styleId)} your photo`} class="w-full" />
					{#if i.render}<img
							src={i.render}
							alt={`${name(i.styleId)} realistic render`}
							class="w-full"
						/>{/if}
				</div>
				<div class="mt-2 flex items-center justify-between text-sm">
					<span>
						<strong>{name(i.styleId)}</strong>, expires {new Date(i.expiresAt).toLocaleDateString()}
					</span>
					<button
						type="button"
						class="underline"
						onclick={() => remove(i.id)}
						aria-label={`Delete ${name(i.styleId)} look`}
					>
						Delete
					</button>
				</div>
			</li>
		{/each}
	</ul>
	<div class="mt-6 border-t border-line pt-3">
		{#if confirmAll}
			<p class="text-sm">
				Delete all {items.length} looks and their photos? This cannot be undone.
			</p>
			<button type="button" class="mt-2 bg-stripe px-3 py-1 text-white" onclick={removeAll}>
				Delete all
			</button>
			<button type="button" class="ml-2 underline" onclick={() => (confirmAll = false)}>
				Cancel
			</button>
		{:else}
			<button type="button" class="underline" onclick={() => (confirmAll = true)}>
				Delete all my looks
			</button>
		{/if}
		{#if message}<p role="alert" class="mt-2 text-sm text-stripe">{message}</p>{/if}
	</div>
{/if}
