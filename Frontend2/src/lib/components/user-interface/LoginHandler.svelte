<script>
	import { onMount } from "svelte";
  import { goto } from "$app/navigation";

	function login() {
		goto("/login")
	}

</script>


<!-- <button class=login onclick={() => (open = !open)} >Log In </button> -->

<button class=login onclick={login}>Log In </button>

<style>
	.login {
		position: absolute;
		z-index: 10000;
		right: 16px;
		top: 16px;
		padding-top: 5px;
	}

</style>

