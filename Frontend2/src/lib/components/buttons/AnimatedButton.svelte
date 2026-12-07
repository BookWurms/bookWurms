<script>
	let { buttonOnClicked, text } = $props();
</script>

<style>
.button {
  border-radius: 20px;
  background-color: var(--contrast-light);
  border: none;
  color: var(--font);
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

.button:hover {
	background-color: var(--contrast);
	transition: 0.5s;
}
</style>

<button class="button" onclick={buttonOnClicked}><span>{text} </span></button>

