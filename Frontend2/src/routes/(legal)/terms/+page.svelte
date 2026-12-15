<script>
	let { data } = $props();
</script>

<svelte:head>
	<title>Terms of Service – bookWurms</title>
</svelte:head>

<h1>Terms of Service</h1>
<p class="updated">Last updated: {data.legal.lastUpdated}</p>

<h2>1. About bookWurms</h2>
<p>
	bookWurms is a social platform for readers: share what you read, write
	reviews, connect with friends, browse their libraries and read public
	domain books in the built-in e-reader. It is run by {data.legal.organisation}
	(see <a href="/imprint">Imprint</a>) as a free, non-commercial student
	project. By creating an account you agree to these terms.
</p>

<h2>2. Who can use bookWurms</h2>
<ul>
	<li>You must be at least 16 years old.</li>
	<li>Each person may have only one account, and accounts are personal.</li>
	<li>You must give a valid email address that belongs to you.</li>
	<li>
		Keep your password secret. If you think someone else knows it,
		change it and tell us.
	</li>
</ul>

<h2>3. Your content</h2>
<p>
	You keep all rights to what you post: reviews, posts, comments, chat
	messages, pictures and uploaded files. So that we can show it to others,
	you give us a free, non-exclusive right to store and display your
	content on bookWurms, only to the people you shared it with. This right
	ends when you delete the content or your account.
</p>
<p>
	You are responsible for your content. Only upload what you have the
	right to share, for example your own photos or public domain books.
</p>

<h2>4. Rules of conduct</h2>
<p>Be kind, bookworms. It is not allowed to:</p>
<ul>
	<li>post illegal content, including content that breaks German law,</li>
	<li>insult, threaten, harass or discriminate against other people,</li>
	<li>upload copyrighted books or other material without permission,</li>
	<li>share other people's personal data without their consent,</li>
	<li>post sexual or extremely violent content,</li>
	<li>impersonate other people,</li>
	<li>post spam or advertising,</li>
	<li>
		attack or misuse the platform, for example with malware, automated
		scraping or attempts to access other accounts.
	</li>
</ul>

<h2>5. Reporting and moderation</h2>
<p>
	If you see content that breaks these rules or the law, report it to
	<a href="mailto:{data.legal.email}">{data.legal.email}</a>. Administrators may
	remove content that breaks these rules. For serious or repeated
	violations, we may temporarily or permanently block an account. Where
	possible, we tell you why.
</p>

<h2>6. Deleting your account</h2>
<p>
	You can delete your account at any time in the settings. This deletes
	your profile and content as described in our
	<a href="/privacy">Privacy Policy</a>. We may also close accounts that
	seriously break these terms.
</p>

<h2>7. Availability</h2>
<p>
	bookWurms is a free student project. We do our best to keep it running,
	but we cannot guarantee that it is always available or free of errors.
	We may change, limit or stop features, or end the project. If we end
	it, we will try to let you know in advance so you can save your data.
</p>

<h2>8. Liability</h2>
<p>
	Because bookWurms is free, we are only liable for damage caused
	intentionally or through gross negligence. This limitation does not
	apply to injury to life, body or health, or where the law requires
	liability. We are not responsible for content created by users or for
	external websites we link to.
</p>

<h2>9. Changes to these terms</h2>
<p>
	We may update these terms, for example when we add features. We will
	tell you about important changes before they take effect. If you do not
	agree, you can delete your account.
</p>

<h2>10. Applicable law</h2>
<p>
	The law of the Federal Republic of Germany applies. If you are a
	consumer, the mandatory consumer protection rules of the country where
	you live remain unaffected. If one part of these terms is invalid, the
	rest remains valid.
</p>

<h2>11. Contact</h2>
<p>
	Questions about these terms? Write to us at
	<a href="mailto:{data.legal.email}">{data.legal.email}</a>.
</p>
