<!-- text input field for search text -->
<script>
    let { input_text = $bindable(""), name, type, placeholder, enter_key = $bindable(0) } = $props();

    //whenever reactive state changes, do this.
    $effect(() => {
        console.log("Input ", input_text);
    });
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
    onkeydown={(event) => {
        if (event.key === "Enter") {
            enter_key = true;
        }
    }}
/>

<style> 
    input {
       border: none;
       background: transparent;
       font-size: 20px;
       font-weight: 500;
       color: var(--primary);

       /* no border on typing */
       outline: none;
    }
</style>

