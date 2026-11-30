<!-- text input field for search text -->
<script>
    let { search_text = $bindable(""), onSearch } = $props();
</script>

<input
    type="text"
    bind:value={search_text}
    placeholder="Enter text"
    onkeydown={(event) => {
        if (event.key === "Enter") {
            // searchForBooks();
            onSearch();
        }
    }}
/>
