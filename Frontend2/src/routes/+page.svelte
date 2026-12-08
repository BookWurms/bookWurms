<script>
	import favicon from "#lib/assets/favicon.svg";
	import Colours from "#lib/components/colours/Colours.svelte"
	import Header from "#lib/components/header/Header.svelte";
	import { onMount } from "svelte";
  import { goto } from "$app/navigation";
	import LoginHandler from "#lib/components/user-interface/LoginHandler.svelte";

	function login() {
		goto("/login")
	}
	
</script>

<div class="page" >
	<h1> landing Page </h1>	
</div>
<LoginHandler/> <br>

<style>
	.page {
		margin-inline: auto;
		max-width: fit-content;
}
</style>

