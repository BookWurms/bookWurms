<!-- call async function to get database results via /api/books/search -->
<script>
    // let { optionField, search_text, booksFound = $bindable([]) } = $props();
    let { search_text, booksFound = $bindable([]) } = $props();
    //change to expose to other components 
    // export {searchForBooks};

    //search for text inside field in books
    //change for reusable component
    // async function searchForBooks() {
    export async function searchForBooks() {
        console.log(search_text);
        //search in ALL fields
        // const response = await fetch(
        //     "/api/books/search?field=" +
        //         encodeURIComponent(optionField) +
        //         "&search_text=" +
        //         encodeURIComponent(search_text),
        // );
        const response = await fetch(
            "/api/books/search?field=Author" +
                "&search_text=" +
                encodeURIComponent(search_text),
        );

        console.log(response.status);
        booksFound = await response.json();
        console.log(" ", booksFound);

    //     //chabge URL
    //     history.pushState(
    //         null,
    //         "",
    //         "/?field=" +
    //             encodeURIComponent(optionField) +
    //             "&search_text=" +
    //             encodeURIComponent(search_text),
    //     );
    }
</script>

<button onclick={searchForBooks}>Submit</button>
{#each booksFound as book}
    <p>{book.Title} by {book.Author}</p>
{/each}
