<script>
	import favicon from "#lib/assets/favicon.svg";
	import Menue from "../lib/components/Menue.svelte";

	/** @type {{children: import('svelte').Snippet}} */
	let { children } = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<Menue />

{@render children()}
