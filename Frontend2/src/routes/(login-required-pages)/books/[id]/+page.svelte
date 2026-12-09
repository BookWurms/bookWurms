<script>
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import BookFullPreviewCard from "#lib/components/cards/BookFullPreviewCard.svelte";
	
	let book = $state();

	onMount(async () => {
	const response = await fetch("/api/books");
	const books = await response.json();
	book = books.find((thisBook) => thisBook.ID == page.params.id);
	});
</script>

<div class="container">	
{#if book}
	<BookFullPreviewCard
		id={book.ID}
		title={book.Title}
		author={book.Author}
		description={book.DescriptionHTML}
	/>
	<a href={`/books/${book.ID}/ebookreader`}>Read this book</a>
{/if}
</div>

<style>
	.container {
		margin: auto;
		display: flex;
		justify-content: center;
}
</style>

<center>
	<a href="/books">back</a><br>
</center>
