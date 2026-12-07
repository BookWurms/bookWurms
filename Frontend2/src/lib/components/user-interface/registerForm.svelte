<script>
	import { onMount } from "svelte";
	import Icon from "../misc/icon.svelte";

	let pfp = {Icon}
	let { onclose } = $props();

</script>

<div class="overlay">
	<form method="post">
			<div class="container">
				<div class="imgcontainer">
					<Icon size={200}/>
					<!-- <img src={Icon} alt="Avatar" class="avatar"> -->
				</div>
		
				<label for="uname"><b>Username</b></label>
				<input type="text" placeholder="Enter Username" name="uname" required>
		
				<label for="psw"><b>Password</b></label>
				<input type="password" placeholder="Enter Password" name="psw" required>
						
				<button type="submit">Login</button>
				<label>
					<input type="checkbox" checked="checked" name="remember"> Remember me
				</label>
			</div>
		
			<div class="container" style="background-color:#f1f1f1">
				<button type="button" class="cancelButton" onclick={onclose}>Cancel</button>
				<span class="psw">Forgot <a href="#">password?</a></span>
			</div>
	</form>
</div>


<style>

form {border: 3px solid #f1f1f1;}

.overlay {
	display: flex;
	position: fixed;
	margin-top: 200px;
	margin-left: auto;
	margin-right: auto;
	place-items: center;
	justify-content: center;
	z-index: 10;
}

input[type=text], input[type=password] {
  width: 100%;
  padding: 12px 20px;
  margin: 8px 0;
  display: inline-block;
  border: 1px solid #ccc;
  box-sizing: border-box;
}

button {
  background-color: #04AA6D;
  color: white;
  padding: 14px 20px;
  margin: 8px 0;
  border: none;
  cursor: pointer;
  width: 100%;
}

.cancelButton {
  width: auto;
  padding: 10px 18px;
  background-color: #f44336;
}

.imgcontainer {
  text-align: center;
}

.container {
  padding: 16px;
	width: 350px;
	background-color: white;
}

span.psw {
  float: right;
  padding-top: 16px;
}

</style>
