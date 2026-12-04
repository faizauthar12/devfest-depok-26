<script lang="ts">
	import { resolve } from '$app/paths';
	import './layout.css';
	import favicon from '#lib/assets/favicon.svg';
	import { auth } from '#lib/auth.svelte.ts';
	import { onMount } from 'svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	onMount(() => void auth.init());
</script>

<svelte:head>
	<title>Hairstyle try-on</title>
	<link rel="icon" href={favicon} />
</svelte:head>

<div class="mx-auto flex min-h-dvh max-w-3xl flex-col px-4 pb-10">
	<header class="flex items-center justify-between border-b-2 border-ink py-3">
		<a href={resolve('/')} class="font-display text-xl font-bold tracking-tight">Try a cut</a>
		<nav class="flex items-center gap-3 text-sm" aria-label="Main">
			{#if auth.user}
				<a href={resolve('/looks')} class="underline underline-offset-4">My looks</a>
				<button
					type="button"
					class="underline underline-offset-4"
					onclick={() => void auth.signOut()}
				>
					Sign out
				</button>
			{/if}
		</nav>
	</header>
	<main class="flex-1 py-5">
		{@render children()}
	</main>
	<footer class="border-t border-line pt-3 text-xs text-muted">
		Camera video stays in your browser. Only a photo you tap to analyse, save or render is sent.
		Saved looks are deleted after 7 days.
	</footer>
</div>
