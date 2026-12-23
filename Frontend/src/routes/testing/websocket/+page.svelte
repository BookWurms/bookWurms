<script>
	import { socket } from '#lib/socket.svelte.js';

	// testing
	let testText = $state("hello world");
	

	// best practical way to use a websocket
	let messages = $state([]);
	const handleDm = (message) => {
		console.log("received message", message);
		messages.push(message);
	};
	$effect(() => socket.subscribe("echo", handleDm));

</script>


<h1>Websocket echo test</h1>

<h2>State: {socket.connected ? "connected" : "disconnected"}</h2>

<button onclick={ () => socket.open() }>open</button> <!-- once after login -->
<button onclick={ () => socket.close() }>close</button> <!-- when logging out or closing the website -->

<button onclick={() => socket.send("echo", testText)}>send</button>
<input bind:value={testText} />


<h2>realtime result: all echo messages:</h2>
<pre>
{#each messages as message}{message}
{/each}
</pre>



