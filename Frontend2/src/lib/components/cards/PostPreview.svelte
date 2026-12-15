<script>
	import { onMount } from "svelte";
	import Colours from "../colours/Colours.svelte";
	import Icon from "../misc/icon.svelte";
	import ChevronDown from "../misc/ChevronDown.svelte";
	import ChevronUp from "../misc/ChevronUp.svelte";
	import ChatIcon from "../misc/ChatIcon.svelte";
	import AnimatedButton from "../buttons/AnimatedButton.svelte";
	import { goto } from "$app/navigation";
	
	let { title, author, desc, date} = $props();
	let expanded = $state(false);
	let isLong = $state(false);
	let textElement;
	let fullheight = $state(0)

	onMount(() => {
		fullheight = textElement.scrollHeight;
		isLong = fullheight > textElement.clientHeight;
	});

</script>

<div class=container>
	<div class=sidepanel>
		<b class=username> Bookwurm </b><br>
		<Icon size={90}/>
		<div class=profilebutton><AnimatedButton 
		text="See Profile"
		/> </div>
	</div>

	<div class="content">
		<b class="title">{title} <span class="dtg">{date}</span></b>
		<p class="author">by {author}</p>
		<p 
			class="desc"
			class:collapsed={!expanded} 
			style:max-height={expanded ? `${fullheight}px` : null}
			bind:this={textElement}
			>{desc}</p>
	</div>

	<img class="cover" src="/Cover.png" alt="Cover" />

		{#if isLong}
			<button class="dropdown" onclick={() => (expanded = !expanded)}> 
				{expanded ? "Show Less" : "Show More " }
				{#if !expanded}
					<ChevronDown />
				{/if}
				{#if expanded}
					<ChevronUp />
				{/if}
			</button>
		{/if}
		
		<button class="comments"> 
			Comment <ChatIcon />
		</button>

</div>

<style>

.profilebutton {
	padding-top: 5px;
}

.sidepanel :global(button) {
	font-size: 0.7rem;
	padding: 5px;
	width: 80px;
}

.sidepanel :global(button:hover span) {
	padding-right: 10px;
}

.sidepanel :global(button span:after ) {
	right: -10px;
}

.comments {
	grid-column: 3;
	grid-row: 2;
	display: flex;
	align-items: center;
	gap: 4px;
	background-color: transparent;
	border: transparent;
	text-decoration: underline;
	text-decoration-thickness: 1.5px;
	text-underline-offset: 2px;
	text-decoration-color: transparent;
}
.comments:hover {
	text-decoration-color: var(--font);
	transition: 0.25s
}

.container {
	display: grid;
	grid-template-columns: 150px 1fr 100px;
	grid-template-rows: auto 40px;
	column-gap: 10px;
	width: 700px;
	margin: auto;
	margin-top: 30px;
	margin-bottom: 10px;
	box-shadow: 0 6px 6px -6px var(--shadow);
}

.desc {
	overflow: hidden;
	transition: max-height 0.4s ease;
}

.collapsed {
	max-height:5.5em;
}

.dropdown {
		grid-column: 2;
		grid-row: 2;
		display: flex;
		background-color: transparent;
		border: transparent;
		text-decoration: underline;
		text-decoration-thickness: 1.5px;
		text-underline-offset: 2px;
		text-decoration-color: transparent;
		margin: auto;
}

.dropdown:hover {
	text-decoration-color: var(--font);
	transition: 0.25s
}

.sidepanel {
	grid-column: 1;
	grid-row: 1 / 3;
	display: flex;
	flex-direction: column;
	align-items: center;
}

.title {
	display: flex;
	justify-content: space-between;
}

.content {
	grid-column: 2;
	grid-row: 1;
}

.cover {
	grid-column: 3;
	grid-row: 1;
	width: 100px;
	align-self: start;
}

.dtg {
	color: var(--font);
	font-style: italic;
	font-size: small;
}

.author {
	color: var(--font);
	font-style: italic;
	font-size: small;
}
</style>
