<script>
	let { addButtonOnClicked } = $props();
</script>

<!-- svelte-ignore a11y_consider_explicit_label -->
<button class="button" onclick={addButtonOnClicked}>
		<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16"><path d="M7.75 2a.75.75 0 0 1 .75.75V7h4.25a.75.75 0 0 1 0 1.5H8.5v4.25a.75.75 0 0 1-1.5 0V8.5H2.75a.75.75 0 0 1 0-1.5H7V2.75A.75.75 0 0 1 7.75 2Z"></path></svg>	
</button>


<style>
.button {
  border-radius: 100%;
  background-color: var(--contrast-light);
  border: none;
  text-align: center;
  width: 30px;
	height: 30px;
	transition: all 0.5s;
  margin: 5px;
}

.button:hover  {
  background-color: var(--contrast);
	scale: 1.2;
	transition: 0.5s;
}

</style>


