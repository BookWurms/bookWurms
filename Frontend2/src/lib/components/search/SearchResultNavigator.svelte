<script>
    let {down_key = $bindable(false),up_key = $bindable(false), count } = $props();
    $effect(() =>{

    })    
</script>

<button
    title = "previouse"
    onclick = {() => up_key=true}
>
    <svg width="24" 
        height="24" 
        viewBox="0 0 16 16" 
        // fill="currentColor"
    >
        <path d="M3.22 10.53a.749.749 0 0 1 0-1.06l4.25-4.25a.749.749 0 0 1 1.06 0l4.25 4.25a.749.749 0 1 1-1.06 1.06L8 6.811 4.28 10.53a.749.749 0 0 1-1.06 0Z"></path>
    </svg> 
</button>
<button
    title=next
    onclick={() => down_key = true}
>
    <svg width="24" 
        height="24" 
        // aria-hidden="true"
        viewBox="0 0 16 16"
        // fill=var(--primary)
    >
        <path d="M12.78 5.22a.749.749 0 0 1 0 1.06l-4.25 4.25a.749.749 0 0 1-1.06 0L3.22 6.28a.749.749 0 1 1 1.06-1.06L8 8.939l3.72-3.719a.749.749 0 0 1 1.06 0Z"></path>
    </svg>
</button>


<style>
    button {
        display: flex;
        align-items: center;
        border: none;
        background: transparent;
    } 
</style>