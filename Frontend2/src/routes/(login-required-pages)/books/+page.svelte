<script>
	import { onMount, tick } from "svelte";
	import BookGrid from "#lib/components/grids/BookGrid.svelte";
	import BookSearchedForGrid from "#lib/components/grids/BookGrid_TakeInBookList.svelte"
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
	
	let books = $state([]);
	
	async function getAllBooks() {
		const response = await fetch("/api/books");
		books = await response.json();
	}

	async function searchBooks(saveHistory = true) {
		const response = await fetch("/api/books/searchInAllFields?" + encodeURIComponent(searchContext.searchText));
		books = await response.json();

		//change URL
		if (saveHistory){
			//href tells the browser to navigate to that page and changes the url
			//and creates browser history entry
			//location = the current pages url objects
			window.location.href = "/books?searchbartext=" + encodeURIComponent(searchContext.searchText)
		}
	}
	
	onMount(() => {
		async function restorePage () {
			// const response = await fetch("/api/books");
			// books = await response.json();
			
			// recreate page from history or bookmark
			const params = new URLSearchParams(window.location.search);
			searchContext.searchText = params.get("searchbartext") || "";
			
			if (searchContext.searchText) {
				await searchBooks(false);
			}
			else {
				getAllBooks();
			}
		}
		window.addEventListener("popstate", restorePage);

		//restore bookmark
		restorePage();

		return () => {
			window.addEventListener("popstate", restorePage);
		}
	});

	$effect(() => {
		if (searchContext.enterKey)
		{ 
			if (searchContext.searchText)
				searchBooks();
			else
				getAllBooks();
			searchContext.enterKey = false;
		}
	})
</script>

<svelte:head>
	<title>
		Book search for '{searchContext.searchText}''
	</title>
</svelte:head>
	
<!-- Hand into grid our searched for book list -->
<!-- <BookGrid buttonOnClicked={openBookPage} /> -->
<BookSearchedForGrid { books } buttonOnClicked={openBookPage} />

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
