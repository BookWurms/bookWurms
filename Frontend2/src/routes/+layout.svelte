
<script>
	// import favicon from "#lib/assets/favicon.svg";
	import favicon from "#lib/assets/pinky.png";
	import Colours from "#lib/components/colours/Colours.svelte"
	import Search from "../lib/components/search-bars/Searchbar.svelte"
	import Menue from "../lib/components/Menue.svelte";
	import Header from "#lib/components/header/Header.svelte";
	import { onMount } from "svelte";
  import { goto } from "$app/navigation";

	/** @type {{children: import('svelte').Snippet}} */
	let { children } = $props();

	// state of hidden side menue
	let menueOpen = $state(false);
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

</style>