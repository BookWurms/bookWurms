
<script>
	import { onMount } from "svelte";
	import { setContext } from "svelte";

	//for checking which page we are on, so to display search bar or not
	import { page } from "$app/state";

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
	//name Context and declare all from in here that I want to be exposed to the other pages
	//these are properties of this object and can be called like object.property
	let searchContext = $state({
		searchText: "",
		enterKey: 0,
	});
	//setting context as variable SearchContext, to be called in the calling code
	setContext("SearchContext",searchContext);

	$effect(() => {
		console.trace("searchContext.searchText: ",searchContext.searchText)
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

	<div class="Search">
		<!-- using global searchbar -->
		<!-- only on certain pages available -->
		{#if page.url.pathname !== "/" && 
			page.url.pathname !== "/login" && 
			page.url.pathname !== "/imprint" && page.url.pathname !== "/privacy" && page.url.pathname !== "/terms"}
			<SearchBar 
				bind:search_text = {searchContext.searchText}
				bind:enter_key = {searchContext.enterKey}
			/>
		{/if}
	</div>
	
	{@render children()}
</main>

<style>
	/* move page to the right when menue opens */
	main {
		transition: margin-left 0.5s;
		padding-top: 100px;
	}

	main.menueOpen {
		margin-left: 250px;
	}

	.Search {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 0px;
		margin-bottom: 25px;
	}

	/* main.home */
</style>