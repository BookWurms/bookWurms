
<script>
	import { onMount } from "svelte";
	import { setContext } from "svelte";

	// import favicon from "#lib/assets/favicon.svg";
	// import favicon from "#lib/assets/pinky.png";
	import favicon from "#lib/assets/pinkyNoCircle.png";
	import Colours from "#lib/components/colours/Colours.svelte"
	import SearchBar from "../lib/components/search/Searchbar.svelte"
	import Menue from "../lib/components/Menue.svelte";
	import Header from "#lib/components/header/Header.svelte";
  	import { goto } from "$app/navigation";

	/** @type {{children: import('svelte').Snippet}} */
	let { children } = $props();

	// state of hidden side menue
	let menueOpen = $state(false);

	//searchbar 
	//set context for individual pages' search behaviour
	//let searchText = $state("");
	//name Context and declare all from in here that I want to be exposed to the other pages
	//these are properties ofthis object and can be called like object.property
	let searchContext = $state({
		searchText: "",
		enterKey: 0,
		// onSearch: null
	});
	//setting context as variable SearchContext, to be called in the calling code

	setContext("SearchContext",searchContext);
	$effect(() => {
		console.log("input layout ",searchContext.searchText)
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<!-- side menue for all pages -->
<Menue bind:menueOpen />

<!-- move page content when menue opens -->
<main class:menueOpen={menueOpen}>
	<!-- Header -->
	<Header />
	<!-- using global searchbar -->
	<SearchBar 
		bind:search_text = {searchContext.searchText}
		bind:enter_key = {searchContext.enterKey}
		// onSearch={() => {
		// 	// searchContext.onSearch?.();
		// 	searchContext.searchText
		// }}
	/>
	{@render children()}
</main>

<style>
	/* move page to the right when menue opens */
	main {
		transition: margin-left 0.5s;
		/* less white space between logo header and searchbar */
		/* padding-top: 200px; */
		padding-top: 75px;
	}

	main.menueOpen {
		margin-left: 250px;
	}

	/* main.home */
</style>