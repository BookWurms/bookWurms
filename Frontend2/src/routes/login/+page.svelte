<script>
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import LoginForm from "#lib/components/user-interface/LoginForm.svelte";

	function login() {
		goto("/books")
	}

	function cancel() {
		goto("/")
	}
</script>

<LoginForm 
	onclose={cancel}
	submit={login}
/>

<center>
	<a href="/">homepage</a><br>
</center>

<style>

a {
	color: var(--secondary);
}

a:hover {
	color: var(--primary);
}
</style>