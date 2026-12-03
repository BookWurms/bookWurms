<script>
	import { onMount, tick } from "svelte";
	import BookGrid from "#lib/components/BookGrid.svelte";
	import BookPreviewCard from "#lib/components/BookPreviewCard.svelte";

	let books = $state([]);
	let i = 3; // Testing variable for Generating a single book.

	onMount(async () => {
		const response = await fetch("/api/books");
		books = await response.json();
	});
</script>

<BookGrid />

<!-- Generating a Single Book for Testing -->
<!-- {#if books.length > 0}
	<BookPreviewCard
		id={books[i].ID}
		title={books[i].Title}
		author={books[i].Author}
		description={books[i].DescriptionHTML}
	/>
{/if} -->