<script>
	import { onMount, tick } from "svelte";
	import BookGrid from "#lib/components/grids/BookGrid.svelte";
	import BookPreviewCard from "#lib/components/cards/BookPreviewCard.svelte";
    import { goto } from "$app/navigation";

	function openBookPage(id) {
		goto(`/books/${id}`);

	function addBookToLibrary(id) {
		print("added to library")
	}
	}

	let books = $state([]);
	
	onMount(async () => {
		const response = await fetch("/api/books");
		books = await response.json();
	});
	</script>
	
<BookGrid buttonOnClicked={openBookPage} />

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
