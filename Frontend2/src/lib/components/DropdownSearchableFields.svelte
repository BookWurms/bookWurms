<script>
    import { onMount } from "svelte";

    // Dropdown options of fields of structure books, that are tagged as 'searchable'
    let searchableFields = $state([]);

    //chosen option, the field we search in for our text
    //change for use as proper component field = prop, that is bindable
    // let optionField = $state("");
    let { optionField = $bindable("") } = $props();
    async function dropdownSearchableFields() {
        const response = await fetch("/api/books/searchableFields");
        searchableFields = await response.json();
    }
    onMount(() => {
        dropdownSearchableFields();
    });
</script>

<!-- dropdown for searchable fields/columns -->
<!-- GORM field tag 'searchable' -->
<select id="bookStructureField" bind:value={optionField}>
    <option value="">Select a field</option>
    {#each searchableFields as field}
        <option value={field}>{field}</option>
    {/each}
</select>
