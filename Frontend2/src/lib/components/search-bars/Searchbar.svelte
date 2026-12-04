<script>
    import InputFieldSearchText from "#lib/components/search-bars/InputFieldSearchText.svelte";
    import SubmitButton from "../buttons/SubmitButton.svelte";
    // import SearchBooks from "#lib/components/search-bars/SearchBooks.svelte";
    let { search_text = $bindable(""), onSearch } = $props();
    // let booksFound = $state([]);
    // let searchBooksComponent;
</script>

<!-- text input field for search text-->
<!-- <InputFieldSearchText bind:search_text onSearch={() => searchBooksComponent.searchForBooks()} /> -->
<InputFieldSearchText bind:search_text {onSearch} />
<!-- call async function to get database results via /api/books/search -->
<!-- <SearchBooks/> -->

<!-- call async function to get database results via /api/books/search -->
<!-- <SearchBooks 
	bind:this={searchBooksComponent}
	search_text={search_text} 
	bind:booksFound
/> -->
<SubmitButton {onSearch} />
 
