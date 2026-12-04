<script>
	let { title, author, description, id } = $props();

	function plainText(html) {
		return new DOMParser().parseFromString(html, "text/html").body.textContent;
	}
</script>

<div class="card">
  <img src="/api/books/{id}/cover" alt={title} style="width:256px; flex-shrink:0">
  <div class="container">
	<h1 class="title">{title}</h1>
	<h2 class="author">by {author}</h2>
	<p class="description">{plainText(description)}</p>  
	</div>
</div>

<style>
.card {
  /* box-shadow: 0 4px 8px 0 rgba(0,0,0,0.2); */
  box-shadow: 0 4px 8px 0 --box-shadow-colour;
  transition: 0.3s;
  width: 1024px;
	display: flex;
	border-radius: 5px;
}

.card:hover {
  /* box-shadow: 0 8px 16px 0 rgba(0,0,0,0.2); */
  box-shadow: 0 8px 16px 0 --box-shadow-colour;
}

.container {
  padding: 0px 16px;
	display: flex;
	flex-direction: column;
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
	padding-right: 16px;
	margin: auto;
}

</style>