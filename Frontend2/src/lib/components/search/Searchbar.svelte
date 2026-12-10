<script>
    import InputField from "#lib/components/input/InputField.svelte";
    import SubmitButton from "../buttons/SubmitButton.svelte";
    // import SearchBooks from "#lib/components/search-bars/SearchBooks.svelte";
    // let { input_text = $bindable(""), onSearch } = $props();
    // let { input_text = $bindable("")  } = $props();
    let { search_text = $bindable("")  } = $props();
    // let booksFound = $state([]);
    // let searchBooksComponent;

    $effect(() => {
        console.log("Input Searchbar ", search_text);
    })
</script>

<!-- text input field for search text-->
<!-- <InputFieldSearchText bind:search_text onSearch={() => searchBooksComponent.searchForBooks()} /> -->
<!-- <InputField bind:search_text {onSearch} /> -->
<!-- <InputField bind:input_text /> -->
<InputField bind:input_text={search_text} />
 
<!-- call async function to get database results via /api/books/search -->
<!-- <SearchBooks/> -->

<!-- call async function to get database results via /api/books/search -->
<!-- <SearchBooks 
	bind:this={searchBooksComponent}
	search_text={search_text} 
	bind:booksFound
/> -->
<!-- <SubmitButton {onSearch} /> -->
 
