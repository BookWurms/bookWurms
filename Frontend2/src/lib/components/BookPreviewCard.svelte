<script>
	import AnimatedButton from "./AnimatedButton.svelte";


	// let title = "Short Fiction"
	// let author = "Ray Bradbury"
	// let description = "Ray Bradbury is a giant of science fiction and fantasy. His childlike imagination, yearning for Mars, and love of all that is scary, horrible, and mysterious, reverberate throughout modern speculative fiction and our culture as a whole. He has received countless awards including the Sir Arthur Clark Award, the World Fantasy Award for Life Achievement, an Emmy Award, and a National Medal of Arts. Along with terrestrial honorary street names, there are many extraterrestrial locations named in Bradbury’s honor such as Bradbury Landing, the landing site of the Mars Curiosity rover. Some of his first published stories appear in Futuria Fantasia, a fanzine he created when he was 18 years old. All of his stories published in Futuria Fantasia are included in this collection. This collection also includes stories written well into his career, like “Zero Hour,” a story that was later republished in his famous collection The Illustrated Man."
	let { title, author, description } = $props();

	// So we can remove this by grabbing the other non html description field in backend.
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
	<center><AnimatedButton /></center>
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
}

.title {
	text-align: center;
	padding-bottom: 0px;
	margin-bottom: 0px;
}

.author {
	text-align: center;
	padding-top: 0px;
	margin-top: 0px;
	margin-bottom: 15px;
}

.description {
	text-align: left;
	padding-left: 16px;
	margin: 0px;
}

</style>