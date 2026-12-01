<script>
	import AnimatedButton from "./AnimatedButton.svelte";


	let { title, author, description } = $props();

	function plainText(html) {
		return new DOMParser().parseFromString(html, "text/html").body.textContent;
	}
</script>

<div class="card">
  <img src="src/lib/assets/cover.svg" alt="Avatar" style="width:160px; flex-shrink:0">
  <div class="container">
	<h4 class="title">{title}</h4>
	<h5 class="author">by {author}</h5>
	<p class="description">{plainText(description).slice(0, 100)}...</p>  
	<div class="button-row"><AnimatedButton /></div>
	</div>
</div>

<style>
.card {
  box-shadow: 0 4px 8px 0 rgba(0,0,0,0.2);
  transition: 0.3s;
  width: 340px;
	display: flex;
	border-radius: 5px;
}

.card:hover {
  box-shadow: 0 8px 16px 0 rgba(0,0,0,0.2);
}

.container {
  padding: 0px 16px;
	display: flex;
	flex-direction: column;
}

.button-row {
	justify-content: center;
	display: flex;
	margin-top: auto;
}

.title {
	text-align: center;
	padding-bottom: 0px;
	padding-top: 16px;
	margin: auto;
}

.author {
	text-align: center;
	padding-top: 0px;
	margin: auto;
}

.description {
	text-align: left;
	padding-left: 16px;
	margin: auto;
}

</style>