<script>
	import { socket } from '#lib/socket.svelte.js';

	let messages = $state([]);


	const handleDm = (message) => {
		console.log("received message", message);
		messages.push(message);
	};

	$effect(() => socket.subscribe("test", handleDm));      // receive
	// socket.send('dm', { to: userId, text });              // send
	
</script>


<h1>Websocket: {socket.connected ? "connected" : "disconnected"}</h1>

<button onclick={ () => socket.open() }>open</button>
<button onclick={ () => socket.close() }>close</button>


<pre>all messages: {messages}</pre>

