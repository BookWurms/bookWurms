<script>
    import SearchBar from "../lib/components/search-bars/Searchbar.svelte"
    import SearchBooks from "#lib/components/search-bars/SearchBooks.svelte";
	import favicon from "#lib/assets/favicon.svg";
	import Colours from "#lib/components/colours/Colours.svelte"
	import Header from "#lib/components/header/Header.svelte";
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import LoginHandler from "#lib/components/user-interface/LoginHandler.svelte";

    let search_text = $state("");
    let searchBooksComponent;
	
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
<SearchBar bind:search_text onSearch={() => searchBooksComponent.searchForBooks()} />
	
	<!-- call async function to get database results via /api/books/search -->
	<SearchBooks 
	bind:this={searchBooksComponent}
	search_text={search_text} 
/>


<style>
	.page {
		margin-inline: auto;
		max-width: fit-content;
}
</style>
