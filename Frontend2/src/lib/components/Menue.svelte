<!-- side menue for all pages -->
<script>
    // move page on menue opening
    import { fly } from 'svelte/transition';
    let {menueOpen = $bindable(true)} = $props();
</script>

<!-- html -->
<!-- change state of menueOpen on click of button -->
<!-- make only ONE button -->
{#if !menueOpen}
    <button class="sideMenueOpenButton"
        onclick={() => {
            console.log("clicked");
            menueOpen = !menueOpen;
        }}>
    <!--☰-->
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16"><path d="M1 2.75A.75.75 0 0 1 1.75 2h12.5a.75.75 0 0 1 0 1.5H1.75A.75.75 0 0 1 1 2.75Zm0 5A.75.75 0 0 1 1.75 7h12.5a.75.75 0 0 1 0 1.5H1.75A.75.75 0 0 1 1 7.75ZM1.75 12h12.5a.75.75 0 0 1 0 1.5H1.75a.75.75 0 0 1 0-1.5Z"></path></svg>
    </button>
{/if}

<!-- make one button only -->
{#if menueOpen}
    <nav transition:fly={{ x: -200, duration: 500}}>
        <!-- close button -->
        <button class="sideMenueCloseButton"
            onclick={() => 
                menueOpen = !menueOpen
            }> 
            <!--X-->
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24"><path d="M5.72 5.72a.75.75 0 0 1 1.06 0L12 10.94l5.22-5.22a.749.749 0 0 1 1.275.326.749.749 0 0 1-.215.734L13.06 12l5.22 5.22a.749.749 0 0 1-.326 1.275.749.749 0 0 1-.734-.215L12 13.06l-5.22 5.22a.751.751 0 0 1-1.042-.018.751.751 0 0 1-.018-1.042L10.94 12 5.72 6.78a.75.75 0 0 1 0-1.06Z"></path></svg>
        </button>

        <a href="/feed">Feed</a>
        <a href="/review">Post a Review</a>
        <a href="/books">Read Our Books</a>
        <a href="/profile" class="profileLink">My Profile</a>

    </nav>

{/if}

<style>
    nav {
        position:      fixed;
        top:            0;
        left:         0;
        width:      260px;
        height:   100%;
        background-color: var(--background);
        padding-left: 48px;
        padding-top: 64px;
				margin-top: 64px;
        /* box-shadow: 0 16px 16px 0 black; */
        /* border-top-right-radius: 10px;
        border-bottom-right-radius: 10px; */
        box-sizing: border-box;
        font-size: larger;
				color: var(--font);
				z-index: 1;
    }

    /* closing X button moves to the top rightof the menue */
    .sideMenueCloseButton {
        display:         flex;
        align-items:     center;
        justify-content: center;
        position:        fixed;
        top:             0px;
        left:            0px;
        border:          none;
        background:      none;
				z-index: 1;
    }
    /* Animation to darken the hamburger button. */
    .sideMenueCloseButton:hover {
        background-color: var(--secondary);
        transition: 0.1s;
    }

    /* Style format for button on sidebar */
    .sideMenueOpenButton {
				background-color: transparent;
        display: flex;
        align-items: center;
        justify-content: center;
        position: fixed;
        top:      0px;
        left:    0px;
        border-width: 0;
				z-index: 1;
			}
			
			/* Animation to change color when hovering */
			.sideMenueOpenButton:hover {
				background-color: var(--background);
        transition: 0.1s;
    }

    /* menue items beneath each other not in one line */
    nav a {
        display: block;
        color: white;
        padding-top: 16px;
        text-decoration: underline;
        text-decoration-color: transparent;
        text-decoration-inset: 50px;
        text-decoration-thickness: 3px;
        text-underline-offset: 2px;
				color: var(--font)
    }

    nav a:hover {
        text-decoration-color: var(--font);
        text-decoration-inset: 1px;
        transition: 0.3s;
    }

    button {
        margin: 16px;
        width: 32px;
        height: 32px;
        border-radius: 5px;
    }

    .profileLink {
        position: absolute;
        bottom: 32px;
        left: 0;
        right: 0;
        text-align: center;
    }
</style>
