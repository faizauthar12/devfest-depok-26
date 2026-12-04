<script lang="ts">
	import { giveConsent } from './api';

	let { onaccept }: { onaccept: () => void } = $props();
	let busy = $state(false);
	let error = $state('');

	async function accept() {
		busy = true;
		error = '';
		try {
			await giveConsent();
			onaccept();
		} catch {
			error = 'Could not save your choice. Try again.';
		} finally {
			busy = false;
		}
	}
</script>

<section class="border-2 border-ink bg-white p-4" aria-labelledby="consent-h">
	<h2 id="consent-h" class="font-display text-lg font-bold">Before we send a photo</h2>
	<p class="mt-2 text-sm">
		When you tap Find my match, Save or Render, one photo of you is sent to Google AI models on
		Vertex AI. Saved looks are kept for 7 days and you can delete them any time. Your photo is not
		used to train Google models.
	</p>
	<button
		type="button"
		class="mt-3 bg-stripe px-4 py-2 font-semibold text-white disabled:opacity-60"
		onclick={accept}
		disabled={busy}
	>
		{busy ? 'Saving…' : 'I agree'}
	</button>
	{#if error}<p role="alert" class="mt-2 text-sm text-stripe">{error}</p>{/if}
</section>
