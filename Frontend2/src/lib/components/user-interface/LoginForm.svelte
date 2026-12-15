<script>
	import { onMount } from "svelte";
	import Icon from "../misc/icon.svelte";
	import Colours from "../colours/Colours.svelte";
	//reuse component InputField
	import InputField from "../input/InputField.svelte"; 

	let pfp = {Icon}
	let { onclose, submit } = $props();
	let message = $state("");

	async function handleLogin(event) {
		event.preventDefault();
		const form = new FormData(event.target);

		const response = await fetch("/api/auth/login", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				identifier: form.get("email"),
				password:form.get("passwordField"),
			}),
		});
		
		//printf debug: input values 
		console.log(form.get("email"));
		
		if (response.ok) {
			submit();
		} else {
			const data = await response.json();
			message = data.error;
		}
		
	}

</script>

<div class="overlay">
	<form onsubmit={handleLogin}>
			<div class="container">
				<div class="imgcontainer">
					<Icon size={200}/>
				</div>
		
				<div>
					<label for="uname"><b>Email   </b></label>
					<!-- reusing component InputField -->
					<!-- <input type="text" placeholder="Enter Email" name="email" required> -->
					<InputField 
						name="email"
						type="text" 
						placeholder="Enter Email" 
					/>
				</div>
		
				<div>
					<label for="passwordField"><b>Password</b></label>
					<!-- reusing component InputField -->
					<!-- <input type="password" placeholder="Enter Password" name="passwordField" required> -->
					<InputField 
						name="passwordField"
						type="password" 
						placeholder="Enter Password" 
					/>
				</div>

				<p class="error">
					<input type="checkbox" checked="checked" name="remember">
					Remember me
					<br><br>
					{message}
				</p>

				<!-- <p class="error">{message}</p> -->
				<button type="submit" class="submitButton" >Login</button>
				<!-- <label>
					<input type="checkbox" checked="checked" name="remember"> Remember me
				</label> -->
			</div>

			<div class="container" style="background-color:#f1f1f1">
				<p>Not a BookWurm yet? <a href="/register"> Sign Up Now</a>.</p>
			</div>
		</form>
	</div>


<style>

form {
	border: 3px solid #f1f1f1;
}

label {
	display: 	inline-block;
	width:  	100px;
}

.error {
	/* text-align: center; */
	text-align: left;
	margin-left: 108px;
	color: var(--primary)
}

.overlay {
	display: flex;
	margin-left: auto;
	margin-right: auto;
	place-items: center;
	justify-content: center;
	inset: 0;
	z-index: 10;
}


/* input[type=text], input[type=password] {
  width: 100%;
  padding: 12px 20px;
  margin: 8px 0;
  display: inline-block;
  border: 1px solid #ccc;
  box-sizing: border-box;
} */

input[type=checkbox] {
		accent-color: var(--contrast);
}

button {
  background-color: var(--contrast-light);
  color: var(--font-inverted);
  padding: 14px 20px;
  margin: 8px 0;
  border: none;
  cursor: pointer;
  width: 100%;
}

button:hover {
	background-color: var(--contrast);
	transition: 0.25s;
}

.imgcontainer {
  text-align: center;
}

.imgcontainer:hover {
	scale: 1.1;
	transition: 1s;
}

.imgcontainer:not(:hover) {
	scale: 1;
	transition: 1s;
}

.container {
  padding: 16px;
	background-color: white;
	width: 350px;
}

a {
	color: var(--secondary);
}

a:hover {
	color: var(--primary);
}

</style>
