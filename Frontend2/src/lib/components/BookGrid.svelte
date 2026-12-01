<script>
	import { onMount, tick } from "svelte";
	import BookPreviewCard from "./BookPreviewCard.svelte";
	import Pagniation from "./Pagniation.svelte";

	const perPage = 9;
	let 	columnCount = 3;

	let books = $state([]);
	let page = $state(1);
	let totalPages = $derived(Math.ceil(books.length / perPage));

	onMount(async () => {
		const response = await fetch("/api/books");
		books = await response.json();
	});
</script>


<!-- {#if books.length > 0}
	<BookPreviewCard
		title={books[0].Title}
		author={books[0].Author}
		description={books[0].DescriptionHTML}
		/>
{/if} -->

<div class ="grid" style:--columns={columnCount}>
	{#each books.slice((page - 1) * perPage, page * perPage) as book}
		<BookPreviewCard
		id={book.ID}
		title={book.Title}
		author={book.Author}
		description={book.DescriptionHTML}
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
		grid-template-columns: repeat(var(--columns), 340px);
		gap: 20px;
		max-width: fit-content;
		margin-inline: auto;
	}
	.tabs {
		display: table-row;
		/* margin-inline: auto; */
		
	}
</style>