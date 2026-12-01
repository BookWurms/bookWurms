<script>
	import { onMount, tick } from "svelte";
	import BookPreviewCard from "./BookPreviewCard.svelte";
	import Pagniation from "./Pagniation.svelte";

	let books = $state([]);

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

<div class ="grid">
	{#each books.slice(0, 3) as book, i}
		<BookPreviewCard
		title={books[i].Title}
		author={books[i].Author}
		description={books[i].DescriptionHTML}
		/>
	{/each}
</div>

<center>
	<div class="tabs">
		<Pagniation />
	</div>
</center>

<style>
	.grid {
		display: grid;
		grid-template-columns: repeat(3, 340px);
		gap: 20px;
		max-width: fit-content;
		margin-inline: auto;
	}

	.tabs {
		display: table-row;
		/* margin-inline: auto; */
		/* justify-content: center; */
		
	}

</style>