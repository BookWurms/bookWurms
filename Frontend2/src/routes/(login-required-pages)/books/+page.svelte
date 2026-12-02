<script>
	import { onMount, tick } from "svelte";
	import BookGrid from "#lib/components/grids/BookGrid.svelte";
	import BookPreviewCard from "#lib/components/cards/BookPreviewCard.svelte";
    import { goto } from "$app/navigation";

	function openBookPage(id) {
		goto(`/books/${id}`);
	}

	
	let books = $state([]);
	let i = 3; // Testing variable for Generating a single book.
	
	onMount(async () => {
		const response = await fetch("/api/books");
		books = await response.json();
	});
	</script>
	
<BookGrid buttonOnClicked={openBookPage} />

<!-- Generating a Single Book for Testing -->
<!-- {#if books.length > 0}
	<BookPreviewCard
		id={books[i].ID}
		title={books[i].Title}
		author={books[i].Author}
		description={books[i].DescriptionHTML}
	/>
{/if} -->

<center>
	<a href="/">back</a><br>
</center>

<center>
	<a href="/feed">feed</a><br>
</center>

<center>
	<a href="/profile">profile</a><br>
</center>

<center>
	<a href="/settings">settings</a><br>
</center>
