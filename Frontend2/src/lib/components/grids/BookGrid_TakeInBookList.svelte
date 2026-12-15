<script>
	import { onMount, tick } from "svelte";
	import BookPreviewCard from "../cards/BookPreviewCard.svelte";
	import Pagniation from "../misc/Pagniation.svelte";

	const booksPerPage = 6;
	let 	numberOfColumns = 2;
	let { buttonOnClicked, addToLibrary, books } = $props();

	// let books = $state([]);
	let page = $state(1);
	let totalPages = $derived(Math.ceil(books.length / booksPerPage));

	// onMount(async () => {
	// 	const response = await fetch("/api/books");
	// 	books = await response.json();
	// });
</script>

<div class ="grid" style:--columns={numberOfColumns}>
	{#each books.slice((page - 1) * booksPerPage, page * booksPerPage) as book}
		<BookPreviewCard
		id={book.ID}
		title={book.Title}
		author={book.Author}
		description={book.DescriptionHTML}
		{buttonOnClicked}
		{addToLibrary}
		/>
	{/each}
</div>

<center>
	<div class="tabs">
		<Pagniation bind:page {totalPages} />
	</div>
</center>

<style>
		.grid {
		display: grid;
		grid-template-columns: repeat(var(--columns), 500px);
		gap: 20px;
		justify-content: center;
		max-width: fit-content;
		margin-inline: auto;
	}
	.tabs {
		display: table-row;		
	}
</style>