<script>
	import { goto } from "$app/navigation";
	
	import { onMount } from "svelte";
	
	//searchbar is global in layout.svelte
	//we use Context now
    // import SearchBar from "../lib/components/search/Searchbar.svelte"
	import { getContext } from "svelte";
	//this is landing page and booksearch is in localhost/books
    // import SearchBooks from "#lib/components/search/books/SearchBooks.svelte";

	import favicon from "#lib/assets/favicon.svg";
	import Colours from "#lib/components/colours/Colours.svelte"
	import Header from "#lib/components/header/Header.svelte";
	import LoginHandler from "#lib/components/user-interface/LoginHandler.svelte";

	// using global searchbar context
	const searchContext = getContext("SearchContext");
	// let searchText = $state("");
	$effect(() => {
		console.log("input page ", searchContext.searchText);
	})

	//this is landing page now
	//book search is on page localhost:<port>/books
	// let searchBooksComponent;
	// searchContext.onSearch = () => searchBooksComponent.searchForBooks();
	//no ordinary iff, as we need to get on-the-spot changes
	// if (searchContext.enterKey)
	// 	console.trace("page: if searchContext.enterKey");
	$effect(() => {
		if (searchContext.enterKey)
			console.trace("page: if searchContext.enterKey", searchContext.searchText);
	})
	
	function login() {
		goto("/login")
	}
</script>	

<div class="page" >
	<h1> landing Page </h1>	
</div>
<LoginHandler/> <br>


<a href="/terms">terms</a><br>

<!-- search bar -->
<!-- call Searchbar component and bind search_text from component InputFieldSearchText, -->
<!-- that is used inside component SearchBar -->
<!-- <SearchBar bind:search_text onSearch={() => searchBooksComponent.searchForBooks()} /> -->
<!-- text input field for search text -->
<!-- we do not call searchbar here anymore as it is in global layout.Colours
 we react on emter_key true in InputField -->
<!-- <script>
    let { search_text = $bindable(""), onSearch } = $props();
</script> -->

<!-- search for books is now in page localhost/books
 now we call page individual function on Enter-key -->
<!-- call async function to get database results via /api/books/search
<SearchBooks 
	bind:this={searchBooksComponent}
	searchText={searchContext.searchText} 
/> -->
searchContext.


<style>
	.page {
		margin-inline: auto;
		max-width: fit-content;
}
</style>




