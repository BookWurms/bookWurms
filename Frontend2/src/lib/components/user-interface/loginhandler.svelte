<script>
	import { onMount } from "svelte";
	import RegisterForm from "./registerForm.svelte";

	let open = $state(false);

</script>

{#if open}
	<RegisterForm 
	onclose={() => (open = false)}
	/>
{/if}

<button class=login onclick={() => (open = !open)}>Log In </button>
