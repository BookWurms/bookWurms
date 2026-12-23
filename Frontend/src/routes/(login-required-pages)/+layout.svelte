<script>
	import LogoffButton from "#lib/components/buttons/LogoffButton.svelte";
		/** @type {{children: import('svelte').Snippet}} */
	let { children } = $props();
</script>

<LogoffButton />


{@render children()}


<style>

</style>