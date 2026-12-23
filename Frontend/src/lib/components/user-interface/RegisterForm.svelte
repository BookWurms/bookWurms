<script>
	import { goto } from "$app/navigation";
	import Colours from "../colours/Colours.svelte";

	let message = $state("");

	async function register(event) {
		event.preventDefault();
		const form = new FormData(event.target);
		
		if (form.get("psw") !== form.get("psw-repeat")) {
			message = "Passwords do not match";
			return;
		}

		const response = await fetch("/api/auth/register", {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({
				email: form.get("email"),
				password: form.get("psw"),
			}),
		});

		if (response.ok) {
			goto("/login");
		} else {
			const data = await response.json();
			message = data.error;
		}
	}


</script>


<div class="overlay">
<form onsubmit={register}>
	
	<div class="container">
		<center>
			<h1>Register</h1>
			<p>Please fill in this form to create an account.</p>
		</center>
		<hr>
		
		<label for="email"><b>Email</b></label>
		<input type="text" placeholder="Enter Email" name="email" id="email" required>

		<!-- Username not yet implimented -->
		<!-- <label for="username"><b>Username</b></label>
		<input type="text" placeholder="Enter Username" name="username" id="username" required> -->


		<label for="psw"><b>Password</b></label>
		<input type="password" placeholder="Enter Password" name="psw" id="psw" required>
		
		<label for="psw-repeat"><b>Repeat Password</b></label>
		<input type="password" placeholder="Repeat Password" name="psw-repeat" id="psw-repeat" required>
		<hr>
		<p>By creating an account you agree to our <a href="/terms">Terms of Service</a> and <a href="/privacy">Privacy Policy</a>.</p>
		
		<p class="error">{message}</p>
		<button type="submit" class="registerbtn">Register</button>
	</div>
	
	<div class="container signin">
		<p>Already have an account? <a href="{"/login"}">Sign in</a>.</p>
	</div>
</form>
</div>


<style>

.error {
	text-align: center;
	color: var(--primary)
}

form {

	border: 3px solid #f1f1f1;
	width: fit-content;
	margin: auto;
}
.container {
  padding: 16px;
  background-color: white;
	width: 350px;
}

input[type=text], input[type=password] {
  width: 100%;
  padding: 12px 20px;
  margin: 8px 0;
  display: inline-block;
  border: 1px solid #ccc;
  box-sizing: border-box;
}

hr {
  border: 1px solid #f1f1f1;
  margin-bottom: 25px;
}

.registerbtn {
  background-color: var(--contrast-light);
  color: white;
  padding: 16px 20px;
  margin: 8px 0;
  border: none;
  cursor: pointer;
  width: 100%;
}

.registerbtn:hover {
  background-color: var(--contrast);
	transition: 0.25s;
}

a {
	color: var(--secondary);
}

a:hover {
	color: var(--primary);
}

.signin {
  background-color: #f1f1f1;
  text-align: center;
}
</style>
