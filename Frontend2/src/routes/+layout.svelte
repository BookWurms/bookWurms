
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
	//set context for individual pages search behaviour
	// let searchText = $state("");
	let searchContext = $state({
		searchText: "",
		onSearch: null
	});
	setContext("search",searchContext);
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<!-- side menue for all pages -->
<Menue  	bind:menueOpen />

<!-- move page content when menue opens -->
<main class:menueOpen={menueOpen}>
	<!-- Header -->
	<Header />

	<!-- using global searchbar -->
	<SearchBar 
		bind:searchText={searchContext.searchText}
		onSearch={() => {
			console.log("input ",searchContext.searchText);
			searchContext.onSearch?.();
		}}
	/>
	{@render children()}
</main>

<style>
	/* move page to the right when menue opens */
	main {
		transition: margin-left 0.5s;
		padding-top: 200px;
	}

	main.menueOpen {
		margin-left: 250px;
	}

	/* main.home */
</style>