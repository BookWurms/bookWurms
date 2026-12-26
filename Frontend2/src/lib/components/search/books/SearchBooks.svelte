<!-- call async function to get database results via /api/books/search -->
<script>
    let { searchText, booksFound = $bindable([]) } = $props();
    
    //search for text inside field in books
    //export to make it a reusable component and expose to other components
    export async function searchForBooks() {
        console.log(searchText);
        const response = await fetch(
            "/api/books/search?field=Author" +
                "&search_text=" +
                encodeURIComponent(searchText),
        );

        console.log(response.status);
        booksFound = await response.json();
        console.log(" ", booksFound);

        //chabge URL
        history.pushState(
            null,
            "",
            "/?field=" +
                encodeURIComponent(optionField) +
                "&search_text=" +
                encodeURIComponent(search_text),
        );
    }
</script>

<button onclick={searchForBooks}>Submit</button>
{#each booksFound as book}
    <p>{book.Title} by {book.Author}</p>
{/each}
