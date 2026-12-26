<script>
	import { goto } from "$app/navigation";
	
	import { onMount } from "svelte";
	
	//searchbar is global in layout.svelte
	//we use Context now
	import { getContext } from "svelte";

	import favicon from "#lib/assets/favicon.svg";
	import Colours from "#lib/components/colours/Colours.svelte"
	import Header from "#lib/components/header/Header.svelte";
	import LoginHandler from "#lib/components/user-interface/LoginHandler.svelte";

	// using global searchbar context
	const searchContext = getContext("SearchContext");
	$effect(() => {
		console.trace("searchContext.searchText: ", searchContext.searchText);
	})

	//no ordinary if, as we need to get on-the-spot changes
	$effect(() => {
		if (searchContext.enterKey)
			console.trace("searchContext.searchText: ", searchContext.searchText);
	})
	
	function login() {
		goto("/login")
	}
</script>	

<div class="page" >
	<h1> landing Page </h1>	
</div>
<LoginHandler/> <br>


<a href="/terms">terms</a><br>

<style>
	.page {
		margin-inline: auto;
		max-width: fit-content;
}
</style>




