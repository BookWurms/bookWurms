
<script>
	// import favicon from "#lib/assets/favicon.svg";
	import favicon from "#lib/assets/pinky.png";
	import Colours from "#lib/components/colours/Colours.svelte"
	import Search from "../lib/components/search-bars/Searchbar.svelte"
	import Menue from "../lib/components/Menue.svelte";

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
	{@render children()}
</main>

<style>
	/* move page to the right when menue opens */
	main {
		transition: margin-left 0.5s;
	}

	main.menueOpen {
		margin-left: 300px;
	}
</style>
