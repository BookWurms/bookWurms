<script>
    import InputField from "#lib/components/input/InputField.svelte";
    import SubmitButton from "../buttons/SubmitButton.svelte";
    import Icon from "../misc/icon.svelte";
    // import SearchBooks from "#lib/components/search-bars/SearchBooks.svelte";
    // let { input_text = $bindable(""), onSearch } = $props();
    let { search_text = $bindable(""), enter_key = $bindable(false) } = $props();
    // let { enter_key = $bindable(false) } = $props();

    $effect(() => {
        // console.log("Searchbar.svelte ", search_text);
        console.trace(search_text);
    })
</script>

<!-- text input field for search text-->
<!-- this creates TWO boxes-->
<!-- each <input> creates a new box. there is ONE input in InputField, so we create One for each call of the child--> 
<!-- <InputField bind:input_text={search_text} />-->
<!-- <InputField bind:enter_key={enter_key} /> --> 

<!-- making a class for padding around bar -->
 <div class="SearchBar">
    <InputField 
        bind:input_text={search_text}
        bind:enter_key={enter_key}
    />
    <SubmitButton bind:enter_key={enter_key}  />
</div>

<style>
    .SearchBar {
        margin-bottom: 25px;
        /* margin-inline: auto; */
        margin-left: auto;
        margin-right: auto;

        width: fit-content;
    }
</style>


 
