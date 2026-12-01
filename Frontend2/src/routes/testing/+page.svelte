<script>
	import { onMount, tick } from "svelte";
	import BookGrid from "#lib/components/BookGrid.svelte";
	import BookPreviewCard from "#lib/components/BookPreviewCard.svelte";

	let books = $state([]);
	let i = 3;

	onMount(async () => {
		const response = await fetch("/api/books");
		books = await response.json();
	});
</script>

<BookGrid />
<!-- 
{#if books.length > 0}
	<BookPreviewCard
		title={books[i].Title}
		author={books[i].Author}
		description={books[i].DescriptionHTML}
		/>
{/if} -->
