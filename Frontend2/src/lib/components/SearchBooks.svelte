<!-- call async function to get database results via /api/books/search -->
<script>
    let { optionField, search_text, booksFound = $bindable([]) } = $props();

    //search for text inside field in books
    export async function searchForBooks() {
        console.log(search_text);
        // const response = await fetch(
        //     "/api/books/search?field=" +
        //         encodeURIComponent(optionField) +
        //         "&search_text=" +
        //         encodeURIComponent(search_text),
        // );

        const response = await fetch(
            "/api/books/search?" +
                encodeURIComponent(optionField) +
                "=" +
                encodeURIComponent(search_text),
        );

        console.log(response.status);
        booksFound = await response.json();
        console.log(" ", booksFound);

        //chabge URL
        history.pushState(
            null,
            "",
            "/?" +
                encodeURIComponent(optionField) +
                "=" +
                encodeURIComponent(search_text),
        );
    }
</script>

<button onclick={searchForBooks}>Submit</button>
{#each booksFound as book}
    <p>{book.Title} by {book.Author}</p>
{/each}
