<script>
	let { buttonOnClicked } = $props();
</script>

<style>
.button {
  border-radius: 10px;
  /* background-color: Sienna; */
  background-color: var(--background-colour);
  border: none;
  /* color: white; */
  color: var(--secondary-colour);
  text-align: center;
  font-size: 20px;
  padding: 10px;
  width: 100px;
  transition: all 0.5s;
  margin: 5px;
}

.button span {
  cursor: pointer;
  display: inline-block;
  position: relative;
  transition: 0.5s;
}

.button span:after {
  content: '\00bb';
  position: absolute;
  opacity: 0;
  top: 0;
  right: -20px;
  transition: 0.5s;
}

.button:hover span {
  padding-right: 25px;
}

.button:hover span:after {
  opacity: 1;
  right: 0;
}
</style>

<button class="button" onclick={buttonOnClicked}><span>Read </span></button>

