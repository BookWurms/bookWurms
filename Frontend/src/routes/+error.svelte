<script>
	import Icon from "#lib/components/misc/icon.svelte";

</script>

<div class=page>
	<b class=error>	404 </b> <br>

	<div class=picture >
		<Icon size={450}/> <br>
	</div>
	
	<div class=flavorText>
		Bookwurm couldnt find the page you are looking for.
	</div>
	
	<a class=home href="/">Return To Homepage</a><br>
</div>

<style>
	.page {
	display: grid;
	margin-left: auto;
	margin-right: auto;
	place-items: center;
	justify-content: center;
	inset: 0;
	z-index: 10;
	}

	.error {
		font-size: 10em;
	}

	.home {
		padding: 10px;
	}

	.flavorText {
		padding-top: 32px;
		font-size: x-large;
	}

	.picture :global(svg) {
		transition: 1s;
	}

	.picture :global(svg):hover {
		transform: rotate(360deg);
	}


</style>