<script>
	import { goto } from "$app/navigation";
	
	import { onMount } from "svelte";
	import { getContext } from "svelte";

    // import SearchBar from "../lib/components/search/Searchbar.svelte"
    import SearchBooks from "#lib/components/search/books/SearchBooks.svelte";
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

	let searchBooksComponent;
	searchContext.onSearch = () => searchBooksComponent.searchForBooks();
	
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
	
	<!-- call async function to get database results via /api/books/search -->
	<SearchBooks 
		bind:this={searchBooksComponent}
		searchText={searchContext.searchText} 
/>


<style>
	.page {
		margin-inline: auto;
		max-width: fit-content;
}
</style>
