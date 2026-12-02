
<!-- side menue for all pages -->
<script>
    // move page on menue opening
    // let menueOpen = $state(false);
    let {menueOpen = $bindable(false)} = $props();
</script>

<!-- html -->
<!-- change state of menueOpen on click of button -->
<!-- <button>  -->
<!--   Menu -->
<!-- </button> -->
<!-- make only ONE button -->
{#if !menueOpen}
    <button 
        onclick={() => {
            console.log("clicked");
            menueOpen = !menueOpen;
        }}>
        =
    </button>
{/if}

<!-- make one button only -->
{#if menueOpen}
<!-- <p>Menue state: {menueOpen}</p> -->

<!-- making it sidebar open -->
<!-- menue -->
<!-- {#if menueOpen}
    <nav>
        <a href="/">Home</a>
    </nav>
 -->
    <!-- close button -->
    <!-- <button onclick={() => (menueOpen = false)}> x </button> 
{/if} -->

    <nav class:sideMenueOpen={menueOpen}>
        <!-- close button -->
        <button class="sideMenueClose"
            onclick={() => 
                menueOpen = !menueOpen
            }> 
            X
        </button>

        <a href="/">Home</a>
        <a href="/">Books</a>
        <a href="/">Sign Uo</a>
        <a href="/">My Account</a>
    </nav>
{/if}

<style>
    /* menue hidden on menueOpen==false */
    nav {
        position:       fixed;
        top:            0;
        left:           0;
        width:          0;
        height:         100%;
        overflow-x:     hidden;
        transition:     width 0.5s;
        white-space:    nowrap;
    }

    /* menu open on menueOpen==true */
    nav.sideMenueOpen {
        width:      130px;
        padding:    10px
    }

    .sideMenueClose {
        position:       absolute;
        top:            10px;
        right:          10px;
    }

    /* menue items beneath each other not in one line */
    nav a {
        display: block;
    }

    button {
        background-color: aquamarine;
    }
</style>
