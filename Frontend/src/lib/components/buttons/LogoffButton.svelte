<script>
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";

	async function logout() {
		await fetch("/api/auth/logout", {method: "POST"});
		goto("/");
	}

</script>

<button class=logout onclick={logout}>Log out </button>

<style>
		.logout {
		position: absolute;
		z-index: 10000;
		right: 16px;
		top: 16px;
		padding-top: 5px;
	}
</style>