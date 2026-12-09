<script>
	import LegalContact from "../LegalContact.svelte";

	let { data } = $props();
</script>

<svelte:head>
	<title>Imprint – bookWurms</title>
</svelte:head>

<h1>Imprint <span class="sub">(Impressum)</span></h1>

<h2>Information according to § 5 DDG</h2>
<LegalContact legal={data.legal} />

<h2>Responsible for content according to § 18 (2) MStV</h2>
<p>
	{data.legal.representatives}<br />
	{data.legal.street}, {data.legal.city}
</p>

<h2>About this project</h2>
<p>
	bookWurms is a non-commercial student project created as part of the
	ft_transcendence curriculum at 42. It is not a registered company and
	does not offer paid services.
</p>

<h2>Liability for content</h2>
<p>
	We create the content of our own pages with care, but cannot guarantee
	that it is correct, complete or up to date. Posts, reviews, comments and
	uploaded files are created by users; we are not obliged to monitor them
	in advance. When we become aware of illegal content, we remove it
	without delay. Please report such content to the email address above.
</p>

<h2>Liability for links</h2>
<p>
	Our pages contain links to external websites (for example Open Library).
	We have no influence on their content and are not responsible for it.
	If we become aware of illegal content behind a link, we remove the link.
</p>

<h2>Copyright</h2>
<p>
	The e-books offered in our built-in reader are in the public domain.
	Book data and cover images come from
	<a href="https://openlibrary.org" target="_blank" rel="noopener noreferrer">Open Library</a>.
	Content created by users remains the property of the respective user.
</p>
