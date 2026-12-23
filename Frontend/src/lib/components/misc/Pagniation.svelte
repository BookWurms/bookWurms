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
  color: var(--font);
  float: left;
  padding: 8px 16px;
	border: none;
	background: none;
	margin-top: 50px;
	margin-bottom: 50px;
}

.pagination button.active {
  background-color: var(--secondary);
	color: var(--font);

}

.pagination button:hover:not(.active) {
	background-color: var(--background);
	transition: 0.25s;
	}

.pagination button:hover {
}
</style>