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
	// let searchText = $state("");
	$effect(() => {
		console.log("input page ", searchContext.searchText);
	})

	
	//no ordinary iff, as we need to get on-the-spot changes
	$effect(() => {
		if (searchContext.enterKey)
			console.trace("page: if searchContext.enterKey", searchContext.searchText);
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

<!-- search bar -->
<!-- we do not call searchbar here anymore as it is in global layout.Colours -->
<!-- we react on emter_key true in InputField -->
<!-- now we call page individual function on Enter-key -->

<style>
	.page {
		margin-inline: auto;
		max-width: fit-content;
}
</style>




