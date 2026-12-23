<script>
	import { page } from "$app/state";
	import { SvelteReader } from "svelte-reader";
</script>

<div class="reader">
	<SvelteReader
		url={`/api/books/${page.params.id}/file`}
		epubInitOptions={{ openAs: "epub" }}
		epubOptions={{ spread: "none", width: 700, height: 1000 }}
		getRendition={(rendition) => rendition.themes.fontSize("150%")}

	/>
</div>

<style>
	
	.reader {
		position: fixed;
		top: 64px;
		left: 0;
		right: 0;
		bottom: 0;
	}

	.reader :global(.epub-container) {
		margin: 0 auto;
	}
</style>