<script>
    import AddButton from "../buttons/AddToLibraryButton.svelte";
	import AnimatedButton from "../buttons/AnimatedButton.svelte";

	let { title, author, description, id, buttonOnClicked, addToLibrary } = $props();

	function plainText(html) {
		return new DOMParser().parseFromString(html, "text/html").body.textContent;
	}
</script>

<div class="card">
  <img src="/api/books/{id}/cover" alt={title} style="width:160px; flex-shrink:0">
		<div class="container">
			<h4 class="title">{title}</h4>
			<h5 class="author">by {author}</h5>
			<p class="description">{plainText(description).slice(0, 300)}...</p>  
			<div class="button-row"><AnimatedButton text="View"buttonOnClicked={() => buttonOnClicked(id)} /></div>
			</div>
			<div class="button-add"><AddButton addButtonOnClicked={() => addToLibrary(id)} /></div>
</div>

<style>
.card {
	display: flex;
  box-shadow: 0 4px 8px 0 var(--shadow);
  transition: 0.3s;
  width: 500px;
	border-radius: 5px;
}

.card:hover {
  box-shadow: 0 16px 16px 0 var(--shadow);
	transition: 0.5s;
	scale: 1.025;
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
	font-size: small;
}

.description {
	text-align: left;
	padding-left: 16px;
	margin: auto;
	font-size: small;
}

</style>