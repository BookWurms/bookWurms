<script>
	import { goto } from "$app/navigation";
	import Colours from "../colours/Colours.svelte";
</script>


<div class="overlay">
<form>
	
	<div class="container">
		<center>
			<h1>Register</h1>
			<p>Please fill in this form to create an account.</p>
		</center>
		<hr>
		
		<label for="email"><b>Email</b></label>
		<input type="text" placeholder="Enter Email" name="email" id="email" required>
		
		<label for="username"><b>Username</b></label>
		<input type="text" placeholder="Enter Username" name="username" id="username" required>


		<label for="psw"><b>Password</b></label>
		<input type="password" placeholder="Enter Password" name="psw" id="psw" required>
		
		<label for="psw-repeat"><b>Repeat Password</b></label>
		<input type="password" placeholder="Repeat Password" name="psw-repeat" id="psw-repeat" required>
		<hr>
		<p>By creating an account you agree to our <a href="#">Terms & Privacy</a>.</p>
		
		<button type="submit" class="registerbtn">Register</button>
	</div>
	
	<div class="container signin">
		<p>Already have an account? <a href="{"/login"}">Sign in</a>.</p>
	</div>
</form>
</div>


<style>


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

/* input[type=text]:focus, input[type=password]:focus {
  background-color: #ddd;
  outline: none;
} */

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
