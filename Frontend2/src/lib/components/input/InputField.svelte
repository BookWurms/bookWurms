<!-- text input field for search text -->
<script>
    let { input_text = $bindable(""), name, type, placeholder } = $props();
</script>


<!-- <input
    bind:value={input_text}
    {name}
    {type}
    {placeholder}
    required
/> -->

<input
    bind:value={input_text}
    {name}
    {type}
    {placeholder}
/>
