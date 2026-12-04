<script>
	let {page = $bindable(), totalPages } = $props();
</script>

<div class="pagination">
	<!-- Disables pagnation if there is only one page -->
	{#if totalPages > 1}
		<button onclick={() => page--} disabled={page === 1}>&laquo;</button>
		{#each Array(totalPages) as _, i}
			<button class:active={page === i + 1} onclick={() => (page = i + 1)}>{i + 1}</button>		
		{/each}
			<button onclick={() => page++} disabled={page === totalPages}>&raquo;</button>
	{/if}
</div>

<style>
.pagination button {
  /* color: black; */
  color: var(--primary-colour);
  float: left;
  padding: 8px 16px;
	border: none;
	background: none;
  /* text-decoration: none; */
  transition: var(--background-colourbackground-colour) .5s;
	/* margin-top: 50px;color: white; */
	margin-top: 50px;color: var(--secondary-colour);
	margin-bottom: 50px;
}

.pagination button.active {
  /* background-color: sienna; */
  background-color: var(--background-colour);
  /* color: white; */
  color: var(--secondary-colour);
}

.pagination button:hover:not(.active) {
	/* background-color: #ddd; */
	background-color:  var(--secondary-colour);
	}
</style>