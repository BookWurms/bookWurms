<script>
	import { onMount, tick } from "svelte";
	/* 
	onMount is sveltes function that says "do this when the page is opened." 
	So an event handler for onPageOpened.
	 */

	//declaring props
	//props are a way for parent components to pass information to a child
	import DropdownSearchableFields from "#lib/components/search-bars/DropdownSearchableFields.svelte";
	import InputFieldSearchText from "#lib/components/search-bars/InputFieldSearchText.svelte";
	import SearchBooks from "#lib/components/search-bars/SearchBooks.svelte";

	let books = $state([]);
	// we can create variables like this, in our case its a book array
	// State means that the variable is REACTIVE. so the variable redraws the page when it changes.
	let message = $state("");

	/* 
	This one should be self explanitory but async function just means that its asynchronous and
	will wait for the data. in this case if we had a ton of books to load or users, it streams it in the background.
	*/
	async function loadBooks() {
		const response = await fetch("/api/books");
		books = await response.json();
	}

	/* DropdownSearchableFields
	You can bind an event by calling event as a parameter. so the event Upload will now do the following stuff
	in this case its going to register our post request.
	*/
	async function upload(event) {
		event.preventDefault();
		const formData = new FormData(event.currentTarget);
		const response = await fetch("/api/books", {
			method: "POST",
			body: formData,
		});
		message = await response.text();
		await loadBooks();
	}

	// Dropdown options of fields of structure books, that are tagged as 'searchable'
	// chosen option, the field we search in for our text
	let optionField = $state("");

	//text input field for text to be searched for
	let search_text = $state("");

	//booklist as result of our search
	let booksFound = $state([]);
	let searchBooksComponent;

	//after this is all defined, we just call the get all books API like this.
	//async allows a function to use await
	// onMount(() => {
	onMount(async() => {
		loadBooks();
		
		//bookmarked search URL
		//get parameters from URL bar
		const autofill__search_text = new URLSearchParams(
			window.location.search,
		).get("search_text");
		const autofill__optionField = new URLSearchParams(
			window.location.search,
		).get("field");

		// use values from URL and show list
		// fill text input field
		if (autofill__search_text) {
			search_text = autofill__search_text;

			//select dropdown option from URL
			if (autofill__optionField) {
				optionField = autofill__optionField;
			}

			//wait until child component /components/SearchBooks.svelte receives updated values
			await tick();
			//do search and list books
			await searchBooksComponent.searchForBooks();
		}
	});
</script>

<h1>BookWurm</h1>

<h2>GET All Books</h2>
<!-- each just means for each, so for each book, print title and author. else say no books or loading. -->
{#each books as book}
	<p>{book.Title} by {book.Author}</p>
{:else}
	<p>loading...</p>
{/each}

<h2>GET Books by Search</h2>
<!-- dropdown for searchable fields/columns -->
<!-- GORM field tag 'searchable' -->
<DropdownSearchableFields bind:optionField />
<!-- text input field for search text-->
<InputFieldSearchText bind:search_text onSearch={() => searchBooksComponent.searchForBooks()} />
<!-- call async function to get database results via /api/books/search -->
<SearchBooks 
	bind:this={searchBooksComponent}
	optionField={optionField}
	search_text={search_text} 
	bind:booksFound
/>

<h2>Upload a book</h2>
<form onsubmit={upload}>
	<input type="file" name="ebook" accept=".epub" />
	<button type="submit">Upload</button>
</form>

{#if message}
	<p>{message}</p>
{/if}
