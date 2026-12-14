<script>
	import { onMount, tick } from "svelte";
	import BookGrid from "#lib/components/grids/BookGrid.svelte";
	import BookPreviewCard from "#lib/components/cards/BookPreviewCard.svelte";
    import { goto } from "$app/navigation";
	import { getContext } from "svelte";

	const searchContext = getContext("SearchContext");
	
	
	function openBookPage(id) {
		goto(`/books/${id}`);
		
		function addBookToLibrary(id) {
			print("added to library")
		}
	}
	
	async function searchBooks() {
		const response = await fetch("/api/books/searchInAllFields?" + encodeURIComponent(searchContext.searchText));
		books = await response.json();
		
	}
	let books = $state([]);
	
	onMount(async () => {
		const response = await fetch("/api/books");
		books = await response.json();
	});

	$effect(() => {
		if (searchContext.enterKey)
		{
			searchBooks();
			searchContext.enterKey = false;
		}
	})
	</script>
	
<BookGrid buttonOnClicked={openBookPage} />
 <!-- <BookGrid { books } buttonOnClicked={openBookPage} /> -->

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
