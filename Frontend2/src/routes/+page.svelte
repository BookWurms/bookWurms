<script>
    import SearchBar from "../lib/components/search-bars/Searchbar.svelte"
    import SearchBooks from "#lib/components/search-bars/SearchBooks.svelte";

    let search_text = $state("");
    let searchBooksComponent;
</script>

<h1> landing Page </h1>

<a href="/login">login</a><br>

<a href="/privacy">Privacy Policy</a><br>

<a href="/signup">signup</a><br>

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

	