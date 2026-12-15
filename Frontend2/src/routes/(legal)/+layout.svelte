<!-- shared layout for /imprint, /privacy and /terms -->
<script>
	/** @type {{children: import('svelte').Snippet}} */
	let { children } = $props();
</script>

<article class="legal">
	{@render children()}

	<p class="links">
		<a href="/imprint">Imprint</a> ·
		<a href="/privacy">Privacy Policy</a> ·
		<a href="/terms">Terms of Service</a>
	</p>
</article>

<style>
	/* :global() because the h2 / .updated elements live in the child pages,
	   not in this layout. .legal keeps it scoped to the legal pages only. */
	.legal {
		max-width: 800px;
		margin: 0 auto;
		padding: 0 24px 64px;
		line-height: 1.6;
	}

	.legal :global(h2) {
		margin-top: 2em;
	}

	.legal :global(.updated) {
		font-style: italic;
	}

	.legal :global(.sub) {
		font-size: 0.6em;
		font-weight: normal;
	}

	.links {
		margin-top: 3em;
	}
</style>
