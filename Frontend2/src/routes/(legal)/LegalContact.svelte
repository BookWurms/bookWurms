<!-- name, address and contact of the responsible party, used on the legal pages -->
<script>
	let { legal } = $props();
</script>

<p>
	{legal.organisation}<br />
	Represented by: {legal.representatives}<br />
	{legal.street}<br />
	{legal.city}<br />
	{legal.country}<br />
	Email: <a href="mailto:{legal.email}">{legal.email}</a>
</p>
