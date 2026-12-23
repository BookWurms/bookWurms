/* One shared WebSocket for the whole app (DMs, feed, ...).

Messages in both directions look like: { "type": "dm", "data": { ... } }

The (login-required-pages) layout calls open() and close(),
so the socket is connected while the user is logged in.
If the connection drops, it reconnects automatically.

example usage:
```
$effect(() => socket.subscribe('dm', handleDm));      // receive
socket.send('dm', { to: userId, text });              // send
{#if !socket.connected}offline{/if}                    // status
```
 */

const RETRY_DELAY = 2000; // ms


class Socket {
	connected = $state(false);

	#ws = null;
	#listeners = []; // [{ type, handler }, ...]
	#retryTimer = null;

	// Call handler for every message of this type.
	// Use inside $effect, so Svelte unsubscribes when the page is closed:
	//   const handleDm = (data) => messages.push(data);
	//   $effect(() => socket.subscribe("dm", handleDm));
	subscribe(type, handler) {
		this.#listeners.push({ type, handler });
		return () => this.#unsubscribe(type, handler);
	}

	#unsubscribe(type, handler) {
		this.#listeners = this.#listeners.filter(
			(l) => !(l.type === type && l.handler === handler)
		);
	}

	// called on login
	open() {
		clearTimeout(this.#retryTimer);
		if (this.#ws) return; // already open or connecting

		this.#ws = new WebSocket("/api/websocket/upgrade");

		this.#ws.onopen = () => {
			this.connected = true;
		};

		// Only runs when the connection was lost, not after our own close().
		this.#ws.onclose = () => {
			this.#ws = null;
			this.connected = false;
			this.#retryTimer = setTimeout(() => this.open(), RETRY_DELAY);
		};

		this.#ws.onmessage = (event) => {
			this.#handleMessage(event.data);
		};
	}

	// called on logout
	close() {
		clearTimeout(this.#retryTimer); // cancel a pending reconnect
		if (!this.#ws) return;

		this.#ws.onclose = null; // our own close: don't reconnect
		this.#ws.onmessage = null;
		this.#ws.close();
		this.#ws = null;
		this.connected = false;
	}

	// Returns true if the message was sent, false if not connected.
	send(type, data) {
		if (!this.connected) {
			console.warn("socket not connected, dropped:", type);
			return false;
		}
		this.#ws.send(JSON.stringify({ type, data }));
		return true;
	}

	#handleMessage(raw) {
		let message;
		try {
			message = JSON.parse(raw);
		} catch {
			console.error("socket: invalid JSON:", raw);
			return;
		}

		const listeners = this.#listeners.filter((l) => l.type === message.type);
		for (const listener of listeners) {
			try {
				listener.handler(message.data);
			} catch (err) {
				console.error(`socket: handler for "${message.type}" failed:`, err);
			}
		}
	}
}

export const socket = new Socket();
