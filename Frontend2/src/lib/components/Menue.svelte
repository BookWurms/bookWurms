<!-- side menue for all pages -->
<script>
    let menueOpen = $state(false);
</script>

<!-- html -->
<!-- change state of menueOpen on click of button -->
<!-- <button>  -->
<!--   Menu -->
<!-- </button> -->
<button
    onclick={() => {
        console.log("clicked");
        menueOpen = true;
    }}
>
    =
</button>
<p>Menue state: {menueOpen}</p>

<!-- menue -->
{#if menueOpen}
    <nav>
        <a href="/">Home</a>
    </nav>

    <!-- close button -->
    <button onclick={() => (menueOpen = false)}> x </button>
{/if}

<style>
    button {
        background-color: aquamarine;
    }
</style>
